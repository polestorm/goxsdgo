package xsd11_test

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goxsdgo/xsd"
	"github.com/polestorm/goxsdgo/xsd11"
)

func compile(t *testing.T, schema string) *xsd.Set {
	t.Helper()
	cfg := xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath()}
	set, err := cfg.Compile(fstest.MapFS{"s.xsd": {Data: []byte(schema)}}, "s.xsd")
	if err != nil {
		t.Fatal(err)
	}
	return set
}

func codes(t *testing.T, set *xsd.Set, doc string) string {
	t.Helper()
	errs, err := set.Validate(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("%s: %v", doc, err)
	}
	var out []string
	for _, e := range errs {
		out = append(out, e.Code)
	}
	return strings.Join(out, " ")
}

// REQ: VER-023
func TestAssert(t *testing.T) {
	set := compile(t, `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:element name="r"><xs:complexType><xs:sequence><xs:element name="a" type="xs:integer" maxOccurs="unbounded"/></xs:sequence>
	<xs:attribute name="min" type="xs:integer"/>
	<xs:assert test="every $a in a satisfies $a ge @min"/>
	<xs:assert test="count(a) le 3"/></xs:complexType></xs:element>
	<xs:element name="p"><xs:complexType><xs:simpleContent><xs:extension base="xs:decimal">
	<xs:assert test="$value gt 1.5"/></xs:extension></xs:simpleContent></xs:complexType></xs:element>
	<xs:element name="w"><xs:complexType><xs:simpleContent><xs:extension base="xs:dateTime">
	<xs:attribute name="t" type="xs:time"/>
	<xs:assert test="timezone-from-dateTime($value) eq xs:dayTimeDuration('PT2H') and timezone-from-time(@t) eq xs:dayTimeDuration('-PT5H')"/>
	</xs:extension></xs:simpleContent></xs:complexType></xs:element>
	</xs:schema>`)
	for _, c := range []struct{ doc, want string }{
		{`<r min="2"><a>2</a><a>10</a></r>`, ""},
		{`<r min="2"><a>1</a></r>`, "cvc-assertion"},
		{`<r min="0"><a>1</a><a>1</a><a>1</a><a>1</a></r>`, "cvc-assertion"},
		{`<r min="5"><a>1</a><a>1</a><a>1</a><a>1</a></r>`, "cvc-assertion cvc-assertion"},
		{`<p>2</p>`, ""},
		{`<p>1.5</p>`, "cvc-assertion"},
		{`<w t="10:00:00-05:00">2020-01-01T10:00:00+02:00</w>`, ""}, // strefa z dokumentu, nie UTC
		{`<w t="10:00:00-05:00">2020-01-01T08:00:00Z</w>`, "cvc-assertion"},
	} {
		if got := codes(t, set, c.doc); got != c.want {
			t.Errorf("%s: %q, want %q", c.doc, got, c.want)
		}
	}
}

// TestAssertTree: drzewo asercji ma typy potomków i atrybutów (porównanie liczbowe, nie napisów), atrybuty
// z wartości domyślnej, nazwy z xpathDefaultNamespace; asercje bazy przechodzą na typ pochodny; element
// zagnieżdżony z własną asercją ma własne drzewo; $value listy to ciąg wartości.
// REQ: VER-023
func TestAssertTree(t *testing.T) {
	set := compile(t, `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns="urn:t" targetNamespace="urn:t"
		elementFormDefault="qualified" xpathDefaultNamespace="##targetNamespace">
	<xs:complexType name="base"><xs:sequence><xs:element name="n" type="xs:integer" maxOccurs="unbounded"/></xs:sequence>
		<xs:attribute name="d" type="xs:integer" default="7"/>
		<xs:assert test="every $n in n satisfies $n lt 100"/></xs:complexType>
	<xs:complexType name="derived"><xs:complexContent><xs:extension base="base"><xs:sequence><xs:element name="in" type="inner" minOccurs="0"/></xs:sequence>
		<xs:assert test="sum(n) gt @d"/></xs:extension></xs:complexContent></xs:complexType>
	<xs:complexType name="inner"><xs:simpleContent><xs:extension base="ints"><xs:assert test="count($value) eq 3"/></xs:extension></xs:simpleContent></xs:complexType>
	<xs:simpleType name="ints"><xs:list itemType="xs:int"/></xs:simpleType>
	<xs:element name="r" type="derived"/>
	</xs:schema>`)
	for _, c := range []struct{ doc, want string }{
		{`<r xmlns="urn:t"><n>9</n><n>10</n></r>`, ""},                         // 9 < 100 liczbowo, suma 19 > 7
		{`<r xmlns="urn:t"><n>3</n></r>`, "cvc-assertion"},                     // suma 3 nie jest > domyślnego 7
		{`<r xmlns="urn:t" d="1"><n>300</n></r>`, "cvc-assertion"},             // asercja bazy
		{`<r xmlns="urn:t"><n>9</n><in>1 2 3</in></r>`, ""},                    // $value listy
		{`<r xmlns="urn:t"><n>9</n><in>1 2</in></r>`, "cvc-assertion"},         // asercja elementu zagnieżdżonego
		{`<r xmlns="urn:t"><n>x</n><n>20</n></r>`, "cvc-datatype-valid.1.2.1"}, // błędny potomek nie ma typu: fn:sum na untypedAtomic "x" to błąd dynamiczny
	} {
		got := codes(t, set, c.doc)
		if c.want == "cvc-datatype-valid.1.2.1" {
			if !strings.HasPrefix(got, c.want) {
				t.Errorf("%s: %q, want %s first", c.doc, got, c.want)
			}
			continue
		}
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.doc, got, c.want)
		}
	}
}

// TestAssertLimits: kopie poddrzew dla asercji i ewaluacja mają limity; przekroczenie to ErrLimit, nie werdykt.
// REQ: VER-023
func TestAssertLimits(t *testing.T) {
	schema := `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:element name="r"><xs:complexType><xs:sequence><xs:element ref="r" minOccurs="0" maxOccurs="unbounded"/></xs:sequence>
	<xs:assert test="count(.//r) ge 0"/></xs:complexType></xs:element></xs:schema>`
	doc := strings.Repeat("<r>", 100) + strings.Repeat("</r>", 100)
	for _, c := range []struct {
		limits  xsd.DocumentLimits
		limited bool
	}{
		{xsd.DocumentLimits{}, false},
		{xsd.DocumentLimits{MaxAssertionNodes: 1000}, true}, // 100 zagnieżdżonych drzew: 5050 kopii węzłów
		{xsd.DocumentLimits{MaxAssertionNodes: -1, MaxXPathSteps: 10}, true},
	} {
		cfg := xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath(), Document: c.limits}
		set, err := cfg.Compile(fstest.MapFS{"s.xsd": {Data: []byte(schema)}}, "s.xsd")
		if err != nil {
			t.Fatal(err)
		}
		errs, err := set.Validate(strings.NewReader(doc))
		if got := errors.Is(err, xsd.ErrLimit); got != c.limited {
			t.Errorf("%+v: ErrLimit = %v (%v, %v), want %v", c.limits, got, err, errs, c.limited)
		}
	}
}

// TestXPathDocumentLimits: one evaluation is limited by the memory of its values, and every evaluation of a
// document (assertions, assertion facets, type alternatives) draws on one budget of steps, renewed for each
// document (ADR 0017); exceeding either is ErrLimit, not a verdict.
// REQ: VER-041
func TestXPathDocumentLimits(t *testing.T) {
	const many = `every $i in 1 to 1000 satisfies $i gt 0`
	schema := `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:simpleType name="n"><xs:restriction base="xs:integer"><xs:assertion test="` + many + `"/></xs:restriction></xs:simpleType>
	<xs:complexType name="plain"/>
	<xs:element name="r"><xs:complexType><xs:choice maxOccurs="unbounded">
		<xs:element name="a"><xs:complexType><xs:assert test="` + many + `"/></xs:complexType></xs:element>
		<xs:element name="n" type="n"/>
		<xs:element name="t"><xs:alternative test="not(` + many + `)" type="xs:string"/><xs:alternative type="plain"/></xs:element>
		<xs:element name="m"><xs:complexType>
			<xs:assert test="string-length(string-join(for $i in 1 to 200000 return string($i), ',')) gt 0"/>
		</xs:complexType></xs:element>
	</xs:choice></xs:complexType></xs:element></xs:schema>`
	docs := map[string]string{
		"assert":      "<r>" + strings.Repeat("<a/>", 50) + "</r>",
		"facet":       "<r>" + strings.Repeat("<n>1</n>", 50) + "</r>",
		"alternative": "<r>" + strings.Repeat("<t/>", 50) + "</r>",
		"memory":      "<r><m/></r>",
	}
	for _, c := range []struct {
		doc     string
		limits  xsd.DocumentLimits
		limited bool
	}{
		{"assert", xsd.DocumentLimits{}, false},
		{"assert", xsd.DocumentLimits{MaxXPathDocumentSteps: 20_000}, true},
		{"assert", xsd.DocumentLimits{MaxXPathDocumentSteps: -1, MaxXPathSteps: 100_000}, false},
		{"facet", xsd.DocumentLimits{MaxXPathDocumentSteps: 20_000}, true},
		{"alternative", xsd.DocumentLimits{MaxXPathDocumentSteps: 20_000}, true},
		{"memory", xsd.DocumentLimits{}, false},
		{"memory", xsd.DocumentLimits{MaxXPathMemory: 1 << 20}, true},
		{"memory", xsd.DocumentLimits{MaxXPathMemory: -1}, false},
	} {
		cfg := xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath(), Document: c.limits}
		set, err := cfg.Compile(fstest.MapFS{"s.xsd": {Data: []byte(schema)}}, "s.xsd")
		if err != nil {
			t.Fatal(err)
		}
		// Twice: the budget of steps belongs to one document, so the second document starts with a full one.
		for range 2 {
			errs, err := set.Validate(strings.NewReader(docs[c.doc]))
			if got := errors.Is(err, xsd.ErrLimit); got != c.limited || !c.limited && len(errs) != 0 {
				t.Errorf("%s %+v: ErrLimit = %v (%v, %v), want %v", c.doc, c.limits, got, err, errs, c.limited)
			}
		}
	}
}

// TestAssertionFacet: faseta xs:assertion typu prostego (część 2, 4.3.13): $value to wartość typowana bez
// elementu kontekstu; asercje przechodzą na typ pochodny; działa dla elementów list, w wyborze członka unii, dla
// atrybutów i w restrykcji treści prostej; '.' to błąd dynamiczny, więc asercja jest fałszywa.
// REQ: VER-025
func TestAssertionFacet(t *testing.T) {
	set := compile(t, `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:simpleType name="even"><xs:restriction base="xs:integer"><xs:assertion test="$value mod 2 eq 0"/></xs:restriction></xs:simpleType>
	<xs:simpleType name="small-even"><xs:restriction base="even"><xs:assertion test="$value lt 10"/></xs:restriction></xs:simpleType>
	<xs:simpleType name="evens"><xs:list itemType="even"/></xs:simpleType>
	<xs:simpleType name="pair"><xs:restriction base="evens"><xs:assertion test="count($value) eq 2"/></xs:restriction></xs:simpleType>
	<xs:simpleType name="u"><xs:union memberTypes="even xs:string"/></xs:simpleType>
	<xs:simpleType name="dot"><xs:restriction base="xs:string"><xs:assertion test=". eq 'a'"/></xs:restriction></xs:simpleType>
	<xs:element name="s" type="small-even"/>
	<xs:element name="p" type="pair"/>
	<xs:element name="d" type="dot"/>
	<xs:element name="u"><xs:complexType><xs:simpleContent><xs:extension base="u">
		<xs:attribute name="a" type="even"/><xs:assert test="if (@a) then $value instance of xs:integer else true()"/>
	</xs:extension></xs:simpleContent></xs:complexType></xs:element>
	<xs:complexType name="money"><xs:simpleContent><xs:extension base="xs:decimal"/></xs:simpleContent></xs:complexType>
	<xs:element name="m"><xs:complexType><xs:simpleContent><xs:restriction base="money">
		<xs:assertion test="$value ge 0"/></xs:restriction></xs:simpleContent></xs:complexType></xs:element>
	</xs:schema>`)
	for _, c := range []struct{ doc, want string }{
		{`<s>4</s>`, ""},
		{`<s>3</s>`, "cvc-assertions-valid"},
		{`<s>12</s>`, "cvc-assertions-valid"},
		{`<p>2 4</p>`, ""},
		{`<p>2 3</p>`, "cvc-assertions-valid"}, // element listy narusza asercję typu elementu (kod przyczyny)
		{`<p>2 4 6</p>`, "cvc-assertions-valid"},
		{`<d>a</d>`, "cvc-assertions-valid"},
		{`<u a="2">4</u>`, ""},
		{`<u a="2">3</u>`, "cvc-assertion"},                      // 3 nie jest parzyste: aktywnym członkiem unii jest xs:string
		{`<u a="3">x</u>`, "cvc-assertions-valid cvc-assertion"}, // element błędny: $value pusty (3.13.4.1, 2.3.2)
		{`<m>1.5</m>`, ""},
		{`<m>-1</m>`, "cvc-assertions-valid"},
	} {
		if got := codes(t, set, c.doc); got != c.want {
			t.Errorf("%s: %q, want %q", c.doc, got, c.want)
		}
	}
}

// TestDefaultCollection: domyślna kolekcja w asercji jest pusta (XSD 1.1, część 1, 3.13.4.1; cta0022), a
// fn:collection z adresem jest błędem dynamicznym, więc asercja jest fałszywa.
// REQ: VER-023
func TestDefaultCollection(t *testing.T) {
	set := compile(t, `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:element name="e"><xs:complexType><xs:assert test="empty(collection())"/></xs:complexType></xs:element>
	<xs:element name="f"><xs:complexType><xs:assert test="empty(collection('x'))"/></xs:complexType></xs:element>
	</xs:schema>`)
	for _, c := range []struct{ doc, want string }{
		{`<e/>`, ""},
		{`<f/>`, "cvc-assertion"},
	} {
		if got := codes(t, set, c.doc); got != c.want {
			t.Errorf("%s: %q, want %q", c.doc, got, c.want)
		}
	}
}
