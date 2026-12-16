package schema

// Symbole wieloznaczne XSD 1.1 (część 1, 3.10, ADR 0016, etap 11.3): {variety} not ze zbiorem przestrzeni
// (NamespaceExcept) i {disallowed names}. Operacje na ograniczeniach w kształcie 1.0 (bez NamespaceExcept i bez
// nazw wykluczonych) zostają w particles.go bez zmian; ograniczenie w kształcie 1.1 powstaje tylko w trybie 1.1.

// is11 mówi, czy ograniczenie ma kształt dostępny tylko w XSD 1.1.
func (c NamespaceConstraint) is11() bool {
	return c.Kind == NamespaceExcept || len(c.NotQNames) > 0 || c.NotDefined || c.NotSibling
}

// HasDisallowed mówi, czy ograniczenie ma {disallowed names}.
func (c NamespaceConstraint) HasDisallowed() bool {
	return len(c.NotQNames) > 0 || c.NotDefined || c.NotSibling
}

// AllowsName mówi, czy nazwa q jest ·valid· względem ograniczenia (Wildcard allows Expanded Name, 3.10.4.2):
// przestrzeń dozwolona i q spoza nazw z notQName. Słowa ##defined i ##definedSibling sprawdza wywołujący, bo
// zależą od schematu i modelu treści (Item Valid (Wildcard), 3.10.4.1).
func (c NamespaceConstraint) AllowsName(q QName) bool {
	return c.Allows(q.Space) && !c.disallowsQName(q)
}

func (c NamespaceConstraint) disallowsQName(q QName) bool {
	for _, d := range c.NotQNames {
		if d == q {
			return true
		}
	}
	return false
}

// nsSubset11 to część przestrzeni z Wildcard Subset (3.10.6.2, punkty 1–4).
func nsSubset11(sub, super NamespaceConstraint) bool {
	switch {
	case super.Kind == NamespaceAny:
		return true
	case sub.Kind == NamespaceSet && super.Kind == NamespaceSet:
		for _, s := range sub.Set {
			if !super.has(s) {
				return false
			}
		}
		return true
	case sub.Kind == NamespaceSet && super.Kind == NamespaceExcept:
		for _, s := range sub.Set {
			if super.has(s) {
				return false
			}
		}
		return true
	case sub.Kind == NamespaceExcept && super.Kind == NamespaceExcept:
		for _, s := range super.Set {
			if !sub.has(s) {
				return false
			}
		}
		return true
	}
	return false
}

// wildcardSubset11 to Wildcard Subset z XSD 1.1 (3.10.6.2) razem z {disallowed names}.
func wildcardSubset11(sub, super NamespaceConstraint) bool {
	if !nsSubset11(as11(sub), as11(super)) {
		return false
	}
	for _, q := range super.NotQNames {
		if sub.AllowsName(q) {
			return false
		}
	}
	return (!super.NotDefined || sub.NotDefined) && (!super.NotSibling || sub.NotSibling)
}

// as11 zamienia ograniczenie (not, x) z 1.0 na równoważne (not, {x, absent}); w trybie 1.1 nie powinno go być,
// ale typy wbudowane i operacje mieszane nie mogą wtedy dać złego wyniku.
func as11(c NamespaceConstraint) NamespaceConstraint {
	if c.Kind != NamespaceNot {
		return c
	}
	m := map[string]bool{"": true, c.Not: true}
	out := c
	out.Kind, out.Not, out.Set = NamespaceExcept, "", sortedSet(m)
	return out
}

func setOf(ss ...[]string) map[string]bool {
	m := map[string]bool{}
	for _, s := range ss {
		for _, x := range s {
			m[x] = true
		}
	}
	return m
}

// wildcardUnion11 to Attribute Wildcard Union z XSD 1.1 (3.10.6.3); w 1.1 suma zawsze daje się wyrazić.
func wildcardUnion11(a, b NamespaceConstraint) NamespaceConstraint {
	a, b = as11(a), as11(b)
	var o NamespaceConstraint
	switch {
	case a.Kind == NamespaceAny || b.Kind == NamespaceAny:
		o.Kind = NamespaceAny
	case a.Kind == NamespaceSet && b.Kind == NamespaceSet:
		o.Kind, o.Set = NamespaceSet, sortedSet(setOf(a.Set, b.Set))
	case a.Kind == NamespaceExcept && b.Kind == NamespaceExcept:
		m := map[string]bool{}
		for _, s := range a.Set {
			if b.has(s) {
				m[s] = true
			}
		}
		o = exceptOrAny(m)
	default:
		not, set := a, b
		if a.Kind == NamespaceSet {
			not, set = b, a
		}
		m := map[string]bool{}
		for _, s := range not.Set {
			if !set.has(s) {
				m[s] = true
			}
		}
		o = exceptOrAny(m)
	}
	names := map[QName]bool{}
	for _, q := range a.NotQNames {
		if !b.AllowsName(q) {
			names[q] = true
		}
	}
	for _, q := range b.NotQNames {
		if !a.AllowsName(q) {
			names[q] = true
		}
	}
	o.NotQNames = sortedQNames(names)
	o.NotDefined = a.NotDefined && b.NotDefined
	return o
}

func exceptOrAny(m map[string]bool) NamespaceConstraint {
	if len(m) == 0 {
		return NamespaceConstraint{Kind: NamespaceAny}
	}
	return NamespaceConstraint{Kind: NamespaceExcept, Set: sortedSet(m)}
}

// wildcardIntersect11 to Attribute Wildcard Intersection z XSD 1.1 (3.10.6.4); zawsze daje się wyrazić.
func wildcardIntersect11(a, b NamespaceConstraint) NamespaceConstraint {
	a, b = as11(a), as11(b)
	var o NamespaceConstraint
	switch {
	case a.Kind == NamespaceAny:
		o.Kind, o.Set = b.Kind, b.Set
	case b.Kind == NamespaceAny:
		o.Kind, o.Set = a.Kind, a.Set
	case a.Kind == NamespaceSet && b.Kind == NamespaceSet:
		m := map[string]bool{}
		for _, s := range a.Set {
			if b.has(s) {
				m[s] = true
			}
		}
		o.Kind, o.Set = NamespaceSet, sortedSet(m)
	case a.Kind == NamespaceExcept && b.Kind == NamespaceExcept:
		o.Kind, o.Set = NamespaceExcept, sortedSet(setOf(a.Set, b.Set))
	default:
		not, set := a, b
		if a.Kind == NamespaceSet {
			not, set = b, a
		}
		m := map[string]bool{}
		for _, s := range set.Set {
			if !not.has(s) {
				m[s] = true
			}
		}
		o.Kind, o.Set = NamespaceSet, sortedSet(m)
	}
	names := map[QName]bool{}
	for _, q := range a.NotQNames {
		if b.Allows(q.Space) {
			names[q] = true
		}
	}
	for _, q := range b.NotQNames {
		if a.Allows(q.Space) {
			names[q] = true
		}
	}
	o.NotQNames = sortedQNames(names)
	o.NotDefined = a.NotDefined || b.NotDefined
	o.NotSibling = a.NotSibling || b.NotSibling
	return o
}
