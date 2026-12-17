package schema

import (
	"strings"

	"github.com/polestorm/goxsdgo/internal/datatypes"
)

// finalChecks sprawdza ograniczenia komponentów, które wymagają zbudowanego schematu, w tym ograniczenia modeli
// zawartości (etap 4, ADR 0007): Unique Particle Attribution (cos-nonambig), Element Declarations Consistent
// (cos-element-consistent) i Particle Valid (Restriction) (cos-particle-restrict, w derivation-ok-restriction.5.4.2
// i src-redefine.6.2.2).
func (l *loader) finalChecks() {
	l.subst = substitutionGroups(l.sch.ElementDecls, l.cfg.XSD11)
	l.rs = newRestrictor(l.subst)
	for _, a := range l.attrDecls {
		l.checkAttributeDecl(a)
	}
	for _, u := range l.attrUses {
		l.checkAttributeUse(u)
	}
	for _, ct := range l.sch.ComplexTypes {
		l.checkComplexType(ct)
		l.checkContentModel(ct)
	}
	l.checkSemanticRestrictions()
	if l.cfg.XSD11 {
		l.computeLocalTypes()
	}
	for _, df := range l.groupRedefs {
		l.checkGroupRedefine(df)
	}
	for _, nt := range l.notationTypes {
		for _, lex := range nt.st.DT.Enumeration() {
			q, ok := l.qname(nt.n, lex)
			if !ok || l.index[kindNotation][q] == nil {
				l.errorf(CodeResolve, nt.n.pos(), "enumeration value %q of a NOTATION type is not a declared notation", lex)
			}
		}
	}
}

func isID(t Type) bool {
	idt := datatypes.Builtin("ID")
	switch t := t.(type) {
	case *SimpleType:
		return t.DT.IsDerivedFrom(idt)
	case *ComplexType:
		return t.Content == ContentSimple && t.SimpleContent != nil && t.SimpleContent.DT.IsDerivedFrom(idt)
	}
	return false
}

func (l *loader) checkAttributeDecl(a *AttributeDecl) {
	if a.Name.Local == "xmlns" {
		l.errorf(CodeNoXMLNS, a.Pos, "an attribute cannot be named xmlns")
	}
	if a.Name.Space == NamespaceXSI {
		l.errorf(CodeNoXSI, a.Pos, "attributes in the XML Schema instance namespace cannot be declared")
	}
	if l.bareNotation(a.Type) {
		l.errorf(datatypes.CodeNotationEnumeration, a.Pos, "an attribute cannot use NOTATION directly; derive a type with enumeration")
	}
	if a.Value != nil {
		if err := valueOf(a.Value, a.Type); err != nil {
			l.errorf(CodeAttributeProps+".2", a.Pos, "the %s value %q is not valid for the attribute type: %v", vcKind(a.Value), a.Value.Lexical, err)
		}
		if isID(a.Type) && !l.cfg.XSD11 { // XSD 1.1 (G.1.7) pozwala na wartość domyślną i stałą ID
			l.errorf(CodeAttributeProps+".3", a.Pos, "an attribute of type ID cannot have a default or fixed value")
		}
	}
}

func vcKind(vc *ValueConstraint) string {
	if vc.Fixed {
		return "fixed"
	}
	return "default"
}

func (l *loader) checkAttributeUse(u *AttributeUse) {
	if u.Value == nil {
		return
	}
	if err := valueOf(u.Value, u.Decl.Type); err != nil {
		l.errorf(CodeAttributeProps+".2", u.Pos, "the %s value %q is not valid for the attribute type: %v", vcKind(u.Value), u.Value.Lexical, err)
		return
	}
	if isID(u.Decl.Type) && !l.cfg.XSD11 {
		l.errorf(CodeAttributeProps+".3", u.Pos, "an attribute of type ID cannot have a default or fixed value")
	}
	if d := u.Decl.Value; d != nil && d.Fixed {
		if d.Value == nil {
			_ = valueOf(d, u.Decl.Type)
		}
		if !u.Value.Fixed || d.Value == nil || !datatypes.Identical(u.Value.Value, d.Value) {
			l.errorf(CodeAttributeUseProps+".2", u.Pos, "the declaration of %s fixes its value to %q; the use must fix the same value", u.Decl.Name, d.Lexical)
		}
	}
}

// bareNotation mówi, czy typ waliduje wartości samym NOTATION, bez wyliczenia (część 2, 3.3.19, enumeration
// facet value required for NOTATION). W XSD 1.1 dotyczy to też typu elementów listy i składowych unii
// (simple092, simple093); w 1.0 tylko typu atomowego.
func (l *loader) bareNotation(st *SimpleType) bool {
	if st == nil {
		return false
	}
	if st.DT.NeedsNotationEnumeration() {
		return true
	}
	if !l.cfg.XSD11 {
		return false
	}
	if st.Item != nil && st.Item.DT.NeedsNotationEnumeration() {
		return true
	}
	for _, m := range st.Members {
		if m.DT.NeedsNotationEnumeration() {
			return true
		}
	}
	return false
}

// checkElement sprawdza Element Declaration Properties Correct (3.3.6) i NOTATION.
func (l *loader) checkElement(n *node, e *ElementDecl) {
	if e.TypeTable != nil {
		l.checkTypeTable(e)
	}
	if st, ok := e.Type.(*SimpleType); ok && l.bareNotation(st) {
		l.errorf(datatypes.CodeNotationEnumeration, e.Pos, "an element cannot use NOTATION directly; derive a type with enumeration")
	}
	if e.Value != nil {
		switch t := e.Type.(type) {
		case *SimpleType:
			if err := valueOf(e.Value, t); err != nil {
				l.errorf(CodeElementProps+".2", e.Pos, "the %s value %q is not valid for the element type: %v", vcKind(e.Value), e.Value.Lexical, err)
			}
		case *ComplexType:
			switch t.Content {
			case ContentSimple:
				if err := valueOf(e.Value, t.SimpleContent); err != nil {
					l.errorf(CodeElementProps+".2", e.Pos, "the %s value %q is not valid for the element content: %v", vcKind(e.Value), e.Value.Lexical, err)
				}
			case ContentMixed:
				if !emptiable(t.Particle) {
					l.errorf(CodeValidDefault+".2.2.2", e.Pos, "a %s value needs mixed content with an emptiable particle", vcKind(e.Value))
				}
			default:
				l.errorf(CodeValidDefault+".2.1", e.Pos, "a %s value needs simple or mixed content", vcKind(e.Value))
			}
		}
		if isID(e.Type) && !l.cfg.XSD11 {
			l.errorf(CodeElementProps+".5", e.Pos, "an element of type ID cannot have a default or fixed value")
		}
	}
	for _, h := range e.SubstitutionGroups {
		if h.Type != nil && e.Type != nil && !derivedOK(e.Type, h.Type, h.SubstitutionExclusions) {
			l.errorf(CodeElementProps+".4", e.Pos, "the type of %s is not validly derived from the type of its substitution group head %s",
				e.Name, h.Name)
		}
	}
}

// checkAttributeGroup sprawdza Attribute Group Definition Properties Correct (3.6.6) i dla redefinicji bez
// odwołania do siebie punkt 7.2.2 z Redefinition Constraints and Semantics.
func (l *loader) checkAttributeGroup(df *def) {
	ag := df.comp.(*AttributeGroup)
	seen := map[QName]bool{}
	ids := 0
	for _, u := range ag.Uses {
		if seen[u.Decl.Name] {
			l.errorf(CodeAttributeGroupProps+".2", ag.Pos, "attribute %s is declared twice in attribute group %s", u.Decl.Name, ag.Name)
		}
		seen[u.Decl.Name] = true
		if isID(u.Decl.Type) {
			ids++
		}
	}
	if ids > 1 && !l.cfg.XSD11 { // XSD 1.1 (G.1.7): kilka atrybutów typu ID
		l.errorf(CodeAttributeGroupProps+".3", ag.Pos, "attribute group %s has more than one attribute of type ID", ag.Name)
	}
	if df.orig != nil && len(selfRefs(df.node, "attributeGroup", df.name, l)) == 0 {
		orig := df.comp.(*AttributeGroup)
		if o, ok := df.orig.comp.(*AttributeGroup); ok {
			orig = o
		}
		l.checkAttributeRestriction(ag.Uses, ag.Wildcard, orig.Uses, orig.Wildcard, false, df.node.pos(),
			redefineAttrCodes)
	}
}

// checkComplexType sprawdza Complex Type Definition Properties Correct, Derivation Valid (Extension) i Derivation
// Valid (Restriction, Complex) (3.4.6) poza częściami, które wymagają restrykcji cząstek (etap 4).
func (l *loader) checkComplexType(ct *ComplexType) {
	if ct == anyType {
		return
	}
	seen := map[QName]bool{}
	ids := 0
	for _, u := range ct.Attributes {
		if seen[u.Decl.Name] {
			l.errorf(CodeComplexTypeProps+".4", ct.Pos, "attribute %s is declared twice in %s", u.Decl.Name, typeLabel(ct))
		}
		seen[u.Decl.Name] = true
		if isID(u.Decl.Type) {
			ids++
		}
	}
	if ids > 1 && !l.cfg.XSD11 { // XSD 1.1 (G.1.7): kilka atrybutów typu ID
		l.errorf(CodeComplexTypeProps+".5", ct.Pos, "%s has more than one attribute of type ID", typeLabel(ct))
	}
	switch base := ct.Base.(type) {
	case *SimpleType:
		if ct.Derivation != DerivationExtension {
			l.errorf(CodeComplexTypeProps+".2", ct.Pos, "a complex type with a simple base must be an extension")
		}
		if base.Final.Has(DerivationExtension) {
			l.errorf(CodeExtends+".2.2", ct.Pos, "the base type %s has extension in its final", typeLabel(base))
		}
	case *ComplexType:
		if ct.Derivation == DerivationExtension {
			l.checkExtension(ct, base)
		} else {
			l.checkRestriction(ct, base)
		}
	}
}

func (l *loader) checkExtension(ct, base *ComplexType) {
	if base.Final.Has(DerivationExtension) {
		l.errorf(CodeExtends+".1.1", ct.Pos, "the base type %s has extension in its final", typeLabel(base))
	}
	if bw := base.AttributeWildcard; bw != nil {
		if ct.AttributeWildcard == nil || !wildcardSubset(bw.Namespaces, ct.AttributeWildcard.Namespaces) {
			l.errorf(CodeExtends+".1.3", ct.Pos, "the attribute wildcard of %s must include that of its base", typeLabel(ct))
		}
	}
	if base.Content == ContentSimple && ct.Content == ContentSimple && base.SimpleContent != ct.SimpleContent {
		l.errorf(CodeExtends+".1.4.1", ct.Pos, "an extension must keep the simple content type of its base")
	}
	// XSD 1.1, punkty 1.4.3.2.2.3 i 1.4.3.2.2.4: otwarta treść bazy w rozszerzeniu.
	if bo, eo := base.OpenContent, ct.OpenContent; l.cfg.XSD11 && bo != nil && eo != nil {
		if eo.Suffix && !bo.Suffix {
			l.errorf(CodeExtends+".1.4.3.2.2.3", ct.Pos, "open content in suffix mode cannot extend the interleave open content of %s", typeLabel(base))
		}
		if !wildcardSubset(bo.Wildcard.Namespaces, eo.Wildcard.Namespaces) {
			l.errorf(CodeExtends+".1.4.3.2.2.4", ct.Pos, "the open content wildcard of %s must include that of its base", typeLabel(ct))
		}
	}
	// Punkt 1.5 (wyprowadzenie w dwóch krokach) i pełna kontrola cząstek: etap 4.
}

func (l *loader) checkRestriction(ct, base *ComplexType) {
	if base.Final.Has(DerivationRestriction) {
		l.errorf(CodeRestriction+".1", ct.Pos, "the base type %s has restriction in its final", typeLabel(base))
	}
	l.checkAttributeRestriction(ct.Attributes, ct.AttributeWildcard, base.Attributes, base.AttributeWildcard,
		base == anyType, ct.Pos, restrictionAttrCodes)
	if base == anyType {
		return // 5.1
	}
	switch ct.Content {
	case ContentSimple:
		switch {
		case base.Content == ContentSimple:
			if !derivedOK(ct.SimpleContent, base.SimpleContent, 0) {
				l.errorf(CodeRestriction+".5.2.2.1", ct.Pos, "the simple content of %s is not derived from that of its base", typeLabel(ct))
			}
		case base.Content == ContentMixed && emptiable(base.Particle):
		default:
			l.errorf(CodeRestriction+".5.2", ct.Pos, "simple content cannot restrict the content of %s", typeLabel(base))
		}
	case ContentEmpty:
		if base.Content != ContentEmpty && !((base.Content == ContentElementOnly || base.Content == ContentMixed) && emptiable(base.Particle)) {
			l.errorf(CodeRestriction+".5.3", ct.Pos, "empty content cannot restrict the content of %s", typeLabel(base))
		}
	case ContentElementOnly, ContentMixed:
		if base.Content == ContentEmpty || base.Content == ContentSimple {
			l.errorf(CodeRestriction+".5.4", ct.Pos, "element content cannot restrict the %s content of %s", contentName(base.Content), typeLabel(base))
		} else if ct.Content == ContentMixed && base.Content != ContentMixed {
			l.errorf(CodeRestriction+".5.4.1.2", ct.Pos, "mixed content cannot restrict element-only content")
		}
		if base.Content == ContentEmpty || base.Content == ContentSimple {
			return
		}
		if l.cfg.XSD11 {
			// XSD 1.1 (Content type restricts, 3.4.6.4): relacja na językach, sprawdzana po skompilowaniu modeli
			// wszystkich typów (checkSemanticRestrictions).
			l.semantic = append(l.semantic, [2]*ComplexType{ct, base})
			return
		}
		l.checkParticleRestriction(ct, base)
	}
}

// checkParticleRestriction sprawdza 5.4.2 regułami cząstek z XSD 1.0 (Particle Valid (Restriction)); w trybie 1.1
// tylko wtedy, gdy przeszukiwanie według znaczenia przekroczy limit stanów, razem z przybliżonymi regułami dla
// otwartej treści.
func (l *loader) checkParticleRestriction(ct, base *ComplexType) {
	// XSD 1.1 (Content type restricts, 3.4.6.4): otwarta treść nie może przyjąć więcej niż otwarta treść bazy.
	if ro, bo := ct.OpenContent, base.OpenContent; l.cfg.XSD11 && ro != nil {
		switch {
		case bo == nil:
			l.errorf(CodeRestriction+".5.4.2", ct.Pos, "the open content of %s is not allowed by %s, which has none", typeLabel(ct), typeLabel(base))
		case !ro.Suffix && bo.Suffix && !noElements(ct.Particle):
			// Bez elementów w modelu przeplot i przyrostek przyjmują to samo (open020, open021).
			l.errorf(CodeRestriction+".5.4.2", ct.Pos, "open content in interleave mode cannot restrict the suffix open content of %s", typeLabel(base))
		case !wildcardSubset(ro.Wildcard.Namespaces, bo.Wildcard.Namespaces):
			l.errorf(CodeRestriction+".5.4.2", ct.Pos, "the open content wildcard of %s is not a subset of that of %s", typeLabel(ct), typeLabel(base))
		case ro.Wildcard.Process > bo.Wildcard.Process:
			l.errorf(CodeRestriction+".5.4.2", ct.Pos, "the open content wildcard of %s must process contents at least as strictly as that of %s", typeLabel(ct), typeLabel(base))
		}
	}
	// 5.4.2: cząstka musi być poprawną restrykcją cząstki bazowej (cos-particle-restrict).
	if ct.Particle != nil && base.Particle != nil {
		l.rs.why = ""
		if !l.rs.validRestriction(ct.Particle, base.Particle) {
			l.errorf(CodeRestriction+".5.4.2", ct.Pos, "the content of %s is not a valid restriction of the content of %s: %s",
				typeLabel(ct), typeLabel(base), l.rs.why)
		}
	}
}

// checkSemanticRestrictions sprawdza odłożone restrykcje treści elementowej trybu 1.1 (3.4.6.4).
func (l *loader) checkSemanticRestrictions() {
	for _, p := range l.semantic {
		ct, base := p[0], p[1]
		if ct.Model == nil || base.Model == nil {
			continue
		}
		res := l.semanticRestricts(ct.Model, base.Model, true)
		switch {
		case res.undecided:
			l.checkParticleRestriction(ct, base)
		case !res.ok:
			l.errorf(CodeRestriction+".5.4.2", ct.Pos, "the content of %s is not a valid restriction of the content of %s: %s",
				typeLabel(ct), typeLabel(base), res.why)
		}
	}
}

// noElements mówi, czy cząstka nie przyjmuje żadnego elementu (grupy bez cząstek elementów i symboli).
func noElements(p *Particle) bool {
	if p == nil || p.MaxOccurs == 0 {
		return true
	}
	g, ok := p.Term.(*ModelGroup)
	if !ok {
		return false
	}
	for _, c := range g.Particles {
		if !noElements(c) {
			return false
		}
	}
	return true
}

func contentName(k ContentKind) string {
	return [...]string{"empty", "simple", "element-only", "mixed"}[k]
}

// attrRestrictionCodes to kody punktów 2–4 Derivation Valid (Restriction, Complex) (3.4.6) dla użyć atrybutów
// i symbolu wieloznacznego. Te same punkty sprawdza redefinicja grupy atrybutów (src-redefine.7.2.2); jej kody to
// src-redefine.7.2.2 z dopisanym punktem derivation-ok-restriction.
type attrRestrictionCodes struct {
	notAllowed, required, typeDerived, fixed, missing, wildNeeded, wildSubset, wildProcess string
}

var restrictionAttrCodes = attrRestrictionCodes{
	notAllowed:  CodeRestriction + ".2.2",
	required:    CodeRestriction + ".2.1.1",
	typeDerived: CodeRestriction + ".2.1.2",
	fixed:       CodeRestriction + ".2.1.3",
	missing:     CodeRestriction + ".3",
	wildNeeded:  CodeRestriction + ".4.1",
	wildSubset:  CodeRestriction + ".4.2",
	wildProcess: CodeRestriction + ".4.3",
}

var redefineAttrCodes = attrRestrictionCodes{
	notAllowed:  CodeRedefine + ".7.2.2.2.2",
	required:    CodeRedefine + ".7.2.2.2.1.1",
	typeDerived: CodeRedefine + ".7.2.2.2.1.2",
	fixed:       CodeRedefine + ".7.2.2.2.1.3",
	missing:     CodeRedefine + ".7.2.2.3",
	wildNeeded:  CodeRedefine + ".7.2.2.4.1",
	wildSubset:  CodeRedefine + ".7.2.2.4.2",
	wildProcess: CodeRedefine + ".7.2.2.4.3",
}

// checkAttributeRestriction sprawdza punkty 2, 3 i 4 z Derivation Valid (Restriction, Complex) dla użyć atrybutów
// i symbolu wieloznacznego (także dla redefinicji grupy atrybutów).
func (l *loader) checkAttributeRestriction(uses []*AttributeUse, wild *Wildcard, baseUses []*AttributeUse,
	baseWild *Wildcard, baseIsAnyType bool, pos Position, code attrRestrictionCodes) {
	byName := map[QName]*AttributeUse{}
	for _, b := range baseUses {
		byName[b.Decl.Name] = b
	}
	mine := map[QName]*AttributeUse{}
	for _, r := range uses {
		mine[r.Decl.Name] = r
		b := byName[r.Decl.Name]
		if b == nil {
			if baseWild == nil || !baseWild.Namespaces.AllowsName(r.Decl.Name) {
				l.errorf(code.notAllowed, r.Pos, "attribute %s is not allowed by the base type", r.Decl.Name)
			}
			continue
		}
		if b == r {
			continue
		}
		if b.Required && !r.Required {
			l.errorf(code.required, r.Pos, "attribute %s is required in the base and must stay required", r.Decl.Name)
		}
		if !derivedOK(r.Decl.Type, b.Decl.Type, 0) {
			l.errorf(code.typeDerived, r.Pos, "the type of attribute %s is not derived from its type in the base", r.Decl.Name)
		}
		if l.cfg.XSD11 && r.Inheritable != b.Inheritable {
			l.errorf(CodeInheritable, r.Pos, "attribute %s must keep inheritable=\"%t\" of the base", r.Decl.Name, b.Inheritable)
		}
		if bv := b.EffectiveValue(); bv != nil && bv.Fixed {
			rv := r.EffectiveValue()
			if rv == nil || !rv.Fixed || !sameValue(rv, bv, r.Decl.Type, b.Decl.Type) {
				l.errorf(code.fixed, r.Pos, "attribute %s is fixed to %q in the base and must keep that value", r.Decl.Name, bv.Lexical)
			}
		}
	}
	for _, b := range baseUses {
		if b.Required && (mine[b.Decl.Name] == nil || !mine[b.Decl.Name].Required) {
			l.errorf(code.missing, pos, "required attribute %s of the base is missing or optional", b.Decl.Name)
		}
	}
	if wild != nil {
		switch {
		case baseWild == nil:
			l.errorf(code.wildNeeded, wild.Pos, "an attribute wildcard needs one in the base")
		case !wildcardSubset(wild.Namespaces, baseWild.Namespaces):
			l.errorf(code.wildSubset, wild.Pos, "the attribute wildcard is not a subset of the base wildcard")
		case !baseIsAnyType && wild.Process < baseWild.Process:
			// ProcessStrict < ProcessLax < ProcessSkip: mniejsza wartość to silniejsza.
		case !baseIsAnyType && wild.Process > baseWild.Process:
			l.errorf(code.wildProcess, wild.Pos, "the attribute wildcard must process contents at least as strictly as the base")
		}
	}
}

func sameValue(a, b *ValueConstraint, at, bt *SimpleType) bool {
	if a.Value == nil {
		_ = valueOf(a, at)
	}
	if b.Value == nil {
		_ = valueOf(b, bt)
	}
	if a.Value != nil && b.Value != nil {
		return datatypes.Identical(a.Value, b.Value)
	}
	return strings.TrimSpace(a.Lexical) == strings.TrimSpace(b.Lexical)
}

// ---- Type Derivation OK (Simple) i (Complex), 3.14.6 i 3.4.6

func derivedOK(d, b Type, subset DerivationSet) bool {
	switch d := d.(type) {
	case *SimpleType:
		return derivedOKSimple(d, b, subset)
	case *ComplexType:
		return derivedOKComplex(d, b, subset)
	}
	return false
}

func derivedOKSimple(d *SimpleType, b Type, subset DerivationSet) bool {
	initBuiltins()
	if Type(d) == b {
		return true
	}
	if d == anySimple {
		return b == Type(anyType)
	}
	if subset.Has(DerivationRestriction) {
		return false
	}
	if bs, ok := d.Base.(*SimpleType); ok && bs.Final.Has(DerivationRestriction) {
		return false
	}
	if d.Base == b {
		return true
	}
	if b == Type(anyAtomic) && d.DT.Variety() == datatypes.Atomic && d != anyAtomic {
		// XSD 1.1: typy pierwotne mają bazę anyAtomicType (część 2, 3.2.2); u nas wspólne z 1.0 komponenty
		// wskazują anySimpleType, więc każdy typ atomowy jest z niego wyprowadzony.
		return true
	}
	if bs, ok := d.Base.(*SimpleType); ok && d.Base != Type(anyType) && derivedOKSimple(bs, b, subset) {
		return true
	}
	if v := d.DT.Variety(); (v == datatypes.List || v == datatypes.Union) && b == Type(anySimple) {
		return true
	}
	if bs, ok := b.(*SimpleType); ok && bs.DT.Variety() == datatypes.Union && bs.members11 != nil {
		// XSD 1.1 (część 1, 3.16.6.3, 2.2.4): składowa przechodniego członkostwa, a {facets} unii B i unii
		// pośrednich są puste. Unię pośrednią z fasetami odrzuca rekurencja przez ten sam warunek.
		if bs.unionFacets {
			return false
		}
		for _, m := range bs.members11 {
			if derivedOKSimple(d, m, subset) {
				return true
			}
		}
		return false
	}
	if bs, ok := b.(*SimpleType); ok && bs.DT.Variety() == datatypes.Union {
		for _, m := range bs.Members {
			if derivedOKSimple(d, m, subset) {
				return true
			}
		}
	}
	return false
}

func derivedOKComplex(d *ComplexType, b Type, subset DerivationSet) bool {
	initBuiltins()
	if Type(d) == b {
		return true
	}
	if subset&d.Derivation != 0 {
		return false
	}
	if d.Base == b {
		return true
	}
	if d.Base == Type(anyType) {
		return false
	}
	return derivedOK(d.Base, b, subset)
}
