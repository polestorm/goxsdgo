package regex

import (
	"errors"
	"html"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/goxsdgo/internal/testkit"
)

type matchCase struct {
	pattern string
	match   []string
	noMatch []string
}

func runMatch(t *testing.T, cases []matchCase) {
	t.Helper()
	for _, c := range cases {
		re, err := Compile(c.pattern)
		if err != nil {
			t.Errorf("%q: %v", c.pattern, err)
			continue
		}
		for _, s := range c.match {
			if !re.MatchString(s) {
				t.Errorf("%q should match %q", c.pattern, s)
			}
		}
		for _, s := range c.noMatch {
			if re.MatchString(s) {
				t.Errorf("%q should not match %q", c.pattern, s)
			}
		}
	}
}

// REQ: RE-001
func TestAnchored(t *testing.T) {
	runMatch(t, []matchCase{
		{"A.*Z", []string{"AZ", "AbcZ"}, []string{"xAZ", "AZx", "A\nZ"}},
		{".*AAA.*", []string{"AAA", "xAAAy"}, []string{"AA"}},
		{"", []string{""}, []string{"a"}},
		{"a|", []string{"a", ""}, []string{"b"}},
	})
}

// REQ: RE-002
func TestQuantifiers(t *testing.T) {
	runMatch(t, []matchCase{
		{"a?", []string{"", "a"}, []string{"aa"}},
		{"a*", []string{"", "aaaa"}, []string{"b"}},
		{"a+", []string{"a", "aa"}, []string{""}},
		{"a{3}", []string{"aaa"}, []string{"aa", "aaaa"}},
		{"a{2,}", []string{"aa", "aaaaa"}, []string{"a"}},
		{"a{1,2}", []string{"a", "aa"}, []string{"", "aaa"}},
		{"a{0,0}", []string{""}, []string{"a"}},
		{"(ab){2}c", []string{"ababc"}, []string{"abc"}},
	})
	for _, bad := range []string{"a{2,1}", "a{", "a{x}", "a{1", "a{,2}", "a**", "*a", "+", "a{1}{2}"} {
		if _, err := Compile(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// REQ: RE-002
// TestQuantifierEquivalents: {0,}, {1,} i {0,1} to inne zapisy *, + i ?, także dla atomu z licznikiem w środku.
// Do v0.7.0 X{0,} dopasowywało tylko pusty napis (KI-17); zestaw W3C tego nie wykrywa.
func TestQuantifierEquivalents(t *testing.T) {
	inputs := []string{"", "a", "b", "aa", "ab", "ba", "aab", "aaaa", "x", "xa", "xaa", "1", "12", "a1",
		strings.Repeat("a", 600), strings.Repeat("a", 1200), strings.Repeat("a", 1201)}
	for _, atom := range []string{"a", "[0-9]", `\w`, "(a+|b)", "(ab)", "(a{2})", "(a{600})", "(a{0,})", "(a|)"} {
		for _, q := range [][2]string{{"{0,}", "*"}, {"{00,}", "*"}, {"{1,}", "+"}, {"{0,1}", "?"}} {
			for _, wrap := range [][2]string{{"", ""}, {"x", ""}, {"(", "){2}"}, {"(", "b?){0,3}"}} {
				p1, p2 := wrap[0]+atom+q[0]+wrap[1], wrap[0]+atom+q[1]+wrap[1]
				r1, err1 := Compile(p1)
				r2, err2 := Compile(p2)
				if err1 != nil || err2 != nil {
					t.Errorf("%s: %v; %s: %v", p1, err1, p2, err2)
					continue
				}
				for _, s := range inputs {
					if g, w := r1.MatchString(s), r2.MatchString(s); g != w {
						t.Errorf("%s on %.20q (%d bytes): %v, but %s: %v", p1, s, len(s), g, p2, w)
					}
				}
			}
		}
	}
	runMatch(t, []matchCase{
		{"a{0,}", []string{"", "a", "aaa"}, []string{"b", "ab"}},
		{"(a+|b){0,}", []string{"", "a", "bb", "aab"}, []string{"c"}},
		{"x[0-9]{0,}", []string{"x", "x1", "x123"}, []string{"", "1", "xa"}},
		{"(a{2}){0,}", []string{"", "aa", "aaaa"}, []string{"a", "aaa"}},
		{"a{0}b", []string{"b"}, []string{"ab"}},
		{"a{0,0}b", []string{"b"}, []string{"ab"}},
	})
}

// REQ: RE-003
func TestNormalCharacters(t *testing.T) {
	runMatch(t, []matchCase{
		{"^a$", []string{"^a$"}, []string{"a"}},
		{`\.\?\*\+\(\)\{\}\[\]\|\\\-\^`, []string{`.?*+(){}[]|\-^`}, nil},
		{"zażółć", []string{"zażółć"}, []string{"zazolc"}},
		{"#$%&'", []string{"#$%&'"}, nil},
	})
	for _, bad := range []string{"a)", "(a", "a]", "{", "}", "a\\"} {
		if _, err := Compile(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// REQ: RE-004
func TestSingleCharEscapes(t *testing.T) {
	runMatch(t, []matchCase{
		{`\n\r\t`, []string{"\n\r\t"}, []string{"nrt"}},
		{`[\n\t]`, []string{"\n", "\t"}, []string{"n"}},
	})
	for _, bad := range []string{`\a`, `\x41`, `\0`, `\b`} {
		if _, err := Compile(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// REQ: RE-005
func TestMultiCharEscapes(t *testing.T) {
	runMatch(t, []matchCase{
		{".", []string{"a", "ż", "\t", "\U00010000"}, []string{"\n", "\r", ""}},
		{`\s+`, []string{" \t\n\r"}, []string{" ", " "}},
		{`\S`, []string{"a"}, []string{" "}},
		{`\d+`, []string{"0123", "٣", "३"}, []string{"a", "²"}},
		{`\D`, []string{"a"}, []string{"5"}},
		{`\w+`, []string{"abcŻ9", "̀"}, []string{"-", " ", ".", "\u00ad"}},
		{`\W`, []string{"!", " "}, []string{"a"}},
		// \i i \c według XML 1.0 2e: litery z dodatku B, '_' i ':'; cyfry tylko w \c.
		{`\i\c*`, []string{"a", "_x", ":x", "a-b.c", "ł1", "à"}, []string{"1a", "-a", ".a"}},
		{`\I`, []string{"1", "-"}, []string{"a", "_"}},
		{`\C`, []string{" ", "!"}, []string{"a", "1"}},
	})
	// Znaki dodane do Unicode po wersji 2.0 nie są literami w XML 1.0 2e (np. U+0221, U+04CF).
	re, _ := Compile(`\i`)
	for _, c := range []string{"ȡ", "ӏ", "€"} {
		if re.MatchString(c) {
			t.Errorf(`\i matches %U`, []rune(c)[0])
		}
	}
}

// REQ: RE-006
func TestCategoryEscapes(t *testing.T) {
	runMatch(t, []matchCase{
		{`\p{Lu}`, []string{"A", "Ż"}, []string{"a"}},
		{`\p{Ll}`, []string{"a", "ż"}, []string{"A"}},
		{`\p{L}+`, []string{"Abż"}, []string{"1"}},
		{`\P{L}`, []string{"1", " "}, []string{"a"}},
		{`\p{Nd}`, []string{"7"}, []string{"Ⅶ"}},
		{`\p{Nl}`, []string{"Ⅶ"}, nil},
		{`\p{N}`, []string{"7", "Ⅶ", "½"}, []string{"a"}},
		{`\p{P}`, []string{"!", "-", "«"}, []string{"a"}},
		{`\p{Pi}`, []string{"«"}, []string{"»"}},
		{`\p{Zs}`, []string{" ", " "}, []string{"\t"}},
		{`\p{Sc}`, []string{"$", "€"}, []string{"z"}},
		{`\p{Cc}`, []string{"\t", "\x7f"}, []string{"a"}},
		{`\p{Co}`, []string{"\ue000"}, []string{"a"}},
		// Cn: znaki nieprzypisane (U+0378 jest nieprzypisany w każdej wersji Unicode).
		{`\p{Cn}`, []string{"͸"}, []string{"a"}},
		{`\p{C}`, []string{"\t", "\ue000", "͸", "\u200b"}, []string{"a"}},
	})
	for _, bad := range []string{`\p{Cs}`, `\p{Lx}`, `\p{}`, `\p{L`, `\pL`, `\p{l}`} {
		if _, err := Compile(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// REQ: RE-007
func TestBlockEscapes(t *testing.T) {
	runMatch(t, []matchCase{
		{`\p{IsBasicLatin}+`, []string{"abc~\t"}, []string{"ą"}},
		{`\p{IsLatinExtended-A}`, []string{"ą", "ł"}, []string{"a"}},
		{`\p{IsLatin-1Supplement}`, []string{"é"}, []string{"ą"}},
		{`\P{IsBasicLatin}`, []string{"ą"}, []string{"a"}},
		{`\p{IsSpecials}`, []string{"\ufeff", "�"}, []string{"a"}},
		{`\p{IsPrivateUse}`, []string{"\ue000", "\uf8ff"}, []string{"a", "\U000F0000", "\U00100000"}},
		{`\p{IsOldItalic}`, []string{"\U00010300"}, []string{"a"}},
		{`\p{IsCJKUnifiedIdeographsExtensionB}`, []string{"\U00020000"}, nil},
	})
	if len(unicodeBlocks) != 93 {
		t.Errorf("%d Unicode 3.1 blocks, want 93 (96 minus 3 surrogate blocks)", len(unicodeBlocks))
	}
	// Bloki surogatów: nazwa przyjęta, zbiór pusty (ADR 0005; zestaw W3C, MS-Regex reN75).
	for _, p := range []string{`\p{IsHighSurrogates}`, `\p{IsLowSurrogates}`, `\p{IsHighPrivateUseSurrogates}`} {
		re, err := Compile(p)
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		if re.MatchString("a") || re.MatchString("\ufffd") {
			t.Errorf("%s matches a character", p)
		}
	}
	for _, bad := range []string{`\p{IsBasic Latin}`,
		`\p{IsLatinExtended-C}`, `\p{Isbasiclatin}`, `\p{IsaA0-a9}`} {
		if _, err := Compile(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// REQ: RE-008
func TestCharacterClassExpressions(t *testing.T) {
	runMatch(t, []matchCase{
		{"[abc]", []string{"a", "c"}, []string{"d", "ab"}},
		{"[a-z]", []string{"m"}, []string{"A"}},
		{"[^a-z]", []string{"A", "1", "\n"}, []string{"m"}},
		{"[-a]", []string{"-", "a"}, []string{"b"}},
		{"[a-]", []string{"-", "a"}, []string{"b"}},
		{"[^-a]", []string{"b"}, []string{"-", "a"}},
		{"[a-z-[aeiou]]", []string{"b", "z"}, []string{"a", "e"}},
		{"[a-z-[d-w-[m]]]", []string{"a", "m", "z"}, []string{"e"}},
		{"[a-z--[b-z]]", []string{"a", "-"}, []string{"b", "z"}},
		{"[^a-z-[xyz]]", []string{"1"}, []string{"a", "x"}},
		{`[\p{L}-[\p{Lu}]]`, []string{"a"}, []string{"A", "1"}},
		{`[\d\s]`, []string{"5", " "}, []string{"a"}},
		{`[\--/]`, []string{"-", ".", "/"}, []string{","}},
		{`[\^a]`, []string{"^", "a"}, []string{"b"}},
		{`[a^]`, []string{"^", "a"}, []string{"b"}},
		{`[.]`, []string{"."}, []string{"a"}},
		{`[*+?(){}|$]`, []string{"*", "+", "?", "(", ")", "{", "}", "|", "$"}, []string{"a"}},
	})
	for _, bad := range []string{"[]", "[^]", "[a-b-c]", "[z-a]", "[a", "[[a]]", "a[b-[c]", "[a-[b]c]", `[\w-z]`,
		"[a-[]", `[a-\d]`} {
		if _, err := Compile(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// REQ: RE-009
func TestSyntaxErrorCode(t *testing.T) {
	_, err := Compile("ab[c")
	var e *Error
	if !errors.As(err, &e) || e.Code != CodeSyntax || e.Pattern != "ab[c" {
		t.Fatalf("got %v", err)
	}
	if !strings.Contains(e.Error(), CodeSyntax) {
		t.Errorf("message %q", e.Error())
	}
}

// REQ: RE-011
func TestLargeQuantifiers(t *testing.T) {
	re, err := Compile("a{2500}")
	if err != nil {
		t.Fatal(err)
	}
	if !re.MatchString(strings.Repeat("a", 2500)) || re.MatchString(strings.Repeat("a", 2499)) ||
		re.MatchString(strings.Repeat("a", 2501)) {
		t.Error("a{2500}")
	}
	re, err = Compile("[0-9]{0,3000}x")
	if err != nil {
		t.Fatal(err)
	}
	if !re.MatchString(strings.Repeat("1", 3000)+"x") || !re.MatchString("x") || re.MatchString(strings.Repeat("1", 3001)+"x") {
		t.Error("[0-9]{0,3000}x")
	}
	re, err = Compile("b{1500,}")
	if err != nil {
		t.Fatal(err)
	}
	if !re.MatchString(strings.Repeat("b", 4000)) || re.MatchString(strings.Repeat("b", 1499)) {
		t.Error("b{1500,}")
	}
	// Licznik zagnieżdżony w liczniku: iloczyn 1200 > 1000, zewnętrzny licznik jest rozwijany.
	re, err = Compile(`(\d{3}){400}`)
	if err != nil {
		t.Fatal(err)
	}
	if !re.MatchString(strings.Repeat("123", 400)) || re.MatchString(strings.Repeat("123", 399)) {
		t.Error(`(\d{3}){400}`)
	}
	re, err = Compile(`(a{2}){0,600}`)
	if err != nil {
		t.Fatal(err)
	}
	if !re.MatchString(strings.Repeat("a", 1200)) || re.MatchString(strings.Repeat("a", 1201)) || !re.MatchString("") {
		t.Error(`(a{2}){0,600}`)
	}
	// Zbyt duże po rozwinięciu: jasny błąd, nie zawieszenie.
	_, err = Compile(`((a{1000}){1000}){1000}`)
	var e *Error
	if !errors.As(err, &e) || e.Code != CodeTooLarge {
		t.Errorf("huge nested quantifier: %v", err)
	}
	_, err = Compile("a{99999999999999999999}")
	if !errors.As(err, &e) || e.Code != CodeTooLarge {
		t.Errorf("overflowing quantifier: %v", err)
	}
	// Krótki tekst RE2, ogromny program: kopie zewnętrznego licznika z dużym licznikiem w środku (FuzzRegexTranslate
	// na M5 Pro, 2026-12-03, KI-15; wcześniej 10 GB pamięci i kilka sekund). Teraz szybki błąd i mało pamięci.
	for _, p := range []string{"((0|000|000|000{1111117}){73})", "(ab){0,999990}", "((a{1000}b){1000}){2}"} {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		_, err = Compile(p)
		runtime.ReadMemStats(&after)
		if !errors.As(err, &e) || e.Code != CodeTooLarge {
			t.Errorf("%s: %v, want regex-too-large", p, err)
		}
		if mb := (after.TotalAlloc - before.TotalAlloc) >> 20; mb > 256 {
			t.Errorf("%s: %d MB allocated", p, mb)
		}
	}
	// Największe przyjmowane: ok. 1 mln instrukcji programu RE2.
	if _, err := Compile("(ab){0,300000}"); err != nil {
		t.Errorf("(ab){0,300000}: %v", err)
	}
}

// REQ: RE-010
func TestPathologicalLinear(t *testing.T) {
	for _, c := range []struct{ pattern, input string }{
		{"(a*)*b", strings.Repeat("a", 1<<16)},
		{"(a|aa)*c", strings.Repeat("a", 1<<16)},
		{"(a+)+$", strings.Repeat("a", 1<<16) + "!"},
		{`(\w|\d)*X`, strings.Repeat("1", 1<<16)},
		{"(.*)*(.*)*y", strings.Repeat("x", 1<<15)},
	} {
		re, err := Compile(c.pattern)
		if err != nil {
			t.Fatal(err)
		}
		measure := func(s string) time.Duration {
			start := time.Now()
			re.MatchString(s)
			return time.Since(start)
		}
		small := measure(c.input[:len(c.input)/8])
		big := measure(c.input)
		// Czas liniowy: 8 razy dłuższe wejście nie może trwać kilkaset razy dłużej (zapas na szum).
		if big > 200*small+50*time.Millisecond {
			t.Errorf("%q: %v for n, %v for n/8: not linear", c.pattern, big, small)
		}
	}
}

func TestTranslateIsValidRE2(t *testing.T) {
	for _, p := range []string{`\i\c*`, `[\i-[:]][\c-[:]]*`, `\w+@\p{L}+`, `[^\p{IsBasicLatin}]`} {
		s, err := Translate(p)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := regexp.Compile(s); err != nil {
			t.Errorf("%q -> %q: %v", p, s, err)
		}
	}
}

func FuzzRegexTranslate(f *testing.F) {
	for _, s := range []string{"a*b", "[a-z-[aeiou]]", `\p{IsBasicLatin}{2,5}`, `(\d{3}){400}`, `[^\i]`, "a{1,3000}", "((a)|b)*"} {
		f.Add(s)
	}
	// Wzorce ze schematów MF i z próbki zestawu W3C (ADR 0011), z pobranych danych, bez commitowania.
	pat := regexp.MustCompile(`<(?:xs|xsd):pattern\s+value="([^"]*)"`)
	for _, dir := range []string{"../../testdata/schemas/mf", "../../testdata/w3c/xsdtests/msData/regex"} {
		seen := map[string]bool{}
		for _, b := range testkit.SampleFiles(dir, []string{".xsd"}, 400, 256<<10) {
			for _, m := range pat.FindAllSubmatch(b, -1) {
				s := html.UnescapeString(string(m[1]))
				if !seen[s] && len(s) <= 256 {
					seen[s] = true
					f.Add(s)
				}
			}
		}
	}
	f.Fuzz(func(t *testing.T, pattern string) {
		if len(pattern) > 256 {
			return
		}
		start := time.Now()
		s, err := Translate(pattern)
		if err != nil {
			return
		}
		// Kompilacja tylko przez Compile, które pilnuje rozmiaru programu RE2 (maxProgram): regexp.Compile wprost
		// na wyniku Translate zajmowało do 10 GB (KI-15). regex-too-large to poprawny wynik; inny błąd RE2 to błąd
		// tłumacza.
		if _, err := Compile(pattern); err != nil {
			var e *Error
			if !errors.As(err, &e) || e.Code != CodeTooLarge {
				t.Fatalf("%q -> %q: %v", pattern, s, err)
			}
			return
		}
		// Tłumaczenie i kompilacja RE2 są liniowe względem rozmiaru rozwinięcia (do maxExpansion); duży licznik,
		// np. (ab){0,999990} (do 2026-12-04 przyjmowane, ok. 2 mln instrukcji): 0,4 s na Apple M4, 2,2–8,4 s na Celeronie
		// J4125 z nice -n 19 obok innej kampanii (czas zegarowy). Próg 60 s łapie wzrost wykładniczy, a nie
		// wolny albo zajęty sprzęt.
		if d := time.Since(start); d > 60*time.Second {
			t.Fatalf("%q: translation took %v", pattern, d)
		}
	})
}

// TestCompile11 sprawdza składnię XSD 1.1 (część 2, G.4.2.3 i G.4.2.4): łącznik w grupie znaków i nieznane nazwy
// bloków. Compile (XSD 1.0) odrzuca te wyrażenia.
// REQ: VER-003
func TestCompile11(t *testing.T) {
	cases := []struct {
		pattern     string
		match, miss []string
		err11       bool
	}{
		{pattern: "[a-c-1-4x-z-7-9]+", match: []string{"a-3", "z8", "-"}, miss: []string{"5", "d"}},
		{pattern: "[^a-d-b-c]", match: []string{"e", "z"}, miss: []string{"a", "-", "c"}},
		{pattern: "[a-a-x-x]+", match: []string{"a-x"}, miss: []string{"b"}},
		{pattern: "[a-z-+]*", match: []string{"a+-"}, miss: []string{"A"}},
		{pattern: "[-a]", match: []string{"-", "a"}, miss: []string{"b"}},
		{pattern: `\p{IsaA0-a9}`, match: []string{"x", "ż"}},
		{pattern: `\P{IsNoSuchBlock}`, match: []string{"q"}},
		{pattern: "[a--]", err11: true},
		{pattern: "[--a]", err11: true},
		{pattern: `\p{Isa_b}`, err11: true},
		{pattern: `\p{Xx}`, err11: true},
	}
	for _, c := range cases {
		re, err := Compile11(c.pattern)
		if c.err11 {
			if err == nil {
				t.Errorf("Compile11(%q): want an error", c.pattern)
			}
			continue
		}
		if err != nil {
			t.Errorf("Compile11(%q): %v", c.pattern, err)
			continue
		}
		if _, err := Compile(c.pattern); err == nil && c.pattern != "[-a]" {
			t.Errorf("Compile(%q): XSD 1.0 should reject it", c.pattern)
		}
		for _, s := range c.match {
			if !re.MatchString(s) {
				t.Errorf("Compile11(%q) does not match %q", c.pattern, s)
			}
		}
		for _, s := range c.miss {
			if re.MatchString(s) {
				t.Errorf("Compile11(%q) matches %q", c.pattern, s)
			}
		}
	}
}
