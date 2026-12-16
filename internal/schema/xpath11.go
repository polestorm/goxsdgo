package schema

import (
	"context"
	"errors"
	"maps"
	"strings"

	"github.com/polestorm/goxsdgo/internal/datatypes"
	"github.com/polestorm/goxsdgo/xsd/xpath"
)

// Wyrażenia XPath XSD 1.1 (ADR 0016, etap 11.4): asercje (xs:assert, faseta xs:assertion) i testy alternatyw typów
// (xs:alternative). Rdzeń nie ma silnika XPath; kompiluje je silnik z Config.XPath (moduł xsd11).

// Assertion to asercja (3.13): {test} jako źródło i wyrażenie skompilowane przez silnik.
type Assertion struct {
	Test string
	Expr xpath.Expr
	Pos  Position
}

// staticContext składa kontekst statyczny wyrażenia z elementu n (XML Representation of Assertion Schema
// Components, 3.13.2): przestrzenie nazw w zasięgu n, domyślna przestrzeń z xpathDefaultNamespace elementu n
// albo elementu schema, adres bazowy dokumentu.
func (l *loader) staticContext(n *node) xpath.StaticContext {
	sc := xpath.StaticContext{Namespaces: map[string]string{}, BaseURI: n.doc.path}
	seen := map[string]bool{}
	for x := n; x != nil; x = x.parent {
		for i := len(x.bindings) - 1; i >= 0; i-- {
			b := x.bindings[i]
			if seen[b.Prefix] {
				continue
			}
			seen[b.Prefix] = true
			if b.Prefix != "" && b.URI != "" {
				sc.Namespaces[b.Prefix] = b.URI
			}
		}
	}
	sc.DefaultElementNamespace = l.xpathDefaultNamespace(n)
	return sc
}

// xpathDefaultNamespace rozwiązuje xpathDefaultNamespace elementu n albo, gdy go nie ma, elementu schema
// (3.13.2: ##defaultNamespace to domyślna przestrzeń w zasięgu n, ##targetNamespace docelowa przestrzeń dokumentu,
// ##local brak przestrzeni). Bez atrybutu: brak przestrzeni.
func (l *loader) xpathDefaultNamespace(n *node) string {
	v, ok := n.attr("xpathDefaultNamespace")
	if !ok {
		v, ok = n.doc.root.attr("xpathDefaultNamespace")
	}
	if !ok {
		return ""
	}
	switch v = collapse(v); v {
	case "##defaultNamespace":
		ns, _ := n.lookupPrefix("")
		return ns
	case "##targetNamespace":
		return n.doc.tns
	case "##local":
		return ""
	}
	return v
}

// compileXPath kompiluje wyrażenie z atrybutu attr elementu n. code to kod błędu statycznego wyrażenia
// (as-props-correct.2 dla asercji, ta-props-correct.2 dla alternatyw). Bez silnika zgłasza xsd11-xpath-engine
// i zwraca nil.
func (l *loader) compileXPath(n *node, attr, code string, sc xpath.StaticContext) xpath.Expr {
	src, _ := n.attr(attr)
	if l.cfg.XPath == nil {
		l.errorf(CodeXPathEngine, n.pos(), "xs:%s needs an XPath engine; set xsd.Config.XPath (module github.com/polestorm/goxsdgo/xsd11)", n.local)
		return nil
	}
	e, err := l.cfg.XPath.Compile(src, sc)
	if err != nil {
		l.errorf(code, n.attrPos(attr), "the expression %q of xs:%s is not valid XPath: %v", abbreviateXPath(src), n.local, err)
		return nil
	}
	return e
}

// assertions buduje asercje z dzieci xs:assert (albo xs:assertion dla fasety) elementu der w kolejności dokumentu.
func (l *loader) assertions(der *node, local string) []*Assertion {
	var out []*Assertion
	for _, k := range der.kids {
		if k.space != NamespaceXSD || k.local != local {
			continue
		}
		sc := l.staticContext(k)
		sc.Value = true
		test, _ := k.attr("test")
		out = append(out, &Assertion{Test: test, Expr: l.compileXPath(k, "test", CodeAssertionProps+".2", sc), Pos: k.pos()})
	}
	return out
}

// buildComplexAssertions ustala {assertions} typu złożonego (3.4.2.6): asercje typu bazowego (złożonego), potem
// asercje z dzieci xs:assert elementu complexType, restriction albo extension.
func (l *loader) buildComplexAssertions(n *node, ct *ComplexType) {
	der := n
	for _, k := range []string{"simpleContent", "complexContent"} {
		if c := n.kid(k); c != nil {
			if d := c.kid("restriction"); d != nil {
				der = d
			} else if d := c.kid("extension"); d != nil {
				der = d
			}
		}
	}
	var out []*Assertion
	if b, ok := ct.Base.(*ComplexType); ok && b != ct {
		out = append(out, b.Assertions...)
	}
	own := l.assertions(der, "assert")
	if len(own) == 0 {
		ct.Assertions = out
		return
	}
	ct.Assertions = append(out[:len(out):len(out)], own...)
}

// abbreviateXPath skraca wyrażenie do komunikatu.
func abbreviateXPath(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 80 {
		return s[:77] + "..."
	}
	return s
}

// buildAssertionFacet ustala fasetę assertions typu prostego st, restrykcji base w elemencie k (część 2,
// 4.3.13.2): asercje bazy, potem własne xs:assertion. Typ bez własnych asercji dziedziczy funkcję sprawdzającą
// bazy razem z aspektami (datatypes.Restrict).
func (l *loader) buildAssertionFacet(k *node, st, base *SimpleType) {
	own := l.assertions(k, "assertion")
	if len(own) == 0 {
		st.Assertions = base.Assertions
		return
	}
	all := append(base.Assertions[:len(base.Assertions):len(base.Assertions)], own...)
	st.Assertions = all
	st.DT.SetAssertions(assertionFacet(st, all))
}

// assertionFacet sprawdza wartość według asercji (Assertions Valid, część 2, 4.3.13.3): każda ma dać prawdę
// bez błędu, z $value równym reprezentacji XDM wartości względem st i bez elementu kontekstu. Błąd oceny trafia
// do Cause, żeby walidator rozpoznał przekroczenie limitu (xpath.ErrLimit).
func assertionFacet(st *SimpleType, all []*Assertion) datatypes.AssertFunc {
	return func(v datatypes.Value, lex string, ctx *datatypes.Context) *datatypes.Error {
		value, ok := XDMValue(st, v, lex, ctx)
		if !ok {
			return &datatypes.Error{Code: datatypes.CodeAssertions, Value: lex, Facet: "assertion", Detail: "the value has no XDM representation"}
		}
		steps := 0
		if ctx != nil {
			steps = max(ctx.XPathSteps, 0)
		}
		for _, a := range all {
			if a.Expr == nil {
				continue
			}
			ok, err := a.Expr.Evaluate(context.Background(), nil, value, xpath.Limits{MaxSteps: steps})
			if ok && err == nil {
				continue
			}
			return &datatypes.Error{Code: datatypes.CodeAssertions, Value: lex, Facet: "assertion", Detail: a.Test, Cause: err,
				Fatal: errors.Is(err, xpath.ErrLimit)}
		}
		return nil
	}
}

// XDMValue zwraca reprezentację XDM poprawnej wartości v typu prostego st zapisanej jako lex (część 2,
// 4.3.13.3): typ atomowy daje jedną wartość najbliższego typu wbudowanego, lista wartości swoich elementów, unia
// wartość aktywnego członka (pierwszego, który przyjmuje lex). Drugi wynik false: unia bez aktywnego członka.
// Wartość idzie w postaci kanonicznej, z wyjątkiem dateTime i time, które pakiet datatypes sprowadza do UTC,
// a XDM zachowuje ich strefę: te idą w postaci z dokumentu.
func XDMValue(st *SimpleType, v datatypes.Value, lex string, ctx *datatypes.Context) ([]xpath.Atomic, bool) {
	if st == nil || st.DT == nil {
		return nil, true
	}
	switch st.DT.Variety() {
	case datatypes.List:
		lst, _ := v.(datatypes.ListValue)
		if st.Item == nil {
			return nil, true
		}
		items := strings.Fields(lex)
		if len(items) != len(lst) {
			items = nil
		}
		out := make([]xpath.Atomic, 0, len(lst))
		for i, it := range lst {
			l := ""
			if items != nil {
				l = items[i]
			}
			x, ok := XDMValue(st.Item, it, l, ctx)
			if !ok {
				return nil, false
			}
			out = append(out, x...)
		}
		return out, true
	case datatypes.Union:
		if lex == "" {
			lex = datatypes.Canonical(v)
		}
		for _, m := range st.Members {
			if m.DT == nil {
				continue
			}
			if mv, err := m.DT.Validate(lex, ctx); err == nil {
				return XDMValue(m, mv, lex, ctx)
			}
		}
		return nil, false
	}
	name := BuiltinName(st)
	switch name {
	case "anySimpleType", "anyAtomicType":
		if lex == "" {
			lex = datatypes.Canonical(v)
		}
		return []xpath.Atomic{{Type: "untypedAtomic", Lexical: lex}}, true
	}
	if q, ok := v.(datatypes.QNameValue); ok {
		return []xpath.Atomic{{Type: name, Lexical: q.Local, Namespace: q.Namespace}}, true
	}
	if k := v.Kind(); (k == datatypes.KindDateTime || k == datatypes.KindTime) && lex != "" {
		return []xpath.Atomic{{Type: name, Lexical: strings.TrimSpace(lex)}}, true
	}
	return []xpath.Atomic{{Type: name, Lexical: st.DT.Canonical(v)}}, true
}

// BuiltinName to nazwa najbliższego typu wbudowanego, z którego st jest wyprowadzony.
func BuiltinName(st *SimpleType) string {
	for b := st; b != nil; {
		if b.Builtin {
			return b.Name.Local
		}
		next, _ := b.Base.(*SimpleType)
		b = next
	}
	return "anySimpleType"
}

// buildTypeTable buduje {type table} deklaracji elementu n (XSD 1.1, 3.3.2.1): alternatywy z testem
// w kolejności dokumentu; ostatnia xs:alternative bez testu jest domyślna, a gdy ostatnia ma test, domyślny jest
// typ deklaracji.
func (l *loader) buildTypeTable(n *node, e *ElementDecl) *TypeTable {
	var alts []*node
	for _, k := range n.kids {
		if k.is("alternative") {
			alts = append(alts, k)
		}
	}
	if len(alts) == 0 {
		return nil
	}
	tt := &TypeTable{}
	for i, k := range alts {
		ta := l.typeAlternative(k)
		switch {
		case ta.HasTest:
			tt.Alternatives = append(tt.Alternatives, ta)
		case i == len(alts)-1:
			tt.Default = ta
		default:
			l.errorf(CodeElementRep+".5", k.pos(), "every xs:alternative but the last must have a test attribute")
		}
	}
	if tt.Default == nil {
		tt.Default = &TypeAlternative{Type: e.Type, Pos: e.Pos}
	}
	return tt
}

// typeAlternative buduje alternatywę z elementu xs:alternative k (3.12.2): typ z atrybutu type albo z typu
// anonimowego, dokładnie jedno z nich (src-ta); test kompiluje silnik.
func (l *loader) typeAlternative(k *node) *TypeAlternative {
	ta := &TypeAlternative{Pos: k.pos()}
	typeAttr, hasType := k.attr("type")
	st, ct := k.kid("simpleType"), k.kid("complexType")
	count := 0
	for _, b := range []bool{hasType, st != nil, ct != nil} {
		if b {
			count++
		}
	}
	if count != 1 {
		l.errorf(CodeTypeAlternativeRep, k.pos(), "xs:alternative must have exactly one of a type attribute, a simpleType child and a complexType child")
	}
	switch {
	case hasType:
		if t, _ := l.typeDef(k, "type", typeAttr, false); t != nil {
			ta.Type = t
		}
	case st != nil:
		t := &SimpleType{}
		l.buildSimpleType(st, t)
		ta.Type = t
	case ct != nil:
		t := &ComplexType{}
		ta.Type = t
		l.queue = append(l.queue, func() { l.buildComplexType(ct, t) })
	}
	if ta.Type == nil {
		ta.Type = anyType
	}
	if test, ok := k.attr("test"); ok {
		ta.Test, ta.HasTest = test, true
		ta.Context = l.staticContext(k)
		ta.Context.TypeAlternative = true
		ta.Expr = l.compileXPath(k, "test", CodeTypeAlternativeProps+".2", ta.Context)
	}
	return ta
}

// checkTypeTable sprawdza Element Declaration Properties Correct, punkt 7 (3.3.6.1): typ każdej alternatywy
// i alternatywy domyślnej da się podstawić za typ deklaracji z jej blokadami albo jest xs:error.
func (l *loader) checkTypeTable(e *ElementDecl) {
	tt := e.TypeTable
	for _, ta := range append(tt.Alternatives[:len(tt.Alternatives):len(tt.Alternatives)], tt.Default) {
		if IsErrorType(ta.Type) || ValidlySubstitutable(ta.Type, e.Type, e.Block) {
			continue
		}
		l.errorf(CodeElementProps+".7", ta.Pos, "the type %s of a type alternative is not validly substitutable for the type %s of element %s",
			typeLabel(ta.Type), typeLabel(e.Type), e.Name)
	}
}

// ValidlySubstitutable mówi, czy typ s da się podstawić za t z blokadami k (3.3.4.2): dwa typy złożone przez
// Type Derivation OK (Complex) z k i {prohibited substitutions} typu t, inaczej z samym k.
func ValidlySubstitutable(s, t Type, k DerivationSet) bool {
	if s == t {
		return true
	}
	if tc, ok := t.(*ComplexType); ok {
		if _, sc := s.(*ComplexType); sc {
			k |= tc.Block
		}
	}
	return derivedOK(s, t, k)
}

// equivalentTables mówi, czy tabele typów są równoważne (3.8.6.3): obie nieobecne albo obie obecne z tyloma
// samymi alternatywami po kolei i równoważną alternatywą domyślną.
func equivalentTables(a, b *TypeTable) bool {
	if a == nil || b == nil {
		return a == b
	}
	if len(a.Alternatives) != len(b.Alternatives) {
		return false
	}
	for i := range a.Alternatives {
		if !equivalentAlternatives(a.Alternatives[i], b.Alternatives[i]) {
			return false
		}
	}
	return equivalentAlternatives(a.Default, b.Default)
}

// equivalentAlternatives sprawdza warunek wystarczający równoważności alternatyw z 3.8.6.3 (ten, który każdy
// procesor musi rozpoznać): te same powiązania przestrzeni nazw, przestrzeń domyślna, adres bazowy i wyrażenie
// oraz ten sam typ. Innej równoważności nie wykrywamy, co rekomendacja dopuszcza.
func equivalentAlternatives(x, y *TypeAlternative) bool {
	if x == y {
		return true
	}
	return x.HasTest == y.HasTest && x.Test == y.Test && x.Type == y.Type &&
		x.Context.DefaultElementNamespace == y.Context.DefaultElementNamespace && x.Context.BaseURI == y.Context.BaseURI &&
		maps.Equal(x.Context.Namespaces, y.Context.Namespaces)
}
