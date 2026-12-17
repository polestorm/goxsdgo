package schema

import (
	"sort"
	"strings"

	"github.com/polestorm/goxmlgo/xmlreader"
)

// xs:override (XSD 1.1, część 1, 4.2.5 i dodatek F.2). Dokument Dnew z elementem override O wskazującym Dold
// zawiera komponenty dokumentu Dold′ = override(O, Dold): kopii Dold, w której dzieci schema i redefine
// o tym samym rodzaju elementu i nazwie co dziecko O są zastąpione kopiami dzieci O, każde include staje się
// override z dziećmi O, a każde override dostaje dzieci scalone z dziećmi O (pierwszeństwo ma O). Przekształcenie
// robimy na drzewie: Dold′ to świeżo wczytany Dold z podmienionymi węzłami. Kopie pamiętają węzeł źródłowy (src),
// więc błędy wskazują miejsce w Dnew, a niezmienione komponenty Dold i Dold′ mają to samo źródło i nie są
// zgłaszane jako duplikaty (put).

// overrideSet to dzieci jednego elementu override (bez annotation) i ich podpis: równoważne zestawy dają ten sam
// dokument Dold′, więc to samo nadpisanie z dwóch miejsc nie tworzy dwóch kompletów komponentów (4.2.5, uwaga
// o wielokrotnych równoważnych nadpisaniach).
type overrideSet struct {
	kids []*node
	sig  string
}

// overridable to rodzaje elementów, które override może zastąpić (F.2, punkt 1).
var overridable = map[string]bool{
	"simpleType": true, "complexType": true, "group": true, "attributeGroup": true, "element": true,
	"attribute": true, "notation": true,
}

func newOverrideSet(kids []*node) *overrideSet {
	o := &overrideSet{}
	var b strings.Builder
	for _, k := range kids {
		if k.space != NamespaceXSD || k.local == "annotation" {
			continue
		}
		o.kids = append(o.kids, k)
		signature(&b, k, true)
	}
	o.sig = b.String()
	return o
}

// signature zapisuje postać kanoniczną poddrzewa: nazwy, atrybuty, powiązania przestrzeni nazw w zasięgu (dla
// korzenia wszystkie, niżej własne) i dzieci; tekst pomijamy (w dokumencie schematu znaczy tylko w adnotacjach).
func signature(b *strings.Builder, n *node, top bool) {
	b.WriteString("<{" + n.space + "}" + n.local)
	attrs := append([]nodeAttr(nil), n.attrs...)
	sort.Slice(attrs, func(i, j int) bool {
		if attrs[i].space != attrs[j].space {
			return attrs[i].space < attrs[j].space
		}
		return attrs[i].local < attrs[j].local
	})
	for _, a := range attrs {
		b.WriteString(" {" + a.space + "}" + a.local + "=" + quoteSig(a.value))
	}
	bs := n.bindings
	if top {
		bs = inScope(n)
	}
	for _, x := range bs {
		b.WriteString(" xmlns:" + x.Prefix + "=" + quoteSig(x.URI))
	}
	b.WriteString(">")
	for _, k := range n.kids {
		signature(b, k, false)
	}
	b.WriteString("</>")
}

func quoteSig(s string) string { return "\"" + strings.ReplaceAll(s, "\"", "\\\"") + "\"" }

// inScope zwraca powiązania przestrzeni nazw w zasięgu elementu (najbliższe wygrywa), posortowane po prefiksie.
func inScope(n *node) []xmlreader.Binding {
	seen := map[string]bool{}
	var out []xmlreader.Binding
	for x := n; x != nil; x = x.parent {
		for i := len(x.bindings) - 1; i >= 0; i-- {
			if p := x.bindings[i].Prefix; !seen[p] {
				seen[p] = true
				out = append(out, x.bindings[i])
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Prefix < out[j].Prefix })
	return out
}

// copyNode kopiuje poddrzewo n pod rodzica parent. Kopia korzenia dostaje wszystkie powiązania przestrzeni nazw
// z zasięgu n (jak xsl:copy-of), więc nazwy QName w kopii znaczą to samo co w Dnew.
func copyNode(n, parent *node) *node {
	c := &node{space: n.space, local: n.local, attrs: n.attrs, parent: parent, bindings: n.bindings,
		text: n.text, textLine: n.textLine, textCol: n.textCol, line: n.line, col: n.col, src: n}
	if n.src != nil {
		c.src = n.src
	}
	if parent == nil || parent.src == nil {
		c.bindings = inScope(n)
	}
	c.kids = make([]*node, len(n.kids))
	for i, k := range n.kids {
		c.kids[i] = copyNode(k, c)
	}
	return c
}

// sameComponent mówi, czy dwa elementy dokumentu schematu deklarują ten sam rodzaj komponentu o tej samej nazwie
// (F.2, punkt 1).
func sameComponent(a, b *node) bool {
	if a.space != NamespaceXSD || b.space != NamespaceXSD || a.local != b.local || !overridable[a.local] {
		return false
	}
	na, oka := a.attr("name")
	nb, okb := b.attr("name")
	return oka && okb && collapse(na) == collapse(nb)
}

// applyOverride przekształca drzewo dokumentu Dold (root) według zestawu o (F.2).
func applyOverride(root *node, o *overrideSet) {
	var walk func(n *node)
	walk = func(n *node) {
		var kids []*node
		for _, e2 := range n.kids {
			switch {
			case overridable[e2.local] && e2.space == NamespaceXSD:
				matched := false
				for _, e1 := range o.kids {
					if sameComponent(e1, e2) {
						kids = append(kids, copyNode(e1, n))
						matched = true
					}
				}
				if !matched {
					kids = append(kids, e2)
				}
				continue
			case e2.is("redefine"):
				walk(e2)
			case e2.is("include"):
				// include staje się override z dziećmi O (punkt 3).
				e2.local = "override"
				e2.kids = nil
				for _, e1 := range o.kids {
					e2.kids = append(e2.kids, copyNode(e1, e2))
				}
			case e2.is("override"):
				// Dzieci E2 niezastąpione przez O, potem dzieci O (punkt 4). Dziecko identyczne z dzieckiem O
				// (ten sam podpis) też uznajemy za zastąpione: kopia nie zmienia zbioru komponentów, a dziecko
				// bez nazwy (schemat błędny) inaczej przybywałoby w każdym obiegu cyklu include–override
				// i zmieniało podpis, więc pamięć wczytanych dokumentów by go nie złapała (wzrost wykładniczy
				// do limitu głębokości; fuzzing FuzzCompileV11, FuzzValidateV11).
				osigs := make(map[string]bool, len(o.kids))
				for _, e1 := range o.kids {
					var b strings.Builder
					signature(&b, e1, true)
					osigs[b.String()] = true
				}
				var merged []*node
				for _, c := range e2.kids {
					if c.space == NamespaceXSD && c.local == "annotation" {
						merged = append(merged, c)
						continue
					}
					var b strings.Builder
					signature(&b, c, true)
					replaced := osigs[b.String()]
					for _, e1 := range o.kids {
						if sameComponent(e1, c) {
							replaced = true
							break
						}
					}
					if !replaced {
						merged = append(merged, c)
					}
				}
				for _, e1 := range o.kids {
					merged = append(merged, copyNode(e1, e2))
				}
				e2.kids = merged
			}
			kids = append(kids, e2)
		}
		n.kids = kids
	}
	walk(root)
}

// origin zwraca miejsce, z którego pochodzi element dokumentu schematu: dokument, wiersz i kolumnę pierwowzoru
// (przez kopie override aż do elementu wczytanego z pliku).
func origin(n *node) Position {
	for n.src != nil {
		n = n.src
	}
	return n.pos()
}
