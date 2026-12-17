package schema

// Grupy podstawienia (XSD 1.0 2e, część 1, 3.3.6: Substitution Group, Substitution Group OK (Transitive)).

// substitutionGroups liczy dla każdej globalnej deklaracji elementu jej ·substitution group·: zbiór deklaracji,
// które mogą stanąć w miejscu głowy. Kolejność jest powtarzalna: głowa (jeśli nie jest abstrakcyjna), potem
// członkowie w kolejności budowy deklaracji. W XSD 1.1 (3.3.6.2) grupa obejmuje też deklaracje abstrakcyjne:
// konkurują w UPA i EDC (sg-abstract-upa, sg-abstract-edc), a element z taką deklaracją odrzuca cvc-elt.2.
func substitutionGroups(decls []*ElementDecl, xsd11 bool) map[*ElementDecl][]*ElementDecl {
	// P (potential substitution group): domknięcie ze względu na {substitution group affiliation}.
	members := map[*ElementDecl][]*ElementDecl{}
	for _, e := range decls {
		if !e.Scope.Global {
			continue
		}
		// e należy do P każdej głowy osiągalnej przez przynależności (w 1.1 graf, w 1.0 łańcuch; cykle odrzuca
		// e-props-correct.6, seen chroni przed nimi i przed powtórzeniem głowy).
		for _, h := range affiliationClosure(e) {
			members[h] = append(members[h], e)
		}
	}
	out := map[*ElementDecl][]*ElementDecl{}
	for _, head := range decls {
		if !head.Scope.Global {
			continue
		}
		var group []*ElementDecl
		if !head.Abstract || xsd11 {
			group = append(group, head)
		}
		for _, m := range members[head] {
			if (!m.Abstract || xsd11) && substitutable(m, head, head.Block) {
				group = append(group, m)
			}
		}
		out[head] = group
	}
	return out
}

// affiliationClosure zwraca głowy osiągalne z e przez {substitution group affiliations} (bez e), w kolejności
// przeszukiwania w głąb; powtarzalna, bo listy przynależności mają kolejność z dokumentu.
func affiliationClosure(e *ElementDecl) []*ElementDecl {
	var out []*ElementDecl
	seen := map[*ElementDecl]bool{e: true}
	var walk func(x *ElementDecl)
	walk = func(x *ElementDecl) {
		for _, h := range x.SubstitutionGroups {
			if !seen[h] {
				seen[h] = true
				out = append(out, h)
				walk(h)
			}
		}
	}
	walk(e)
	return out
}

// substitutable sprawdza Substitution Group OK (Transitive): czy d może zastąpić c przy ograniczeniu blocking.
// Wywołujący gwarantuje punkt 2.2 (d == c albo c leży w domknięciu przynależności d, affiliationClosure), więc
// sprawdzamy tylko blokady i typy; liczenie domknięcia tutaj dałoby czas sześcienny dla długich łańcuchów.
func substitutable(d, c *ElementDecl, blocking DerivationSet) bool {
	if d == c {
		return true
	}
	if blocking.Has(DerivationSubstitution) {
		return false
	}
	if d.Type == nil || c.Type == nil {
		return true
	}
	block := blocking
	if ct, ok := c.Type.(*ComplexType); ok {
		block |= ct.Block
	}
	methods, ok := derivationMethods(d.Type, c.Type)
	if !ok {
		// Typ d nie leży na łańcuchu wyprowadzeń typu c (np. typ członkowski unii): decyduje Type Derivation OK.
		return derivedOK(d.Type, c.Type, block&(DerivationExtension|DerivationRestriction))
	}
	return methods&block == 0
}

// derivationMethods zbiera metody wyprowadzenia na łańcuchu {base type definition} od d do c, razem
// z {prohibited substitutions} typów pośrednich (punkt 2.3 Substitution Group OK (Transitive)). ok == false, gdy
// c nie leży na łańcuchu.
func derivationMethods(d, c Type) (DerivationSet, bool) {
	initBuiltins()
	var methods DerivationSet
	for t, n := d, 0; n < 1<<16; n++ {
		if t == c {
			return methods, true
		}
		switch x := t.(type) {
		case *ComplexType:
			if x == anyType {
				return 0, false
			}
			if t != d {
				methods |= x.Block
			}
			methods |= x.Derivation
			t = x.Base
		case *SimpleType:
			if x == anySimple || x.Base == nil {
				if c == Type(anyType) && x == anySimple {
					return methods | DerivationRestriction, true
				}
				return 0, false
			}
			methods |= DerivationRestriction
			t = x.Base
		default:
			return 0, false
		}
	}
	return 0, false
}
