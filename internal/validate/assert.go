package validate

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/polestorm/goxmlgo/xmlreader"
	"github.com/polestorm/goxsdgo/internal/datatypes"
	"github.com/polestorm/goxsdgo/internal/schema"
	"github.com/polestorm/goxsdgo/xsd/xpath"
)

// Asercje XSD 1.1 (xs:assert, część 1, 3.13.4.1 Assertion Satisfied). Element, którego typ ma asercje, dostaje
// własne drzewo XDM: walidator kopiuje do niego na bieżąco element, jego atrybuty (z typami) i potomków (typ
// potomka znany jest przy jego końcu), a przy końcu elementu ocenia asercje z elementem jako węzłem kontekstu.
// Drzewa elementów zagnieżdżonych powstają równolegle; łączny rozmiar kopii ograniczają AssertionNodes
// i AssertionText (element w N zagnieżdżonych elementach z asercjami liczy się N razy), więc praca pozostaje
// liniowa względem dokumentu razy limit.

// Domyślne limity asercji (Options.AssertionNodes, AssertionText, XPathSteps).
const (
	DefaultAssertionNodes = 1_000_000
	DefaultAssertionText  = 16 << 20
	DefaultXPathSteps     = 20_000_000
	// DefaultXPathMemory and DefaultXPathDocumentSteps: ADR 0017 (64 MiB as goxpath3go suggests for untrusted
	// expressions; 10^9 steps, about 30 s of evaluation on an Apple M4).
	DefaultXPathMemory        = 64 << 20
	DefaultXPathDocumentSteps = 1_000_000_000
)

// assertTree to drzewo asercji otwartego elementu: depth to frame.depth jego korzenia.
type assertTree struct {
	tree  xpath.Tree
	depth int
}

// xpathLimits gives the limits of every evaluation of the document, with one budget of steps shared by all of
// them (ADR 0017); assertLimits has set the defaults.
func (v *validator) xpathLimits() xpath.Limits {
	l := xpath.Limits{MaxSteps: max(v.opts.XPathSteps, 0), MaxMemory: int64(max(v.opts.XPathMemory, 0))}
	if v.opts.XPathDocumentSteps > 0 {
		l.Budget = &xpath.Budget{Steps: v.opts.XPathDocumentSteps}
	}
	return l
}

// assertLimits ustala limity asercji z Options (0: domyślne, ujemne: bez limitu).
func (v *validator) assertLimits() {
	if v.opts.AssertionNodes == 0 {
		v.opts.AssertionNodes = DefaultAssertionNodes
	}
	if v.opts.AssertionText == 0 {
		v.opts.AssertionText = DefaultAssertionText
	}
	if v.opts.XPathMemory == 0 {
		v.opts.XPathMemory = DefaultXPathMemory
	}
	if v.opts.XPathDocumentSteps == 0 {
		v.opts.XPathDocumentSteps = DefaultXPathDocumentSteps
	}
	if v.opts.XPathSteps == 0 {
		v.opts.XPathSteps = DefaultXPathSteps
	}
}

// chargeTrees dolicza do kopii asercji nodes węzłów i text bajtów w każdym otwartym drzewie.
func (v *validator) chargeTrees(nodes, text int) {
	k := len(v.trees)
	v.treeNodes += k * nodes
	v.treeBytes += k * text
	switch {
	case v.opts.AssertionNodes > 0 && v.treeNodes > v.opts.AssertionNodes:
		panic(stop{fmt.Errorf("%w: assertions need more than %d copied nodes (Document.MaxAssertionNodes)", ErrLimit, v.opts.AssertionNodes)})
	case v.opts.AssertionText > 0 && v.treeBytes > v.opts.AssertionText:
		panic(stop{fmt.Errorf("%w: assertions need more than %d bytes of copied text (Document.MaxAssertionText)", ErrLimit, v.opts.AssertionText)})
	}
}

// treeErr kończy walidację po błędzie drzewa: przekroczenie limitu silnika to ErrLimit, inny błąd to błąd
// wewnętrzny (walidator podał zdarzenia w złej kolejności albo silnik odrzucił typ).
func treeErr(err error) {
	if err == nil {
		return
	}
	if errors.Is(err, xpath.ErrLimit) {
		panic(stop{fmt.Errorf("%w: %v", ErrLimit, err)})
	}
	panic(stop{fmt.Errorf("xsd: assertion tree: %w", err)})
}

// treeStart kopiuje początek elementu fr (po ocenie jego atrybutów) do otwartych drzew i otwiera drzewo, gdy
// typ elementu ma asercje.
func (v *validator) treeStart(fr *frame, tok *xmlreader.Token) {
	own := fr.mode != modeSkip && fr.ct != nil && len(fr.ct.Assertions) > 0
	if !own && len(v.trees) == 0 {
		return
	}
	if own {
		t := v.sch.XPath.NewTree(v.treeOptions(fr))
		treeErr(t.StartElement(tok.Name.Space, tok.Name.Local, tok.Name.Prefix, v.inScope()))
		v.trees = append(v.trees, assertTree{tree: t, depth: fr.depth})
	}
	var decls []xpath.Namespace
	for _, t := range v.trees {
		if t.depth == fr.depth {
			continue
		}
		if decls == nil {
			decls = make([]xpath.Namespace, 0, len(tok.Namespaces))
			for _, b := range tok.Namespaces {
				decls = append(decls, xpath.Namespace{Prefix: b.Prefix, URI: b.URI})
			}
		}
		treeErr(t.tree.StartElement(tok.Name.Space, tok.Name.Local, tok.Name.Prefix, decls))
	}
	text := 0
	for i := range tok.Attrs {
		text += len(tok.Attrs[i].Value)
	}
	v.chargeTrees(1+len(tok.Attrs), text)
	for i := range tok.Attrs {
		a := &tok.Attrs[i]
		nt := v.attrType(qnameOf(a.Name), fr, a.Value)
		for _, t := range v.trees {
			treeErr(t.tree.Attribute(a.Name.Space, a.Name.Local, a.Name.Prefix, a.Value, nt))
		}
	}
	// Atrybuty z wartości domyślnej należą do [attributes] w PSVI.
	for _, ta := range v.attrs {
		if !ta.defaulted {
			continue
		}
		lex := ta.lexical
		v.chargeTrees(1, len(lex))
		prefix := v.prefixOf(ta.name.Space)
		nt := v.typedNode(ta.st, ta.value, lex)
		for _, t := range v.trees {
			treeErr(t.tree.Attribute(ta.name.Space, ta.name.Local, prefix, lex, nt))
		}
	}
}

// inScope zwraca przestrzenie nazw w zasięgu bieżącego elementu (korzeń drzewa nie ma przodków, od których
// mógłby je dziedziczyć).
func (v *validator) inScope() []xpath.Namespace {
	var out []xpath.Namespace
	seen := map[string]bool{}
	for i := len(v.ns) - 1; i >= 0; i-- {
		b := v.ns[i]
		if seen[b.prefix] {
			continue
		}
		seen[b.prefix] = true
		if b.uri != "" {
			out = append(out, xpath.Namespace{Prefix: b.prefix, URI: b.uri})
		}
	}
	return out
}

// prefixOf szuka prefiksu przestrzeni nazw space w zasięgu bieżącego elementu ("" gdy go nie ma).
func (v *validator) prefixOf(space string) string {
	if space == "" {
		return ""
	}
	for i := len(v.ns) - 1; i >= 0; i-- {
		if b := v.ns[i]; b.uri == space && b.prefix != "" {
			if u, ok := v.LookupPrefix(b.prefix); ok && u == space {
				return b.prefix
			}
		}
	}
	return ""
}

// attrType zwraca typ atrybutu q bieżącego elementu: typ z deklaracji, gdy wartość jest poprawna, inaczej
// atrybut bez typu (xs:untypedAtomic, XDM 3.3.2 dla [validity] innego niż valid).
func (v *validator) attrType(q schema.QName, fr *frame, lex string) xpath.NodeType {
	if fr.mode == modeSkip {
		return xpath.NodeType{}
	}
	for _, ta := range v.attrs {
		if ta.name == q && ta.ok && ta.st != nil && !ta.defaulted {
			return v.typedNode(ta.st, ta.value, lex)
		}
	}
	return xpath.NodeType{}
}

// typedNode to typ węzła o typie prostym st i poprawnej wartości val zapisanej jako lex.
func (v *validator) typedNode(st *schema.SimpleType, val datatypes.Value, lex string) xpath.NodeType {
	return xpath.NodeType{Type: schema.BuiltinName(st), Kind: xpath.Typed, Value: v.atoms(st, val, lex)}
}

// treeText kopiuje tekst bieżącego elementu. Białe znaki w treści tylko z elementami nie tworzą węzłów
// tekstowych (XDM 3.3.1.3, węzły z PSVI).
func (v *validator) treeText(tok *xmlreader.Token) {
	if len(v.trees) == 0 || len(v.stack) == 0 || len(tok.Data) == 0 {
		return
	}
	fr := v.stack[len(v.stack)-1]
	if tok.Whitespace && fr.mode != modeSkip && fr.ct != nil && fr.ct.Content == schema.ContentElementOnly {
		return
	}
	v.chargeTrees(1, len(tok.Data))
	s := string(tok.Data)
	for _, t := range v.trees {
		treeErr(t.tree.Text(s))
	}
}

// treeEnd zamyka element fr w otwartych drzewach. Gdy fr jest korzeniem drzewa, zamyka je bez typu i ocenia
// asercje; potem zamyka fr w drzewach przodków z typem, który ustaliła walidacja (z wynikiem asercji).
func (v *validator) treeEnd(fr *frame) {
	if len(v.trees) == 0 {
		return
	}
	if last := v.trees[len(v.trees)-1]; last.depth == fr.depth {
		v.trees = v.trees[:len(v.trees)-1]
		treeErr(last.tree.EndElement(xpath.NodeType{}))
		v.checkAssertions(fr, last.tree)
	}
	if len(v.trees) == 0 {
		return
	}
	nt := v.elementType(fr)
	for _, t := range v.trees {
		treeErr(t.tree.EndElement(nt))
	}
}

// elementType to typ elementu fr w drzewie przodka (XDM 3.3.1.1): element nieoceniony albo z błędem w swoim
// poddrzewie ma typ xs:anyType bez typowanej wartości.
func (v *validator) elementType(fr *frame) xpath.NodeType {
	untyped := xpath.NodeType{Type: "anyType", Kind: xpath.Untyped}
	if fr.mode == modeSkip || fr.typ == nil || len(v.errs) > fr.errMark {
		return untyped
	}
	if fr.nilled {
		t := "anyType"
		if st, ok := fr.typ.(*schema.SimpleType); ok {
			t = schema.BuiltinName(st)
		}
		return xpath.NodeType{Type: t, Kind: xpath.Typed, Nilled: true}
	}
	if st, ok := fr.typ.(*schema.SimpleType); ok {
		if !fr.valueOK {
			return untyped
		}
		return v.typedNode(st, fr.value, fr.lexical)
	}
	ct := fr.ct
	if ct == nil || schema.IsAnyType(ct) {
		return untyped
	}
	switch ct.Content {
	case schema.ContentSimple:
		if !fr.valueOK {
			return untyped
		}
		return xpath.NodeType{Type: "anyType", Kind: xpath.Typed, Value: v.atoms(fr.st, fr.value, fr.lexical)}
	case schema.ContentEmpty:
		return xpath.NodeType{Type: "anyType", Kind: xpath.Typed}
	case schema.ContentElementOnly:
		return xpath.NodeType{Type: "anyType", Kind: xpath.Absent}
	}
	return untyped
}

// checkAssertions ocenia asercje typu elementu fr na jego drzewie (Assertion Satisfied, 3.13.4.1). $value to
// wartość treści prostej, gdy element nie jest dotąd błędny ani pusty przez xsi:nil (klauzula 2.3).
func (v *validator) checkAssertions(fr *frame, tree xpath.Tree) {
	var value []xpath.Atomic
	if len(v.errs) == fr.errMark && !fr.nilled && fr.ct.Content == schema.ContentSimple && fr.valueOK {
		value = v.atoms(fr.st, fr.value, fr.lexical)
	}
	limits := v.ctx.XPath
	for _, a := range fr.ct.Assertions {
		if a.Expr == nil {
			continue
		}
		ok, err := a.Expr.Evaluate(context.Background(), tree, value, limits)
		if err != nil && errors.Is(err, xpath.ErrLimit) {
			panic(stop{fmt.Errorf("%w: assertion %q on element %s at %s: %v", ErrLimit, a.Test, fr.name, v.pathOf(fr), err)})
		}
		if ok && err == nil {
			continue
		}
		msg := fmt.Sprintf("element %s does not satisfy the assertion %q", fr.name, a.Test)
		if err != nil {
			msg += fmt.Sprintf(" (its evaluation failed: %v)", err)
		}
		v.report(Error{Code: CodeAssertion, Line: fr.line, Column: fr.col, Path: v.pathOf(fr), Name: fr.name.Local,
			Namespace: fr.name.Space, Value: a.Test, Message: msg})
	}
}

// atoms to reprezentacja XDM poprawnej wartości val typu st zapisanej jako lex (schema.XDMValue); unia bez
// aktywnego członka daje wartość bez typu.
func (v *validator) atoms(st *schema.SimpleType, val datatypes.Value, lex string) []xpath.Atomic {
	out, ok := schema.XDMValue(st, val, lex, &v.ctx)
	if !ok {
		return []xpath.Atomic{{Type: "untypedAtomic", Lexical: stringOf(val)}}
	}
	return out
}

// inhAttr to atrybut przodka, który może być dziedziczony (XSD 1.1, 3.3.5.6): przypisany użyciu albo deklaracji
// z {inheritable} = true.
type inhAttr struct {
	name          schema.QName
	prefix, value string
}

// pushInherited zapisuje atrybut bieżącego elementu, który dzieci mogą dziedziczyć.
func (v *validator) pushInherited(name schema.QName, prefix, value string) {
	v.inh = append(v.inh, inhAttr{name: name, prefix: prefix, value: value})
}

// selectType wybiera typ elementu z tabeli typów (Type Alternative Validation Rules, 3.12.4): testy alternatyw
// po kolei na drzewie z samym elementem, jego atrybutami i atrybutami dziedziczonymi, których element nie ma;
// pierwsza prawdziwa wybiera typ, błąd dynamiczny to fałsz, a gdy żadna nie jest prawdziwa, typ domyślny.
func (v *validator) selectType(fr *frame, tok *xmlreader.Token, tt *schema.TypeTable) schema.Type {
	if len(tt.Alternatives) == 0 || v.sch.XPath == nil {
		return tt.Default.Type
	}
	t := v.sch.XPath.NewTree(v.treeOptions(fr))
	treeErr(t.StartElement(tok.Name.Space, tok.Name.Local, tok.Name.Prefix, v.inScope()))
	own := make(map[schema.QName]bool, len(tok.Attrs))
	for i := range tok.Attrs {
		a := &tok.Attrs[i]
		own[qnameOf(a.Name)] = true
		treeErr(t.Attribute(a.Name.Space, a.Name.Local, a.Name.Prefix, a.Value, xpath.NodeType{}))
	}
	// Najbliższy przodek wygrywa (3.3.5.6, punkt 2), więc idziemy od końca stosu.
	for i := len(v.inh) - 1; i >= 0; i-- {
		a := v.inh[i]
		if own[a.name] {
			continue
		}
		own[a.name] = true
		prefix := a.prefix
		if a.name.Space != "" {
			if p := v.prefixOf(a.name.Space); p != "" {
				prefix = p
			}
		}
		treeErr(t.Attribute(a.name.Space, a.name.Local, prefix, a.value, xpath.NodeType{}))
	}
	treeErr(t.EndElement(xpath.NodeType{}))
	limits := v.ctx.XPath
	for _, ta := range tt.Alternatives {
		if ta.Expr == nil {
			continue
		}
		ok, err := ta.Expr.Evaluate(context.Background(), t, nil, limits)
		if err != nil && errors.Is(err, xpath.ErrLimit) {
			panic(stop{fmt.Errorf("%w: type alternative %q on element %s: %v", ErrLimit, ta.Test, qnameOf(tok.Name), err)})
		}
		if ok && err == nil {
			return ta.Type
		}
	}
	return tt.Default.Type
}

// treeOptions daje opcje drzewa z korzeniem w elemencie fr: limity i adres bazowy poza korzeniem (adres
// bazowy rodzica, xpath.TreeOptions.BaseURI).
func (v *validator) treeOptions(fr *frame) xpath.TreeOptions {
	base := v.opts.BaseURI
	if fr.depth > 0 {
		base = v.stack[fr.depth-1].base
	}
	return xpath.TreeOptions{MaxNodes: v.opts.AssertionNodes, MaxText: v.opts.AssertionText, BaseURI: base}
}

// setBase ustala adres bazowy elementu fr (XML Base, 4.2): adres rodzica (albo nazwa dokumentu) rozwinięty przez
// własny xml:base. Liczymy go tylko ze schematem z XPath, bo czyta go wyłącznie fn:base-uri.
func (v *validator) setBase(fr *frame, tok *xmlreader.Token) {
	base := v.opts.BaseURI
	if fr.depth > 0 {
		base = v.stack[fr.depth-1].base
	}
	for i := range tok.Attrs {
		if a := &tok.Attrs[i]; a.Name.Space == schema.NamespaceXML && a.Name.Local == "base" {
			base = resolveURI(base, a.Value)
		}
	}
	fr.base = base
}

// resolveURI rozwija odwołanie ref względem base (RFC 3986, 5.2); gdy któreś nie jest poprawnym URI, zostaje
// samo odwołanie.
func resolveURI(base, ref string) string {
	r, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	b, err := url.Parse(base)
	if err != nil || base == "" {
		return ref
	}
	out := b.ResolveReference(r)
	// Względny adres bazowy (nazwa dokumentu w fs.FS) zostaje względny: ResolveReference dokleja wtedy „/”.
	if !b.IsAbs() && b.Host == "" && !strings.HasPrefix(base, "/") && !r.IsAbs() && !strings.HasPrefix(ref, "/") {
		out.Path = strings.TrimPrefix(out.Path, "/")
	}
	return out.String()
}
