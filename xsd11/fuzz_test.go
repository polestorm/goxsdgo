package xsd11_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/polestorm/goxsdgo/internal/w3c"
	"github.com/polestorm/goxsdgo/xsd"
	"github.com/polestorm/goxsdgo/xsd11"
)

// Fuzzing trybu XSD 1.1 z silnikiem XPath (ADR 0016, etap 11.4): te same niezmienniki co FuzzCompile
// i FuzzValidate rdzenia (brak paniki, powtarzalność, kod i pozycja w granicach dokumentu, ograniczony czas), ale
// z Config{Version: Version11, XPath: xsd11.XPath()} i ziarnami z asercjami, fasetą assertion, alternatywami
// i xs:error. Fuzzery rdzenia zostają bez silnika, bo rdzeń nie może importować tego modułu.

const w3cRoot = "../testdata/w3c/xsdtests"

func config() xsd.Config {
	c := xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath()}
	// Mniejsze limity niż domyślne, żeby jedno wejście mieściło się w czasie z niezmiennika.
	c.Document = xsd.DocumentLimits{MaxAssertionNodes: 10000, MaxAssertionText: 1 << 20, MaxXPathSteps: 200000}
	return c
}

var fuzzSchemas11 = []string{
	`<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:element name="r"><xs:complexType><xs:sequence><xs:element name="x" type="xs:int" maxOccurs="unbounded"/></xs:sequence>
		<xs:attribute name="min" type="xs:int"/><xs:assert test="every $x in x satisfies $x ge @min"/></xs:complexType></xs:element></xs:schema>`,
	`<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:simpleType name="even"><xs:restriction base="xs:integer"><xs:assertion test="$value mod 2 eq 0"/></xs:restriction></xs:simpleType>
	<xs:simpleType name="l"><xs:list itemType="even"/></xs:simpleType>
	<xs:element name="r"><xs:complexType><xs:simpleContent><xs:extension base="l"><xs:attribute name="u">
		<xs:simpleType><xs:union memberTypes="even xs:date"/></xs:simpleType></xs:attribute></xs:extension></xs:simpleContent></xs:complexType></xs:element></xs:schema>`,
	`<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:element name="r"><xs:complexType><xs:sequence><xs:element name="v" maxOccurs="unbounded" type="xs:decimal">
		<xs:alternative test="@kind = 'int'" type="xs:integer"/><xs:alternative test="@kind = 'no'" type="xs:error"/>
		<xs:alternative type="xs:decimal"/></xs:element></xs:sequence>
		<xs:attribute name="kind" type="xs:string" inheritable="true"/></xs:complexType></xs:element></xs:schema>`,
	`<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:p="urn:p" targetNamespace="urn:p" xpathDefaultNamespace="##targetNamespace">
	<xs:complexType name="t"><xs:sequence><xs:element name="a" form="qualified" type="xs:string" minOccurs="0"/></xs:sequence>
		<xs:assert test="not(a) or string-length(a) lt 5"/></xs:complexType>
	<xs:complexType name="u"><xs:complexContent><xs:extension base="p:t"><xs:assert test="count(*) le 1"/></xs:extension></xs:complexContent></xs:complexType>
	<xs:element name="r" type="p:t"><xs:alternative test="@x" type="p:u"/></xs:element></xs:schema>`,
}

var fuzzDocs11 = []string{
	`<r min="2"><x>2</x><x>3</x></r>`,
	`<r min="5"><x>2</x></r>`,
	`<r u="4">2 4 6</r>`,
	`<r u="2020-01-01">2 3</r>`,
	`<r kind="int"><v>1</v><v kind="x">1.5</v><v kind="no">1</v></r>`,
	`<p:r xmlns:p="urn:p" x="1"><p:a>abc</p:a></p:r>`,
}

// seedW3C11 dodaje schematy i pary (schemat, dokument) z przypadków W3C 1.1 z konstrukcjami XPath.
func seedW3C11(add func(s, d []byte)) {
	cases, err := w3c.Load(os.DirFS(w3cRoot), w3c.Tokens1_1)
	if err != nil {
		return
	}
	n := 0
	for _, c := range cases {
		if !c.InScope() || len(c.SchemaDocs) != 1 || n >= 300 {
			continue
		}
		s, err := os.ReadFile(w3cRoot + "/" + c.SchemaDocs[0])
		if err != nil || len(s) > 64<<10 || !bytes.Contains(s, []byte("assert")) && !bytes.Contains(s, []byte("alternative")) {
			continue
		}
		var d []byte
		if c.Kind == w3c.InstanceTest {
			if d, err = os.ReadFile(w3cRoot + "/" + c.Instance); err != nil || len(d) > 64<<10 {
				continue
			}
		}
		add(s, d)
		n++
	}
}

// REQ: VER-023, VER-025, VER-026
func FuzzCompile11(f *testing.F) {
	for _, s := range fuzzSchemas11 {
		f.Add([]byte(s))
	}
	seedW3C11(func(s, _ []byte) { f.Add(s) })
	cfg := config()
	f.Fuzz(func(t *testing.T, schema []byte) {
		fsys := fstest.MapFS{"s.xsd": {Data: schema}}
		start := time.Now()
		_, err1 := cfg.Compile(fsys, "s.xsd")
		if d := time.Since(start); d > 2*time.Second {
			t.Fatalf("Compile took %v for %d bytes", d, len(schema))
		}
		_, err2 := cfg.Compile(fsys, "s.xsd")
		if fmt.Sprint(err1) != fmt.Sprint(err2) {
			t.Fatalf("Compile is not deterministic:\n%v\n%v", err1, err2)
		}
		var se *xsd.SchemaError
		if errors.As(err1, &se) {
			lines := countLines(schema)
			for _, e := range se.Errors {
				if e.Code == "" {
					t.Fatalf("schema error without a code: %v", e)
				}
				if e.Document == "s.xsd" && (e.Line < 0 || e.Line > lines || e.Column < 0) {
					t.Fatalf("schema error outside the document (%d lines): %v", lines, e)
				}
			}
		}
	})
}

// REQ: VER-023, VER-024, VER-025, VER-026
func FuzzValidate11(f *testing.F) {
	for _, s := range fuzzSchemas11 {
		for _, d := range fuzzDocs11 {
			f.Add([]byte(s), []byte(d))
		}
	}
	seedW3C11(func(s, d []byte) {
		if d != nil {
			f.Add(s, d)
		}
	})
	cfg := config()
	f.Fuzz(func(t *testing.T, schema, doc []byte) {
		set, err := cfg.Compile(fstest.MapFS{"s.xsd": {Data: schema}}, "s.xsd")
		if err != nil {
			return
		}
		start := time.Now()
		errs1, err1 := set.Validate(bytes.NewReader(doc))
		if d := time.Since(start); d > 2*time.Second {
			t.Fatalf("Validate took %v for %d bytes", d, len(doc))
		}
		errs2, err2 := set.Validate(bytes.NewReader(doc))
		if fmt.Sprint(errs1, err1) != fmt.Sprint(errs2, err2) {
			t.Fatalf("Validate is not deterministic:\n%v %v\n%v %v", errs1, err1, errs2, err2)
		}
		lines := countLines(doc)
		for _, e := range errs1 {
			if e.Code == "" || e.Message == "" {
				t.Fatalf("error without a code or message: %+v", e)
			}
			if e.Line < 0 || e.Line > lines || e.Column < 0 {
				t.Fatalf("error outside the document (%d lines): %+v", lines, e)
			}
		}
	})
}

// countLines liczy wiersze po normalizacji końców wierszy (XML 1.0, 2.11).
func countLines(b []byte) int {
	s := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(string(b))
	return strings.Count(s, "\n") + 1
}
