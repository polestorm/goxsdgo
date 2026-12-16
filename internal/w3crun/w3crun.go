// Package w3crun uruchamia zestaw testów W3C XML Schema dla dowolnego walidatora podanego funkcjami: testu
// rdzenia (xsd, TestW3CSuite i TestW3CSuite11) i testu modułu xsd11, który dodaje silnik XPath (ADR 0016, etap
// 11.4). Pakiet nie importuje xsd, więc test wewnętrzny pakietu xsd może go używać bez cyklu importów, a moduł
// xsd11 może go importować, bo leży pod ścieżką github.com/polestorm/goxsdgo.
package w3crun

import (
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/polestorm/goxsdgo/internal/testkit"
	"github.com/polestorm/goxsdgo/internal/w3c"
)

// Excluded to werdykt przypadku, którego ten przebieg nie rozstrzyga i nie liczy do zapadki: np. schemat z asercją
// w teście rdzenia bez silnika XPath. Przypadek z werdyktem "" (brak werdyktu) liczy się jako niezaliczony.
const Excluded w3c.Validity = "excluded"

// Schema to skompilowany schemat w rozumieniu przebiegu: Validate zwraca werdykt dokumentu albo "" (brak werdyktu)
// i Excluded.
type Schema interface {
	Validate(fsys fs.FS, instance string) w3c.Validity
}

// Options opisują przebieg.
type Options struct {
	// Root to katalog zestawu (z suite.xml), Schemas to katalog schematów xml.xsd i xlink.xsd z manifestu, Repo to
	// katalog główny repozytorium (testdata/sources.json).
	Root, Schemas, Repo string
	// Tokens to żetony wersji (w3c.Tokens1_0 albo w3c.Tokens1_1).
	Tokens []string
	// Compile kompiluje schematy przypadków.
	Compile CompileFunc
	// Ratchet to plik zapadki, Header jego nagłówek; Update zapisuje plik od nowa. Przebieg z przypadkami Excluded
	// nie zapisuje zapadki (zapisuje ją przebieg, który rozstrzyga wszystko), tylko ją sprawdza.
	Ratchet, Header string
	Update          bool
	// Title zastępuje nagłówek raportu ("W3C XSD 1.0 2e").
	Title string
}

// Suite to wczytany zestaw: przypadki i system plików z dołączonymi schematami xml.xsd i xlink.xsd.
type Suite struct {
	Cases     []*w3c.Case
	fsys      fs.FS
	locations map[string]string
	// schemaExpected: oczekiwany werdykt testu schematu każdej grupy. Dokument grupy z odrzuconym schematem
	// zaliczamy jako „błędny” tylko wtedy, gdy zestaw też uważa schemat za błędny.
	schemaExpected map[string]w3c.Validity
}

// Load wczytuje zestaw z katalogu root dla żetonów tokens; schemas i repo jak w Options. Bez pobranych danych
// test jest pomijany.
func Load(t testing.TB, root, schemas, repo string, tokens []string) *Suite {
	t.Helper()
	if _, err := os.Stat(root + "/suite.xml"); err != nil {
		t.Skip(testkit.FetchHint)
	}
	cases, err := w3c.Load(testkit.CaseSensitive(os.DirFS(root)), tokens)
	if err != nil {
		t.Fatal(err)
	}
	// Schematy xml.xsd i xlink.xsd, które przypadki importują spod adresów w3.org, są w osobnym zestawie
	// manifestu; podłączamy je pod prefiksem i przypisujemy im adresy, bo biblioteka nie sięga do sieci.
	src, err := testkit.LoadSources(repo)
	if err != nil {
		t.Fatal(err)
	}
	const extra = "_w3c-schemas"
	s := &Suite{
		Cases: cases,
		// Nazwy plików rozróżniają wielkość liter na każdym systemie, żeby wynik był ten sam na macOS i w CI na
		// Linuksie.
		fsys:           testkit.Overlay(testkit.CaseSensitive(os.DirFS(root)), extra, testkit.CaseSensitive(os.DirFS(schemas))),
		locations:      testkit.PrefixLocations(src.Locations("w3c-schemas"), extra),
		schemaExpected: map[string]w3c.Validity{},
	}
	for _, c := range cases {
		if c.Kind == w3c.SchemaTest {
			s.schemaExpected[c.Set+"/"+c.Group] = c.Expected
		}
	}
	return s
}

// Passed rozstrzyga przypadki objęte zakresem funkcją compile. Zwraca zaliczone, rozstrzygnięte (objęte zakresem
// bez Excluded) i liczbę przypadków Excluded. Z failures loguje każdy niezaliczony przypadek.
func (s *Suite) Passed(t testing.TB, compile CompileFunc, failures bool) (passed, decided map[string]bool, excluded int) {
	type compiled struct {
		s Schema
		v w3c.Validity
	}
	schemas := map[string]compiled{}
	verdict := func(c *w3c.Case) w3c.Validity {
		key := strings.Join(c.SchemaDocs, "\x00")
		x, ok := schemas[key]
		if !ok {
			x.s, x.v = compile(s.fsys, s.locations, c.SchemaDocs)
			schemas[key] = x
		}
		switch {
		case x.v == Excluded:
			return Excluded
		case c.Kind == w3c.SchemaTest && x.s != nil:
			return w3c.Valid
		case c.Kind == w3c.SchemaTest:
			return x.v
		case x.s == nil && x.v == w3c.Invalid:
			// Schemat odrzucony: dokument nie może być poprawny, ale jako werdykt liczy się to tylko wtedy, gdy
			// schemat rzeczywiście jest błędny. Inaczej odrzucenie poprawnego schematu dawałoby fałszywe zaliczenia.
			if s.schemaExpected[c.Set+"/"+c.Group] == w3c.Invalid {
				return w3c.Invalid
			}
			return ""
		case x.s == nil:
			return ""
		}
		return x.s.Validate(s.fsys, c.Instance)
	}
	passed, decided = map[string]bool{}, map[string]bool{}
	for _, c := range s.Cases {
		if !c.InScope() {
			continue
		}
		got := verdict(c)
		switch {
		case got == Excluded:
			excluded++
			continue
		case got != "" && c.Matches(got):
			passed[c.ID] = true
		case failures && c.Kind == w3c.InstanceTest:
			t.Logf("fail %s: got %q, want %s (%s)", c.ID, got, c.Expected, c.Instance)
		case failures:
			t.Logf("fail %s: got %q, want %s (%s)", c.ID, got, c.Expected, strings.Join(c.SchemaDocs, " "))
		}
		decided[c.ID] = true
	}
	return passed, decided, excluded
}

// CompileFunc kompiluje schemat z dokumentów docs. locations przypisuje adresy w3.org dokumentom schematów
// z katalogu Options.Schemas (dla Config.Locations). Zwraca schemat albo werdykt dla błędu: w3c.Invalid (schemat
// odrzucony), "" (brak werdyktu, np. errors.ErrUnsupported) albo Excluded.
type CompileFunc func(fsys fs.FS, locations map[string]string, docs []string) (Schema, w3c.Validity)

// Run uruchamia zestaw, loguje raport (z GOXSDGO_W3C_FAILURES także każdy niezaliczony przypadek) i sprawdza
// zapadkę. Zwraca przypadki i zaliczenia.
func Run(t *testing.T, o Options) ([]*w3c.Case, map[string]bool) {
	t.Helper()
	s := Load(t, o.Root, o.Schemas, o.Repo, o.Tokens)
	passed, decided, excluded := s.Passed(t, o.Compile, os.Getenv("GOXSDGO_W3C_FAILURES") != "")
	report := Report(s.Cases, passed)
	if o.Title != "" {
		report = strings.Replace(report, "W3C XSD 1.0 2e:", o.Title+":", 1)
	}
	if excluded > 0 {
		report += fmt.Sprintf("not decided by this run %5d (left to a run that decides them; the ratchet is only checked)\n", excluded)
	}
	t.Log("\n" + report)
	testkit.Ratchet(t, o.Ratchet, o.Header, decided, passed, o.Update && excluded == 0)
	if o.Update && excluded > 0 {
		t.Logf("%s not rewritten: %d case(s) were not decided by this run", o.Ratchet, excluded)
	}
	return s.Cases, passed
}

// Report składa tabelę zaliczeń według dostawców i rodzaju testu oraz liczby wyłączeń według powodów.
func Report(cases []*w3c.Case, passed map[string]bool) string {
	type row struct{ schemaIn, schemaOK, instIn, instOK int }
	rows := map[string]*row{}
	excluded := map[string]int{}
	total := row{}
	for _, c := range cases {
		if !c.InScope() {
			excluded[c.Excluded]++
			continue
		}
		r := rows[c.Contributor]
		if r == nil {
			r = &row{}
			rows[c.Contributor] = r
		}
		ok := 0
		if passed[c.ID] {
			ok = 1
		}
		if c.Kind == w3c.SchemaTest {
			r.schemaIn, r.schemaOK = r.schemaIn+1, r.schemaOK+ok
			total.schemaIn, total.schemaOK = total.schemaIn+1, total.schemaOK+ok
		} else {
			r.instIn, r.instOK = r.instIn+1, r.instOK+ok
			total.instIn, total.instOK = total.instIn+1, total.instOK+ok
		}
	}
	names := make([]string, 0, len(rows))
	for n := range rows {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	line := func(name string, r row) {
		fmt.Fprintf(&b, "%-10s schema %5d/%-5d  instance %5d/%-5d  total %5d/%-5d\n", name,
			r.schemaOK, r.schemaIn, r.instOK, r.instIn, r.schemaOK+r.instOK, r.schemaIn+r.instIn)
	}
	b.WriteString("W3C XSD 1.0 2e: passed/in scope\n")
	for _, n := range names {
		line(n, *rows[n])
	}
	line("all", total)
	byExp := map[string][2]int{}
	for _, c := range cases {
		if !c.InScope() {
			continue
		}
		k := string(c.Kind) + " expected " + string(c.Expected)
		x := byExp[k]
		x[1]++
		if passed[c.ID] {
			x[0]++
		}
		byExp[k] = x
	}
	keys := make([]string, 0, len(byExp))
	for k := range byExp {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "%-28s %5d/%-5d\n", k, byExp[k][0], byExp[k][1])
	}
	reasons := make([]string, 0, len(excluded))
	for r := range excluded {
		reasons = append(reasons, r)
	}
	sort.Strings(reasons)
	for _, r := range reasons {
		fmt.Fprintf(&b, "excluded %5d: %s\n", excluded[r], r)
	}
	return b.String()
}
