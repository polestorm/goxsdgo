package schema

import (
	"reflect"
	"testing"
)

// TestWildcard11Operations sprawdza sumę, przecięcie i podzbiór ograniczeń przestrzeni nazw XSD 1.1
// (część 1, 3.10.6.2–3.10.6.4), także z nazwami wykluczonymi.
// REQ: VER-015
func TestWildcard11Operations(t *testing.T) {
	any := NamespaceConstraint{Kind: NamespaceAny}
	set := func(s ...string) NamespaceConstraint { return NamespaceConstraint{Kind: NamespaceSet, Set: s} }
	not := func(s ...string) NamespaceConstraint { return NamespaceConstraint{Kind: NamespaceExcept, Set: s} }
	qa, qb := QName{Space: "a", Local: "x"}, QName{Space: "b", Local: "y"}
	withNames := func(c NamespaceConstraint, defined bool, q ...QName) NamespaceConstraint {
		c.NotQNames, c.NotDefined = q, defined
		return c
	}
	unions := []struct{ a, b, want NamespaceConstraint }{
		{set("a"), set("b"), set("a", "b")},
		{not("a"), not("b"), any},
		{not("a", "b"), not("b", "c"), not("b")},
		{not("a", "b"), set("a"), not("b")},
		{not("a"), set("a", "c"), any},
		{set("a"), any, any},
		// QName wykluczona w jednym i niedozwolona w drugim zostaje; ##defined tylko gdy w obu.
		{withNames(not("c"), true, qa), withNames(set("b"), false), withNames(not("c"), false, qa)},
		{withNames(set("a"), true, qa), withNames(set("a", "b"), true, qa, qb), withNames(set("a", "b"), true, qa, qb)},
	}
	for _, c := range unions {
		if got := wildcardUnion11(c.a, c.b); !reflect.DeepEqual(got, c.want) {
			t.Errorf("union(%+v, %+v) = %+v, want %+v", c.a, c.b, got, c.want)
		}
	}
	inters := []struct{ a, b, want NamespaceConstraint }{
		{set("a", "b"), set("b", "c"), set("b")},
		{not("a"), not("b"), not("a", "b")},
		{not("a"), set("a", "b"), set("b")},
		{any, not("a"), not("a")},
		// QName przechodzi, gdy drugie ograniczenie dopuszcza jej przestrzeń; ##defined, gdy w którymkolwiek.
		{withNames(not("c"), false, qa, qb), withNames(set("a"), true), withNames(set("a"), true, qa)},
	}
	for _, c := range inters {
		if got := wildcardIntersect11(c.a, c.b); !reflect.DeepEqual(got, c.want) {
			t.Errorf("intersection(%+v, %+v) = %+v, want %+v", c.a, c.b, got, c.want)
		}
	}
	subsets := []struct {
		sub, super NamespaceConstraint
		want       bool
	}{
		{set("a"), set("a", "b"), true},
		{set("a"), not("b"), true},
		{set("a"), not("a"), false},
		{not("a", "b"), not("a"), true},
		{not("a"), not("a", "b"), false},
		{any, not("a"), false},
		{withNames(set("a"), false), withNames(set("a"), false, qa), false},
		{withNames(set("a"), false, qa), withNames(set("a"), false, qa), true},
		{set("b"), withNames(set("a", "b"), false, qa), true},
		{withNames(set("a"), false), withNames(any, true), false},
		{withNames(set("a"), true), withNames(any, true), true},
	}
	for _, c := range subsets {
		if got := wildcardSubset11(c.sub, c.super); got != c.want {
			t.Errorf("subset(%+v, %+v) = %v, want %v", c.sub, c.super, got, c.want)
		}
	}
}
