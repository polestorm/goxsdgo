package schema

import (
	"sort"
	"strconv"
	"strings"
)

// Restrykcja treści według znaczenia (XSD 1.1, część 1, 3.4.6.4 Content type restricts (Complex Content)):
// każdy ciąg dzieci poprawny względem modelu R jest poprawny względem modelu bazy B (punkt 1), a dla każdego
// dziecka takiego ciągu ·default binding· bazy ·subsumes· wiązanie restrykcji (punkt 2). XSD 1.0 opisywał to
// regułami odwzorowania cząstek (restrict.go); XSD 1.1 wymaga relacji na językach.
//
// Sprawdzamy ją przeszukiwaniem wszerz par stanów dopasowania (Matcher) R i B. Nazwy elementów dzielą się na
// skończenie wiele klas, w których oba modele zachowują się tak samo: nazwy z deklaracji obu modeli, nazwy
// z notQName, przy ##defined nazwy deklaracji globalnych, a poza nimi po jednej nazwie zastępczej na każdą
// przestrzeń nazw wymienioną w modelach i jedną na przestrzeń spoza nich. Para stanów, w której R przyjmuje ciąg,
// a B nie, albo krok, w którym wiązanie B nie obejmuje wiązania R, łamie restrykcję; ścieżka do niej to przykład
// do komunikatu. Liczniki z dużym maxOccurs mogą dać bardzo wiele stanów: po maxSemanticStates parach
// przeszukiwanie przerywamy i rozstrzygamy regułami cząstek z XSD 1.0 (ADR 0016).

// maxSemanticStates ogranicza liczbę par stanów przeszukiwanych dla jednej restrykcji.
const maxSemanticStates = 20000

// semResult to wynik sprawdzenia: ok, przykład naruszenia (why) albo przerwanie po limicie (undecided).
type semResult struct {
	ok, undecided bool
	why           string
}

// otherLocal to nazwa lokalna zastępcza: nie jest NCName, więc nie zderzy się z żadną deklaracją.
const otherLocal = "\x00other"

// otherSpace to przestrzeń nazw zastępcza spoza wszystkich wymienionych w modelach.
const otherSpace = "\x00other-namespace"

// semanticRestricts sprawdza, czy model r (typu restrykcji) ·restricts· model b (bazy). Przy bindings=false
// sprawdza tylko punkt 1 (podzbiór ciągów), jak src-redefine.6.2.2 w XSD 1.1.
func (l *loader) semanticRestricts(r, b *ContentModel, bindings bool) semResult {
	alpha := l.semanticAlphabet(r, b)
	type state struct {
		r, b   *Matcher
		parent int
		sym    int
	}
	states := []state{{r: r.NewMatcher(), b: b.NewMatcher(), parent: -1, sym: -1}}
	seen := map[string]bool{semKey(states[0].r, states[0].b): true}
	witness := func(i int, last QName) string {
		var names []string
		if last != (QName{}) {
			names = append(names, semName(last))
		}
		for ; i > 0; i = states[i].parent {
			names = append(names, semName(alpha[states[i].sym]))
		}
		for x, y := 0, len(names)-1; x < y; x, y = x+1, y-1 {
			names[x], names[y] = names[y], names[x]
		}
		if len(names) == 0 {
			return "()"
		}
		return "(" + strings.Join(names, ", ") + ")"
	}
	done := map[string]bool{}
	complete := func(mt *Matcher) bool {
		k := semKey(mt, nil)
		v, ok := done[k]
		if !ok {
			v = r.canComplete(mt, alpha)
			done[k] = v
		}
		return v
	}
	for i := 0; i < len(states); i++ {
		st := states[i]
		if st.r.Accepting() && !st.b.Accepting() {
			return semResult{why: "the sequence " + witness(i, QName{}) + " is valid for the restriction but not for the base"}
		}
		for si, name := range alpha {
			nr := st.r.clone()
			mr, ok := nr.Step(name)
			if nr.Overflow {
				return semResult{undecided: true}
			}
			if !ok {
				continue
			}
			nb := st.b.clone()
			mb, okb := nb.Step(name)
			if nb.Overflow {
				return semResult{undecided: true}
			}
			// Oba punkty dotyczą tylko ciągów poprawnych względem R: stan R, z którego nie da się dojść do
			// akceptacji (np. otwarta treść suffix przed wymaganymi elementami), niczego nie łamie.
			if !okb {
				if complete(nr) {
					return semResult{why: "the sequence " + witness(i, name) + "… is allowed by the restriction but not by the base"}
				}
				continue
			}
			if bindings {
				if why := l.subsumes(l.binding(mb, name), l.binding(mr, name)); why != "" && complete(nr) {
					return semResult{why: "in " + witness(i, name) + ", " + why}
				}
			}
			k := semKey(nr, nb)
			if seen[k] {
				continue
			}
			if len(states) >= maxSemanticStates {
				return semResult{undecided: true}
			}
			seen[k] = true
			states = append(states, state{r: nr, b: nb, parent: i, sym: si})
		}
	}
	return semResult{ok: true}
}

// canComplete mówi, czy z bieżącego stanu dopasowania model może jeszcze dojść do ciągu poprawnego.
func (m *ContentModel) canComplete(mt *Matcher, alpha []QName) bool {
	queue := []*Matcher{mt}
	seen := map[string]bool{semKey(mt, nil): true}
	for i := 0; i < len(queue) && i < maxSemanticStates; i++ {
		if queue[i].Accepting() {
			return true
		}
		for _, name := range alpha {
			n := queue[i].clone()
			if _, ok := n.Step(name); !ok {
				continue
			}
			if k := semKey(n, nil); !seen[k] {
				seen[k] = true
				queue = append(queue, n)
			}
		}
	}
	return len(queue) >= maxSemanticStates // bez rozstrzygnięcia przyjmujemy, że może
}

// semanticAlphabet zwraca nazwy reprezentujące wszystkie klasy nazw elementów rozróżniane przez modele r i b.
func (l *loader) semanticAlphabet(r, b *ContentModel) []QName {
	names := map[QName]bool{}
	spaces := map[string]bool{"": true, otherSpace: true}
	defined := false
	addWild := func(w *Wildcard) {
		c := &w.Namespaces
		spaces[c.Not] = true
		for _, s := range c.Set {
			spaces[s] = true
		}
		for _, q := range c.NotQNames {
			names[q] = true
		}
		defined = defined || c.NotDefined
	}
	for _, m := range []*ContentModel{r, b} {
		leaves := m.leaves
		if m.all != nil {
			leaves = m.all.leaves
		}
		for _, lf := range leaves {
			if lf.kind == cmWildcard {
				addWild(lf.wild)
				continue
			}
			for _, e := range lf.members {
				names[e.Name] = true
			}
		}
		if m.open != nil {
			addWild(m.open.Wildcard)
		}
	}
	if defined {
		for q := range l.sch.Elements {
			names[q] = true
		}
	}
	for q := range names {
		spaces[q.Space] = true
	}
	out := make([]QName, 0, len(names)+len(spaces))
	for q := range names {
		out = append(out, q)
	}
	for s := range spaces {
		out = append(out, QName{Space: s, Local: otherLocal})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Space != out[j].Space {
			return out[i].Space < out[j].Space
		}
		return out[i].Local < out[j].Local
	})
	return out
}

// semName opisuje nazwę z alfabetu w komunikacie.
func semName(q QName) string {
	if q.Local != otherLocal {
		return q.String()
	}
	switch q.Space {
	case "":
		return "an element in no namespace"
	case otherSpace:
		return "an element in another namespace"
	}
	return "an element in " + q.Space
}

// binding to ·default binding· dziecka: deklaracja elementu albo słowo procesu symbolu wieloznacznego.
type binding struct {
	decl    *ElementDecl
	process ProcessContents
}

func (l *loader) binding(m Match, name QName) binding {
	if m.Element != nil {
		return binding{decl: m.Element}
	}
	if m.Wildcard.Process != ProcessSkip {
		if d := l.sch.Elements[name]; d != nil {
			return binding{decl: d} // ·governing element declaration· z deklaracji globalnej
		}
	}
	return binding{process: m.Wildcard.Process}
}

// subsumes sprawdza, czy wiązanie g (bazy) ·subsumes· wiązanie s (restrykcji); zwraca "" albo powód.
func (l *loader) subsumes(g, s binding) string {
	switch {
	case g.decl == nil && g.process == ProcessSkip:
		return ""
	case g.decl == nil && g.process == ProcessLax:
		if s.decl == nil && s.process == ProcessSkip {
			return "the base validates laxly what the restriction skips"
		}
		return ""
	case g.decl == nil:
		// Punkt 3 mówi tylko „oba strict”, ale deklaracja elementu w restrykcji jest co najmniej tak ścisła jak
		// strict w bazie (XSD 1.0, NSCompat, dopuszczał element w miejscu symbolu); tak oczekuje zestaw W3C
		// (ctG001, particlesHa020 i inne).
		if s.decl != nil || s.process == ProcessStrict {
			return ""
		}
		return "the base validates strictly what the restriction validates laxly or skips"
	case s.decl == nil:
		return "the base declares element " + g.decl.Name.String() + ", the restriction only has a wildcard"
	}
	gd, sd := g.decl, s.decl
	if gd == sd {
		return ""
	}
	name := sd.Name.String()
	if sd.Nillable && !gd.Nillable {
		return "element " + name + " is nillable, but not in the base"
	}
	if gv := gd.Value; gv != nil && gv.Fixed {
		sv := sd.Value
		if sv == nil || !sv.Fixed || !sameElementValue(sv, gv, sd.Type, gd.Type) {
			return "element " + name + " must keep the fixed value of the base"
		}
	}
	for _, ic := range gd.IdentityConstraints {
		found := false
		for _, sic := range sd.IdentityConstraints {
			if sic == ic || sic.Name == ic.Name {
				found = true
			}
		}
		if !found {
			return "element " + name + " must keep the identity constraints of the base"
		}
	}
	if sd.Block&gd.Block != gd.Block {
		return "element " + name + " must block at least the substitutions blocked in the base"
	}
	if sd.Type != nil && gd.Type != nil && !derivedOK(sd.Type, gd.Type, DerivationExtension|DerivationList|DerivationUnion) {
		return "the type of element " + name + " is not a restriction of its type in the base"
	}
	if !equivalentTables(sd.TypeTable, gd.TypeTable) {
		return "element " + name + " must have a type table equivalent to the one in the base"
	}
	return ""
}

// semKey to klucz stanu dopasowania dwóch modeli (b może być nil).
func semKey(r, b *Matcher) string {
	var sb strings.Builder
	r.writeKey(&sb)
	if b != nil {
		sb.WriteByte('|')
		b.writeKey(&sb)
	}
	return sb.String()
}

// writeKey zapisuje stan dopasowania: konfiguracje (pozycja i liczniki, posortowane) albo liczniki grupy all.
func (mt *Matcher) writeKey(sb *strings.Builder) {
	if mt.started {
		sb.WriteByte('s')
	}
	if mt.inSuffix {
		sb.WriteByte('x')
	}
	if mt.any {
		sb.WriteByte('a')
	}
	for i, c := range mt.counts {
		// Przy maxOccurs="unbounded" liczy się tylko, czy osiągnięto minOccurs: dalsze wartości to ten sam stan.
		if lf := mt.m.all.leaves[i]; lf.max == Unbounded && c > lf.min {
			c = lf.min
		}
		sb.WriteString(strconv.FormatInt(c, 10))
		sb.WriteByte(',')
	}
	keys := make([]string, len(mt.configs))
	for i, c := range mt.configs {
		var k strings.Builder
		k.WriteString(strconv.Itoa(c.pos))
		for _, v := range c.vals {
			k.WriteByte(':')
			k.WriteString(strconv.FormatInt(v, 10))
		}
		keys[i] = k.String()
	}
	sort.Strings(keys)
	sb.WriteByte('[')
	sb.WriteString(strings.Join(keys, ";"))
	sb.WriteByte(']')
}

// clone kopiuje stan dopasowania.
func (mt *Matcher) clone() *Matcher {
	c := &Matcher{m: mt.m, started: mt.started, inSuffix: mt.inSuffix, any: mt.any, Overflow: mt.Overflow}
	c.configs = make([]config, len(mt.configs))
	for i, x := range mt.configs {
		c.configs[i] = config{pos: x.pos, vals: append([]int64(nil), x.vals...)}
	}
	if mt.counts != nil {
		c.counts = append([]int64(nil), mt.counts...)
	}
	return c
}
