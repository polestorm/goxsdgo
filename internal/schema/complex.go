package schema

import (
	"cmp"
	"slices"

	"github.com/polestorm/goxsdgo/internal/datatypes"
)

const complexMask = DerivationExtension | DerivationRestriction

func boolAttr(n *node, name string) (bool, bool) {
	v, ok := n.attr(name)
	if !ok {
		return false, false
	}
	v = collapse(v)
	return v == "true" || v == "1", true
}

// buildComplexType wypełnia ct z elementu xs:complexType n (3.4.2).
func (l *loader) buildComplexType(n *node, ct *ComplexType) {
	initBuiltins()
	ct.Pos = n.pos()
	l.sch.ComplexTypes = append(l.sch.ComplexTypes, ct)
	ct.Abstract, _ = boolAttr(n, "abstract")
	if n.parent != nil && (n.parent.is("schema") || n.parent.is("redefine")) {
		ct.Final = finalOf(n, complexMask)
		ct.Block = blockOf(n, complexMask)
	}
	// Wartości zastępcze na wypadek błędu.
	ct.Base, ct.Derivation = anyType, DerivationRestriction
	mixedType, _ := boolAttr(n, "mixed")

	sc, cc := n.kid("simpleContent"), n.kid("complexContent")
	switch {
	case sc != nil:
		l.buildSimpleContent(sc, ct)
	case cc != nil:
		var der *node
		for _, k := range cc.xsdKids() {
			der = k
			break
		}
		if der == nil {
			return
		}
		mixed := mixedType
		if v, ok := boolAttr(cc, "mixed"); ok {
			if _, both := n.attr("mixed"); both && v != mixedType && n.doc.xsd11 {
				// XSD 1.1, src-ct.5 (3.4.3): mixed na complexType i complexContent musi mieć tę samą wartość.
				l.errorf(CodeComplexTypeRep+".5", cc.attrPos("mixed"), "mixed on complexContent (%t) differs from mixed on complexType (%t)", v, mixedType)
			}
			mixed = v
		}
		base := l.complexBase(der, ct)
		baseCT, isCT := base.(*ComplexType)
		if base != nil && !isCT {
			l.errorf(CodeComplexTypeRep+".1", der.attrPos("base"), "the base of complex content must be a complex type, %s is simple", typeLabel(base))
		}
		if !isCT {
			baseCT = anyType
		}
		ct.Base = baseCT
		if der.local == "extension" {
			ct.Derivation = DerivationExtension
		}
		l.buildComplexContent(der, ct, baseCT, mixed)
	default:
		ct.Base, ct.Derivation = anyType, DerivationRestriction
		l.buildComplexContent(n, ct, anyType, mixedType)
	}
	if n.doc.xsd11 {
		l.buildComplexAssertions(n, ct)
	}
}

// complexBase rozwiązuje atrybut base elementu restriction albo extension i buduje typ bazowy.
func (l *loader) complexBase(der *node, ct *ComplexType) Type {
	v, ok := der.attr("base")
	if !ok {
		return nil
	}
	return l.ensuredType(der, "base", v, true, CodeComplexTypeProps+".3")
}

// buildSimpleContent obsługuje wariant xs:simpleContent (3.4.2, Complex Type Definition with simple content).
func (l *loader) buildSimpleContent(sc *node, ct *ComplexType) {
	var der *node
	for _, k := range sc.xsdKids() {
		der = k
		break
	}
	ct.Content = ContentSimple
	ct.SimpleContent = anySimple
	if der == nil {
		return
	}
	base := l.complexBase(der, ct)
	if base == nil {
		l.buildAttributes(der, ct, nil, der.local == "restriction")
		return
	}
	ct.Base = base
	baseCT, isCT := base.(*ComplexType)
	if der.local == "extension" {
		ct.Derivation = DerivationExtension
		switch {
		case isCT && baseCT.Content == ContentSimple:
			ct.SimpleContent = baseCT.SimpleContent
		case isCT:
			l.errorf(CodeComplexTypeRep+".2.1", der.attrPos("base"), "simple content extension needs a base with simple content or a simple type; %s has complex content", typeLabel(base))
		default:
			ct.SimpleContent = base.(*SimpleType)
		}
		l.buildAttributes(der, ct, baseCT, false)
		return
	}
	ct.Derivation = DerivationRestriction
	inner := der.kid("simpleType")
	var start *SimpleType
	switch {
	case !isCT:
		l.errorf(CodeComplexTypeRep+".2.1", der.attrPos("base"), "simple content restriction needs a complex base type, %s is simple", typeLabel(base))
	case baseCT.Content == ContentSimple:
		start = baseCT.SimpleContent
		if inner != nil {
			start = &SimpleType{}
			l.buildSimpleType(inner, start)
		}
	case baseCT.Content == ContentMixed && emptiable(baseCT.Particle):
		if inner == nil {
			l.errorf(CodeComplexTypeRep+".2.2", der.pos(), "restricting mixed content to simple content requires a simpleType child")
		} else {
			start = &SimpleType{}
			l.buildSimpleType(inner, start)
		}
	default:
		l.errorf(CodeComplexTypeRep+".2.1", der.attrPos("base"), "simple content restriction needs a base with simple content or emptiable mixed content")
	}
	if (start == anySimple || start == anyAtomic) && l.cfg.XSD11 {
		// XSD 1.1 (3.4.2.2, błąd 14559): restrykcja treści prostej tworzy zawsze nowy typ prosty, a typ z bazą
		// anySimpleType narusza Derivation Valid (Restriction, Simple) 1.1.
		l.errorf(CodeSimpleRestricts+".1.1", der.pos(), "anySimpleType cannot be the base of a restriction")
		start = nil
	}
	if start != nil {
		ct.SimpleContent = start
		if specs := facetSpecs(der); len(specs) > 0 || der.doc.xsd11 && der.kid("assertion") != nil {
			if start == anySimple {
				l.errorf(CodeSimpleRestricts+".1.1", der.pos(), "anySimpleType cannot be the base of a restriction")
			} else if dt, err := datatypes.Restrict(start.DT, specs, dtContext(der)); err != nil {
				l.datatypeError(err, der)
			} else {
				st := &SimpleType{DT: dt, Base: start, Item: start.Item, Members: start.Members, Pos: der.pos(),
					members11: start.members11, unionFacets: start.members11 != nil}
				if der.doc.xsd11 {
					l.buildAssertionFacet(der, st, start)
				}
				l.simpleTypes = append(l.simpleTypes, st)
				ct.SimpleContent = st
			}
		}
	}
	if isCT {
		l.buildAttributes(der, ct, baseCT, true)
	} else {
		l.buildAttributes(der, ct, nil, true)
	}
}

// buildComplexContent obsługuje wariant xs:complexContent i skrót bez niego (3.4.2, Complex Type Definition
// with complex content). der to element restriction albo extension (albo sam complexType dla skrótu).
func (l *loader) buildComplexContent(der *node, ct *ComplexType, base *ComplexType, mixed bool) {
	var pn *node
	for _, k := range der.xsdKids() {
		switch k.local {
		case "group", "all", "choice", "sequence":
			pn = k
		}
		if pn != nil {
			break
		}
	}
	// ·effective content· (punkt 2): pusta albo cząstka.
	var eff *Particle
	empty := pn == nil
	if pn != nil {
		switch pn.local {
		case "all", "sequence":
			empty = len(pn.xsdKids()) == 0
		case "choice":
			if len(pn.xsdKids()) == 0 {
				if mn, ok := pn.attr("minOccurs"); ok && isZero(mn) {
					empty = true
				}
			}
		}
		if !empty {
			eff = l.buildParticle(pn, ct, contentTop)
			if eff == nil {
				empty = true // minOccurs = maxOccurs = 0: cząstka nie odpowiada żadnemu komponentowi
			}
		}
	}
	explicitEmpty := empty
	if empty && mixed {
		eff = &Particle{MinOccurs: 1, MaxOccurs: 1, Term: &ModelGroup{Compositor: CompositorSequence, Pos: der.pos()}, Pos: der.pos()}
		empty = false
	}
	kind := ContentElementOnly
	if mixed {
		kind = ContentMixed
	}
	isExtension := der.local == "extension"
	switch {
	case !isExtension:
		if empty {
			ct.Content = ContentEmpty
		} else {
			ct.Content, ct.Particle = kind, eff
		}
	case empty && base.Content == ContentSimple && l.cfg.XSD11:
		// XSD 1.1 (3.4.2.3.3 punkt 4.2.1): przy bazie z treścią prostą typ dostaje treść pustą, a cos-ct-extends
		// 1.4 nie dopuszcza pustej treści po prostej; XSD 1.0 przejmował treść bazy.
		l.errorf(CodeExtends+".1.4", der.pos(), "complex content cannot extend %s, which has simple content", typeLabel(base))
		ct.Content = ContentEmpty
	case empty:
		ct.Content, ct.SimpleContent, ct.Particle = base.Content, base.SimpleContent, base.Particle
	case base.Content == ContentEmpty:
		ct.Content, ct.Particle = kind, eff
	case base.Content == ContentSimple:
		l.errorf(CodeExtends+".1.4", der.pos(), "complex content cannot extend %s, which has simple content", typeLabel(base))
		ct.Content, ct.Particle = kind, eff
	default:
		ct.Content = kind
		switch {
		case l.cfg.XSD11 && isAll(base.Particle) && explicitEmpty:
			// XSD 1.1 (3.4.2.3.3 punkt 4.2.3.1): treść mieszana bez cząstki zostawia grupę all bazy.
			ct.Particle = base.Particle
		case l.cfg.XSD11 && isAll(base.Particle) && isAll(eff):
			// XSD 1.1 (punkt 4.2.3.2): all rozszerzone przez all to jedna grupa all z cząstkami bazy i nowymi.
			if eff.MinOccurs != base.Particle.MinOccurs { // Particle Valid (Extension) 3.1 (3.9.6.2)
				l.errorf(CodeExtends+".1.4.3.2.2.2", eff.Pos, "an all group extending the all group of %s must have the same minOccurs", typeLabel(base))
			}
			bg, eg := base.Particle.Term.(*ModelGroup), eff.Term.(*ModelGroup)
			ps := append(append([]*Particle{}, bg.Particles...), eg.Particles...)
			ct.Particle = &Particle{MinOccurs: eff.MinOccurs, MaxOccurs: 1, Pos: eff.Pos,
				Term: &ModelGroup{Compositor: CompositorAll, Particles: ps, Pos: eg.Pos}}
		default:
			ct.Particle = &Particle{MinOccurs: 1, MaxOccurs: 1, Pos: der.pos(), Term: &ModelGroup{Compositor: CompositorSequence,
				Particles: []*Particle{base.Particle, eff}, Pos: der.pos()}}
			if isAll(base.Particle) || isAll(eff) {
				l.errorf(CodeAllLimited+".1.2", der.pos(), "an all group cannot be part of a sequence created by extension")
			}
		}
		if base.Content != kind {
			l.errorf(CodeExtends+".1.4.3.2.2.1", der.pos(), "extension must keep the content of %s mixed or element-only, as it is", typeLabel(base))
		}
	}
	if der.doc.xsd11 {
		l.buildOpenContent(der, ct, base, isExtension)
	}
	// Skrót bez complexContent (der to sam complexType) jest restrykcją anyType.
	l.buildAttributes(der, ct, base, !isExtension)
}

// buildOpenContent wypełnia {content type}.{open content} według XSD 1.1 (3.4.2.3.3, punkty 5 i 6). Wywoływana po
// ustaleniu ·explicit content type· (ct.Content i ct.Particle).
func (l *loader) buildOpenContent(der *node, ct *ComplexType, base *ComplexType, isExtension bool) {
	// {open content} ·explicit content type·: przy rozszerzeniu typu z treścią elementową albo mieszaną to {open
	// content} bazy (punkty 4.2.2 i 4.2.3), w pozostałych przypadkach brak.
	var explicit *OpenContent
	if isExtension && (base.Content == ContentElementOnly || base.Content == ContentMixed) {
		explicit = base.OpenContent
	}
	ct.OpenContent = explicit
	we := der.kid("openContent")
	if we == nil && der.doc.root != nil {
		if d := der.doc.root.kid("defaultOpenContent"); d != nil {
			applies, _ := boolAttr(d, "appliesToEmpty")
			if ct.Content != ContentEmpty || applies {
				we = d
			}
		}
	}
	if we == nil {
		return
	}
	mode, hasMode := we.attr("mode")
	mode = collapse(mode)
	anyNode := we.kid("any")
	if we.is("openContent") {
		switch {
		case (!hasMode || mode != "none") && anyNode == nil:
			l.errorf(CodeOpenContentAny, we.pos(), "openContent with mode %q needs an xs:any child", cmp.Or(mode, "interleave"))
			return
		case hasMode && mode == "none" && anyNode != nil:
			l.errorf(CodeOpenContentAny, we.pos(), "openContent with mode \"none\" must not have an xs:any child")
			return
		}
	}
	if mode == "none" || anyNode == nil {
		return
	}
	w := l.buildWildcard(anyNode)
	if explicit != nil {
		u := *w
		u.Namespaces = wildcardUnion11(w.Namespaces, explicit.Wildcard.Namespaces)
		w = &u
	}
	ct.OpenContent = &OpenContent{Suffix: mode == "suffix", Wildcard: w}
	if ct.Content == ContentEmpty {
		// Punkt 6.2: treść pusta z otwartą treścią staje się elementowa z pustą sekwencją.
		ct.Content = ContentElementOnly
		ct.Particle = &Particle{MinOccurs: 1, MaxOccurs: 1, Pos: der.pos(), Term: &ModelGroup{Compositor: CompositorSequence, Pos: der.pos()}}
	}
}

func isZero(v string) bool {
	v = collapse(v)
	for _, c := range v {
		if c != '0' && c != '+' {
			return false
		}
	}
	return v != ""
}

func isAll(p *Particle) bool {
	if p == nil {
		return false
	}
	g, ok := p.Term.(*ModelGroup)
	return ok && g.Compositor == CompositorAll
}

// buildAttributes wypełnia {attribute uses} i {attribute wildcard} typu z dzieci der (3.4.2). base to typ bazowy
// złożony (nil dla typu prostego), restriction mówi, czy to restrykcja.
func (l *loader) buildAttributes(der *node, ct *ComplexType, base *ComplexType, restriction bool) {
	uses, prohibited, local, groupWilds := l.attributeUses(der, Scope{Parent: ct})
	if der.doc.xsd11 {
		uses, groupWilds = l.defaultAttributeGroup(der, uses, groupWilds)
	}
	complete := l.completeWildcard(der, local, groupWilds)
	own := map[QName]bool{}
	for _, u := range uses {
		own[u.Decl.Name] = true
	}
	ct.Attributes = uses
	if base != nil {
		for _, bu := range base.Attributes {
			if restriction && (own[bu.Decl.Name] || prohibited[bu.Decl.Name]) {
				continue
			}
			ct.Attributes = append(ct.Attributes, bu)
		}
	}
	if restriction {
		ct.AttributeWildcard = complete
		return
	}
	var bw *Wildcard
	if base != nil {
		bw = base.AttributeWildcard
	}
	switch {
	case bw == nil:
		ct.AttributeWildcard = complete
	case complete == nil:
		ct.AttributeWildcard = bw
	default:
		u, ok := wildcardUnion(complete.Namespaces, bw.Namespaces)
		if !ok {
			l.errorf(CodeWildcardUnion, der.pos(), "the union of the attribute wildcards is not expressible")
		}
		ct.AttributeWildcard = &Wildcard{Namespaces: u, Process: complete.Process, Pos: complete.Pos}
	}
}

// defaultAttributeGroup dokleja grupę atrybutów z defaultAttributes elementu schema (XSD 1.1, 3.4.2.4 i 3.4.2.5):
// typ złożony bez defaultAttributesApply="false" dostaje ją tak, jakby miał na końcu <attributeGroup ref="…"/>.
// Użycia już obecne (ta sama grupa podana wprost) nie są powtarzane, bo {attribute uses} to zbiór.
func (l *loader) defaultAttributeGroup(der *node, uses []*AttributeUse, wilds []*Wildcard) ([]*AttributeUse, []*Wildcard) {
	df := der.doc.defaultAttributes
	if df == nil {
		return uses, wilds
	}
	ctn := der
	for ctn != nil && !ctn.is("complexType") {
		ctn = ctn.parent
	}
	if ctn == nil {
		return uses, wilds
	}
	if apply, ok := boolAttr(ctn, "defaultAttributesApply"); ok && !apply {
		return uses, wilds
	}
	if df.state == stateBuilding {
		return uses, wilds
	}
	l.ensure(df)
	ag := df.comp.(*AttributeGroup)
	for _, u := range ag.Uses {
		if !slices.Contains(uses, u) {
			uses = append(uses, u)
		}
	}
	if ag.Wildcard != nil && !slices.Contains(wilds, ag.Wildcard) {
		wilds = append(wilds, ag.Wildcard)
	}
	return uses, wilds
}

// attributeUses buduje użycia atrybutów z dzieci attribute i attributeGroup elementu der. Zwraca użycia, nazwy
// atrybutów z use="prohibited", lokalny symbol wieloznaczny i symbole wieloznaczne grup atrybutów.
func (l *loader) attributeUses(der *node, scope Scope) ([]*AttributeUse, map[QName]bool, *Wildcard, []*Wildcard) {
	var uses []*AttributeUse
	prohibited := map[QName]bool{}
	var local *Wildcard
	var groupWilds []*Wildcard
	for _, k := range der.kids {
		switch {
		case k.is("attribute"):
			u, name, isProhibited := l.buildAttributeUse(k, scope)
			if isProhibited {
				if name.Local != "" {
					prohibited[name] = true
				}
				continue
			}
			if u != nil {
				uses = append(uses, u)
			}
		case k.is("attributeGroup"):
			v, ok := k.attr("ref")
			if !ok {
				continue
			}
			df := l.resolve(k, "ref", v, kindAttributeGroup)
			if df == nil {
				continue
			}
			if df.state == stateBuilding {
				if l.cfg.XSD11 {
					// XSD 1.1 (3.6.2, G.1): cykl grup atrybutów nie jest błędem; każda grupa cyklu dostaje
					// domknięcie przechodnie. Grupy od df do szczytu stosu leżą na cyklu z df; po zbudowaniu df
					// buildAttributeGroup przepisuje im wynik df.
					l.markAttributeGroupCycle(df)
					continue
				}
				l.errorf(CodeAttributeGroupRep+".3", k.attrPos("ref"), "circular attribute group reference to %s", df.name)
				continue
			}
			l.ensure(df)
			ag := df.comp.(*AttributeGroup)
			uses = append(uses, ag.Uses...)
			if ag.Wildcard != nil {
				groupWilds = append(groupWilds, ag.Wildcard)
			}
		case k.is("anyAttribute"):
			local = l.buildWildcard(k)
		}
	}
	return uses, prohibited, local, groupWilds
}

// completeWildcard liczy ·complete wildcard· (3.4.2, {attribute wildcard} punkt 2).
func (l *loader) completeWildcard(der *node, local *Wildcard, groupWilds []*Wildcard) *Wildcard {
	if len(groupWilds) == 0 {
		return local
	}
	var ns NamespaceConstraint
	var process ProcessContents
	start := 0
	if local != nil {
		ns, process = local.Namespaces, local.Process
	} else {
		ns, process = groupWilds[0].Namespaces, groupWilds[0].Process
		start = 1
	}
	for _, g := range groupWilds[start:] {
		x, ok := wildcardIntersect(ns, g.Namespaces)
		if !ok {
			code := CodeComplexTypeRep + ".4"
			if der.is("attributeGroup") {
				code = CodeAttributeGroupRep + ".2"
			}
			l.errorf(code, der.pos(), "the intersection of the attribute wildcards is not expressible")
			return &Wildcard{Namespaces: ns, Process: process, Pos: der.pos()}
		}
		ns = x
	}
	pos := der.pos()
	if local != nil {
		pos = local.Pos
	}
	return &Wildcard{Namespaces: ns, Process: process, Pos: pos}
}

// buildAttributeGroup wypełnia definicję grupy atrybutów (3.6.2).
func (l *loader) buildAttributeGroup(df *def) {
	ag := df.comp.(*AttributeGroup)
	n := df.node
	l.agStack = append(l.agStack, df)
	uses, _, local, groupWilds := l.attributeUses(n, Scope{})
	l.agStack = l.agStack[:len(l.agStack)-1]
	ag.Uses = uses
	ag.Wildcard = l.completeWildcard(n, local, groupWilds)
	for _, m := range l.agCycle[df] {
		mg := m.comp.(*AttributeGroup)
		mg.Uses, mg.Wildcard = ag.Uses, ag.Wildcard
	}
	delete(l.agCycle, df)
	l.checks = append(l.checks, func() { l.checkAttributeGroup(df) })
}

// markAttributeGroupCycle zapisuje grupy atrybutów leżące na cyklu z budowaną grupą df (tryb XSD 1.1).
func (l *loader) markAttributeGroupCycle(df *def) {
	i := len(l.agStack) - 1
	for i >= 0 && l.agStack[i] != df {
		i--
	}
	if i < 0 {
		return
	}
	if l.agCycle == nil {
		l.agCycle = map[*def][]*def{}
	}
	for _, m := range l.agStack[i+1:] {
		if !slices.Contains(l.agCycle[df], m) {
			l.agCycle[df] = append(l.agCycle[df], m)
		}
	}
}
