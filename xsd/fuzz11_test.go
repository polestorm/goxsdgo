package xsd

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path"
	"testing"
	"testing/fstest"
	"time"

	"github.com/polestorm/goxsdgo/internal/w3c"
)

// Fuzzery trybu XSD 1.1 w rdzeniu, bez silnika XPath (ADR 0016, etap 11.6): konstrukcje 1.1 poza asercjami
// i alternatywami (vc:, xs:override, restrykcja według znaczenia, symbole wieloznaczne 1.1, otwarta treść, xs:all,
// defaultAttributes, nowe typy). Fuzzery z silnikiem XPath są w module xsd11 (FuzzCompile11, FuzzValidate11).
// Niezmienniki jak w FuzzCompile i FuzzValidate, a do tego: w trybie 1.1 żadna konstrukcja nie daje
// errors.ErrUnsupported (VER-002).

// markers11 to napisy, po których wybieramy ziarna z przypadków W3C 1.1.
var markers11 = [][]byte{[]byte("override"), []byte("XMLSchema-versioning"), []byte("openContent"),
	[]byte("notQName"), []byte("notNamespace"), []byte("defaultAttributes"), []byte("explicitTimezone"),
	[]byte("dateTimeStamp"), []byte("<xs:all"), []byte("restriction")}

func has11Marker(b []byte) bool {
	for _, m := range markers11 {
		if bytes.Contains(b, m) {
			return true
		}
	}
	return false
}

// seedW3C11Core dodaje ziarna z przypadków W3C 1.1 o jednym albo dwóch dokumentach schematu: drugi dokument
// trafia pod nazwę o.xsd, a odwołania do niego w pierwszym są przepisane.
func seedW3C11Core(limit int, add func(s, o, d []byte)) {
	cases, err := w3c.Load(os.DirFS(w3cRoot), w3c.Tokens1_1)
	if err != nil {
		return
	}
	n := 0
	for _, c := range cases {
		if !c.InScope() || len(c.SchemaDocs) == 0 || len(c.SchemaDocs) > 2 || n >= limit {
			continue
		}
		s, err := os.ReadFile(w3cRoot + "/" + c.SchemaDocs[0])
		if err != nil || len(s) > 64<<10 || !has11Marker(s) || bytes.Contains(s, []byte("assert")) || bytes.Contains(s, []byte("alternative")) {
			continue
		}
		var o, d []byte
		if len(c.SchemaDocs) == 2 {
			if o, err = os.ReadFile(w3cRoot + "/" + c.SchemaDocs[1]); err != nil || len(o) > 64<<10 {
				continue
			}
			s = bytes.ReplaceAll(s, []byte(path.Base(c.SchemaDocs[1])), []byte("o.xsd"))
		}
		if c.Kind == w3c.InstanceTest {
			if d, err = os.ReadFile(w3cRoot + "/" + c.Instance); err != nil || len(d) > 64<<10 {
				continue
			}
		}
		add(s, o, d)
		n++
	}
}

const fuzzOverride11 = `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:vc="http://www.w3.org/2007/XMLSchema-versioning">
  <xs:override schemaLocation="o.xsd"><xs:simpleType name="t"><xs:restriction base="xs:boolean"/></xs:simpleType></xs:override>
  <xs:element name="s" type="xs:int" vc:minVersion="1.1"/><xs:element name="s" type="xs:date" vc:minVersion="2"/>
  <xs:complexType name="r"><xs:complexContent><xs:restriction base="b"><xs:sequence><xs:element name="x" minOccurs="0"/></xs:sequence></xs:restriction></xs:complexContent></xs:complexType>
</xs:schema>`

const fuzzOverridden11 = `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
  <xs:include schemaLocation="s.xsd"/>
  <xs:simpleType name="t"><xs:restriction base="xs:int"/></xs:simpleType><xs:element name="e" type="t"/>
  <xs:complexType name="b"><xs:all minOccurs="0"><xs:element name="x"/><xs:any namespace="##other" maxOccurs="unbounded"/></xs:all></xs:complexType>
</xs:schema>`

// FuzzCompileV11 kompiluje w trybie 1.1 dwa dokumenty (s.xsd podany wprost i o.xsd, do którego s.xsd może się
// odwoływać przez include, import, redefine albo override).
// REQ: VER-002, VER-028, VER-029, VER-030
func FuzzCompileV11(f *testing.F) {
	f.Add([]byte(fuzzOverride11), []byte(fuzzOverridden11))
	seedW3C11Core(400, func(s, o, _ []byte) { f.Add(s, o) })
	cfg := Config{Version: Version11}
	f.Fuzz(func(t *testing.T, schema, other []byte) {
		fsys := fstest.MapFS{"s.xsd": {Data: schema}, "o.xsd": {Data: other}}
		start := time.Now()
		_, err1 := cfg.Compile(fsys, "s.xsd")
		if d := time.Since(start); d > 2*time.Second {
			t.Fatalf("Compile took %v for %d+%d bytes", d, len(schema), len(other))
		}
		if errors.Is(err1, errors.ErrUnsupported) {
			t.Fatalf("Version11 reports an unsupported construct: %v", err1)
		}
		_, err2 := cfg.Compile(fsys, "s.xsd")
		if fmt.Sprint(err1) != fmt.Sprint(err2) {
			t.Fatalf("Compile is not deterministic:\n%v\n%v", err1, err2)
		}
		var se *SchemaError
		if errors.As(err1, &se) {
			lines := map[string]int{"s.xsd": countLines(schema), "o.xsd": countLines(other)}
			for _, e := range se.Errors {
				if e.Code == "" {
					t.Fatalf("schema error without a code: %v", e)
				}
				if n, ok := lines[e.Document]; ok && (e.Line < 0 || e.Line > n || e.Column < 0) {
					t.Fatalf("schema error outside the document (%d lines): %v", n, e)
				}
			}
		}
	})
}

// FuzzValidateV11 waliduje dokument według schematu z dwóch dokumentów w trybie 1.1.
// REQ: VER-002, VER-028, VER-029, VER-030
func FuzzValidateV11(f *testing.F) {
	f.Add([]byte(fuzzOverride11), []byte(fuzzOverridden11), []byte(`<e>true</e>`))
	f.Add([]byte(fuzzOverride11), []byte(fuzzOverridden11), []byte(`<s>2026-12-17</s>`))
	seedW3C11Core(400, func(s, o, d []byte) {
		if d != nil {
			f.Add(s, o, d)
		}
	})
	cfg := Config{Version: Version11}
	f.Fuzz(func(t *testing.T, schema, other, doc []byte) {
		set, err := cfg.Compile(fstest.MapFS{"s.xsd": {Data: schema}, "o.xsd": {Data: other}}, "s.xsd")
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
	norm := bytes.ReplaceAll(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")), []byte("\r"), []byte("\n"))
	return bytes.Count(norm, []byte("\n")) + 1
}
