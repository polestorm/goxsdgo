package xsd

import (
	"errors"
	"github.com/polestorm/goxsdgo/xsd/xpath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// versionOutcome kompiluje schemat w danej wersji i, gdy się skompiluje, waliduje doc. Zwraca "ok", kod
// pierwszego błędu albo "unsupported:<kod>" dla errors.ErrUnsupported.
func versionOutcome(t *testing.T, v Version, schema, doc string) string {
	t.Helper()
	set, err := Config{Version: v}.Compile(fstest.MapFS{"s.xsd": {Data: []byte(schema)}}, "s.xsd")
	if err != nil {
		var se *SchemaError
		switch {
		case errors.As(err, &se) && len(se.Errors) > 0:
			return se.Errors[0].Code
		case errors.Is(err, errors.ErrUnsupported):
			if strings.Contains(err.Error(), "unsupported-xsd11") {
				return "unsupported:unsupported-xsd11"
			}
			return "unsupported:other"
		}
		t.Fatalf("compile: %v", err)
	}
	if doc == "" {
		return "ok"
	}
	errs, err := set.Validate(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(errs) > 0 {
		return errs[0].Code
	}
	return "ok"
}

// TestVersion11Rules sprawdza reguły, które XSD 1.1 zmienia względem 1.0 (ADR 0016, etap 11.1): ten sam schemat
// i dokument w trybie Version10 i Version11.
// REQ: VER-001, VER-003, VER-004, VER-005, VER-006, VER-007, VER-008, VER-009, VER-011
func TestVersion11Rules(t *testing.T) {
	cases := []struct {
		name        string
		schema, doc string
		want10      string
		want11      string
	}{
		{"default is 1.0", `<xs:schema ` + xsdNS + `><xs:element name="r" type="xs:string"/></xs:schema>`, `<r>x</r>`, "ok", "ok"},
		// VER-003: łącznik w grupie znaków i nieznana nazwa bloku.
		{"regex hyphen", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:simpleType><xs:restriction base="xs:string">
			<xs:pattern value="[a-c-1-4]+"/></xs:restriction></xs:simpleType></xs:element></xs:schema>`, `<r>a-3</r>`, "regex-syntax", "ok"},
		{"regex hyphen range end", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:simpleType><xs:restriction base="xs:string">
			<xs:pattern value="[a--]+"/></xs:restriction></xs:simpleType></xs:element></xs:schema>`, ``, "regex-syntax", "regex-syntax"},
		{"regex unknown block", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:simpleType><xs:restriction base="xs:string">
			<xs:pattern value="\p{IsNoSuchBlock}"/></xs:restriction></xs:simpleType></xs:element></xs:schema>`, `<r>ż</r>`, "regex-syntax", "ok"},
		// VER-004: ID z wartością domyślną, dwa atrybuty ID, wiązanie z właścicielem.
		{"ID default", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType>
			<xs:attribute name="id" type="xs:ID" default="a1"/></xs:complexType></xs:element></xs:schema>`, `<r/>`, "a-props-correct.3", "ok"},
		{"two ID attributes", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType>
			<xs:attribute name="a" type="xs:ID"/><xs:attribute name="b" type="xs:ID"/></xs:complexType></xs:element></xs:schema>`,
			`<r a="x" b="y"/>`, "ct-props-correct.5", "ok"},
		{"ID bound to parent", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:element name="id" type="xs:ID" maxOccurs="2"/></xs:sequence>
			<xs:attribute name="id" type="xs:ID"/></xs:complexType></xs:element></xs:schema>`,
			`<r id="k"><id>k</id><id>k</id></r>`, "cvc-id.2", "ok"},
		{"ID on two elements", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:element name="e" maxOccurs="2"><xs:complexType><xs:attribute name="id" type="xs:ID"/></xs:complexType></xs:element>
			</xs:sequence></xs:complexType></xs:element></xs:schema>`, `<r><e id="k"/><e id="k"/></r>`, "cvc-id.2", "cvc-id.2"},
		{"ID through union", `<xs:schema ` + xsdNS + `><xs:simpleType name="u"><xs:union memberTypes="xs:integer xs:ID"/></xs:simpleType>
			<xs:element name="r"><xs:complexType><xs:sequence><xs:element name="e" maxOccurs="4"><xs:complexType>
			<xs:attribute name="id" type="u"/></xs:complexType></xs:element></xs:sequence></xs:complexType></xs:element></xs:schema>`,
			`<r><e id="7"/><e id="7"/><e id="k"/><e id="k"/></r>`, "ok", "cvc-id.2"},
		{"ID in root content binds nothing", `<xs:schema ` + xsdNS + `><xs:simpleType name="ids"><xs:list itemType="xs:ID"/></xs:simpleType>
			<xs:element name="r"><xs:complexType><xs:simpleContent><xs:extension base="ids">
			<xs:attribute name="ref" type="xs:IDREF"/></xs:extension></xs:simpleContent></xs:complexType></xs:element></xs:schema>`,
			`<r ref="b">a b</r>`, "ok", "cvc-id.1"},
		// VER-005: cykl grup atrybutów.
		{"attribute group cycle", `<xs:schema ` + xsdNS + `>
			<xs:attributeGroup name="a"><xs:attribute name="x"/><xs:attributeGroup ref="b"/></xs:attributeGroup>
			<xs:attributeGroup name="b"><xs:attribute name="y"/><xs:attributeGroup ref="a"/></xs:attributeGroup>
			<xs:element name="r"><xs:complexType><xs:attributeGroup ref="b"/></xs:complexType></xs:element></xs:schema>`,
			`<r x="1" y="2"/>`, "src-attribute_group.3", "ok"},
		{"attribute group cycle closure", `<xs:schema ` + xsdNS + `>
			<xs:attributeGroup name="a"><xs:attribute name="x"/><xs:attributeGroup ref="b"/></xs:attributeGroup>
			<xs:attributeGroup name="b"><xs:attribute name="y"/><xs:attributeGroup ref="a"/></xs:attributeGroup>
			<xs:element name="r"><xs:complexType><xs:sequence>
			<xs:element name="p"><xs:complexType><xs:attributeGroup ref="a"/></xs:complexType></xs:element>
			<xs:element name="q"><xs:complexType><xs:attributeGroup ref="b"/></xs:complexType></xs:element>
			</xs:sequence></xs:complexType></xs:element></xs:schema>`,
			`<r><p x="1" y="2"/><q x="1" y="2"/></r>`, "src-attribute_group.3", "ok"},
		// VER-006: element konkuruje z symbolem wieloznacznym; wygrywa element.
		{"UPA element and wildcard", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:any processContents="lax" minOccurs="0"/><xs:element name="e" type="xs:int"/></xs:sequence></xs:complexType></xs:element></xs:schema>`,
			`<r><e>x</e></r>`, "cos-nonambig", "cvc-datatype-valid.1.2.1"},
		// VER-007: fixed z use="prohibited".
		{"fixed prohibited", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType>
			<xs:attribute name="a" use="prohibited" fixed="1"/></xs:complexType></xs:element></xs:schema>`, `<r/>`, "ok", "src-attribute.5"},
		// VER-008: anySimpleType jako członek unii, element listy, baza treści prostej.
		{"anySimpleType member", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:simpleType>
			<xs:union memberTypes="xs:int xs:anySimpleType"/></xs:simpleType></xs:element></xs:schema>`, `<r>x</r>`, "ok", "st-props-correct.1"},
		{"anySimpleType item", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:simpleType>
			<xs:list itemType="xs:anySimpleType"/></xs:simpleType></xs:element></xs:schema>`, `<r>x</r>`, "ok", "st-props-correct.1"},
		{"anySimpleType simple content", `<xs:schema ` + xsdNS + `>
			<xs:complexType name="t1"><xs:simpleContent><xs:extension base="xs:anySimpleType"/></xs:simpleContent></xs:complexType>
			<xs:complexType name="t2"><xs:simpleContent><xs:restriction base="t1"/></xs:simpleContent></xs:complexType>
			<xs:element name="r" type="t2"/></xs:schema>`, `<r>x</r>`, "ok", "cos-st-restricts.1.1"},
		// VER-009: complexContent rozszerza typ z treścią prostą.
		{"extension of simple content", `<xs:schema ` + xsdNS + `>
			<xs:complexType name="t1"><xs:simpleContent><xs:extension base="xs:string"/></xs:simpleContent></xs:complexType>
			<xs:complexType name="t2"><xs:complexContent><xs:extension base="t1"><xs:attribute name="a"/></xs:extension></xs:complexContent></xs:complexType>
			<xs:element name="r" type="t2"/></xs:schema>`, `<r>x</r>`, "ok", "cos-ct-extends.1.4"},
		// VER-011: odwołanie do przestrzeni XSI bez importu.
		{"xsi without import", `<xs:schema ` + xsdNS + ` xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
			<xs:element name="r"><xs:complexType><xs:attribute ref="xsi:type"/></xs:complexType></xs:element></xs:schema>`, ``, "src-resolve.4.2", "ok"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version10, c.schema, c.doc); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
		})
	}
}

// TestVersion11Unsupported: od etapu 11.5 (krok 2) tryb Version11 obsługuje wszystkie konstrukcje XSD 1.1, więc
// żadna nie kończy Compile błędem errors.ErrUnsupported (kod unsupported-xsd11); schematy, które go dawały
// (xs:override, atrybuty vc:), kompilują się, a zawartość xs:appinfo nie jest sprawdzana.
// REQ: VER-002
func TestVersion11Unsupported(t *testing.T) {
	schemas := map[string]string{
		"override": `<xs:schema ` + xsdNS + `><xs:override schemaLocation="o.xsd"/><xs:element name="r"/></xs:schema>`,
		"vc": `<xs:schema ` + xsdNS + ` xmlns:vc="http://www.w3.org/2007/XMLSchema-versioning" vc:minVersion="1.1">
			<xs:element name="r"/></xs:schema>`,
		"in appinfo": `<xs:schema ` + xsdNS + `><xs:annotation><xs:appinfo><xs:assert test="1"/></xs:appinfo></xs:annotation>
			<xs:element name="r"/></xs:schema>`,
	}
	for name, s := range schemas {
		t.Run(name, func(t *testing.T) {
			if got := versionOutcome(t, Version11, s, ""); got != "ok" {
				t.Errorf("Version11: got %s, want ok", got)
			}
		})
	}
}

// TestVersion11Names sprawdza, że w trybie Version11 typy nazw idą za XML 1.0 Fifth Edition także przy
// NameRules z Second Edition (część 2 XSD 1.1, 1.3).
// REQ: VER-012
func TestVersion11Names(t *testing.T) {
	s := `<xs:schema ` + xsdNS + `><xs:element name="r" type="xs:NCName"/></xs:schema>`
	// U+2070 (SUPERSCRIPT ZERO) jest NameStartChar w Fifth Edition, a nie jest literą w Second Edition.
	doc := "<r>⁰a</r>"
	if got := versionOutcome(t, Version10, s, doc); got == "ok" {
		t.Errorf("Version10: got ok, want an error for a Fifth Edition-only name")
	}
	if got := versionOutcome(t, Version11, s, doc); got != "ok" {
		t.Errorf("Version11: got %s, want ok", got)
	}
}

// TestVersion11LateHint sprawdza, że w trybie Version11 xsi:schemaLocation po pierwszym elemencie z danej
// przestrzeni nie jest błędem (dodatek G.1); w trybie 1.0 jest (schema-location-hint).
// REQ: VER-010
func TestVersion11LateHint(t *testing.T) {
	fsys := fstest.MapFS{
		"s.xsd": {Data: []byte(`<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:any processContents="lax" maxOccurs="unbounded"/></xs:sequence></xs:complexType></xs:element></xs:schema>`)},
		"h.xsd": {Data: []byte(`<xs:schema ` + xsdNS + ` targetNamespace="urn:f"><xs:element name="a"/><xs:element name="b"/></xs:schema>`)},
	}
	doc := `<r xmlns:f="urn:f" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><f:a/><f:b xsi:schemaLocation="urn:f h.xsd"/></r>`
	for _, c := range []struct {
		v    Version
		want string
	}{{Version10, "schema-location-hint"}, {Version11, ""}} {
		set, err := Config{Version: c.v, SchemaLocationHints: true}.Compile(fsys, "s.xsd")
		if err != nil {
			t.Fatal(err)
		}
		errs, err := set.Validate(strings.NewReader(doc))
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if len(errs) > 0 {
			got = errs[0].Code
		}
		if got != c.want {
			t.Errorf("version %d: got %q (%v), want %q", c.v, got, errs, c.want)
		}
	}
}

// TestVersion11Datatypes sprawdza typy i aspekty XSD 1.1 (ADR 0016, etap 11.2) na poziomie schematu i dokumentu.
// REQ: VER-013, VER-014
func TestVersion11Datatypes(t *testing.T) {
	el := func(body string) string {
		return `<xs:schema ` + xsdNS + `>` + body + `</xs:schema>`
	}
	cases := []struct {
		name        string
		schema, doc string
		want10      string
		want11      string
	}{
		{"dateTimeStamp", el(`<xs:element name="r" type="xs:dateTimeStamp"/>`), `<r>2026-12-15T10:00:00Z</r>`, "src-resolve", "ok"},
		{"dateTimeStamp without zone", el(`<xs:element name="r" type="xs:dateTimeStamp"/>`), `<r>2026-12-15T10:00:00</r>`, "src-resolve", "cvc-explicitTimezone-valid"},
		{"dayTimeDuration", el(`<xs:element name="r" type="xs:dayTimeDuration"/>`), `<r>P1Y</r>`, "src-resolve", "cvc-datatype-valid.1.2.1"},
		{"yearMonthDuration", el(`<xs:element name="r" type="xs:yearMonthDuration"/>`), `<r>P1Y2M</r>`, "src-resolve", "ok"},
		{"precisionDecimal", el(`<xs:element name="r" type="xs:precisionDecimal"/>`), ``, "src-resolve", "src-resolve"},
		{"anyAtomicType element", el(`<xs:element name="r" type="xs:anyAtomicType"/>`), `<r>x</r>`, "src-resolve", "ok"},
		{"anyAtomicType base", el(`<xs:simpleType name="t"><xs:restriction base="xs:anyAtomicType"/></xs:simpleType>`), ``, "src-resolve", "cos-st-restricts.1.1"},
		{"anyAtomicType member", el(`<xs:simpleType name="t"><xs:union memberTypes="xs:anyAtomicType"/></xs:simpleType>`), ``, "src-resolve", "st-props-correct.1"},
		{"xsi:type 1.1 type", el(`<xs:element name="r"/>`),
			`<r xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:type="xs:dayTimeDuration">P1M</r>`,
			"cvc-elt.4.2", "cvc-datatype-valid.1.2.1"},
		{"xsi:type derived from anyAtomicType", el(`<xs:element name="r" type="xs:anyAtomicType"/>`),
			`<r xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:type="xs:date">2026-12-15</r>`,
			"src-resolve", "ok"},
		{"explicitTimezone", el(`<xs:element name="r"><xs:simpleType><xs:restriction base="xs:date">
			<xs:explicitTimezone value="prohibited"/></xs:restriction></xs:simpleType></xs:element>`), `<r>2026-12-15Z</r>`, "sfs-content", "cvc-explicitTimezone-valid"},
		{"explicitTimezone bad value", el(`<xs:element name="r"><xs:simpleType><xs:restriction base="xs:date">
			<xs:explicitTimezone value="never"/></xs:restriction></xs:simpleType></xs:element>`), ``, "sfs-content", "sfs-attribute-value"},
		{"explicitTimezone on string", el(`<xs:element name="r"><xs:simpleType><xs:restriction base="xs:string">
			<xs:explicitTimezone value="required"/></xs:restriction></xs:simpleType></xs:element>`), ``, "sfs-content", "cos-applicable-facets"},
		{"explicitTimezone loosened", el(`<xs:element name="r"><xs:simpleType><xs:restriction base="xs:dateTimeStamp">
			<xs:explicitTimezone value="optional"/></xs:restriction></xs:simpleType></xs:element>`), ``, "sfs-content", "facet-fixed"},
		{"final extension", el(`<xs:simpleType name="t" final="extension"><xs:restriction base="xs:string"/></xs:simpleType>`), ``, "sfs-attribute-value", "ok"},
		{"+INF", el(`<xs:element name="r" type="xs:double" default="+INF"/>`), `<r/>`, "e-props-correct.2", "ok"},
		{"year 0000 bound", el(`<xs:element name="r"><xs:simpleType><xs:restriction base="xs:date">
			<xs:minInclusive value="0000-01-01"/></xs:restriction></xs:simpleType></xs:element>`), `<r>-0001-12-31</r>`, "facet-value", "cvc-minInclusive-valid"},
		{"anyURI any string", el(`<xs:element name="r" type="xs:anyURI"/>`), `<r>%%</r>`, "cvc-datatype-valid.1.2.1", "ok"},
		{"time key without day wrap", el(`<xs:element name="r"><xs:complexType><xs:sequence>
			<xs:element name="t" type="xs:time" maxOccurs="2"/></xs:sequence></xs:complexType>
			<xs:unique name="u"><xs:selector xpath="t"/><xs:field xpath="."/></xs:unique></xs:element>`),
			`<r><t>12:00:00Z</t><t>02:00:00+14:00</t></r>`, "cvc-identity-constraint.4.1", "ok"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version10, c.schema, c.doc); got != c.want10 {
				t.Errorf("1.0: got %s, want %s", got, c.want10)
			}
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("1.1: got %s, want %s", got, c.want11)
			}
		})
	}
}

// TestVersion11Wildcards sprawdza symbole wieloznaczne XSD 1.1 (część 1, 3.10, etap 11.3): notNamespace,
// notQName z ##defined i ##definedSibling, Wildcard Representation OK, Wildcard Properties Correct oraz sumę,
// przecięcie i podzbiór ograniczeń z nazwami wykluczonymi. W trybie 1.0 te atrybuty są błędem schematu.
// REQ: VER-015
func TestVersion11Wildcards(t *testing.T) {
	const tns = `targetNamespace="urn:t" xmlns="urn:t" elementFormDefault="qualified"`
	cases := []struct {
		name, schema, doc, want10, want11 string
	}{
		{"notNamespace element allowed", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:any notNamespace="##targetNamespace" processContents="skip"/></xs:sequence></xs:complexType></xs:element></xs:schema>`,
			`<r xmlns="urn:t"><x xmlns="urn:o"/></r>`, "sfs-attribute", "ok"},
		{"notNamespace excludes target", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:any notNamespace="##targetNamespace" processContents="skip"/></xs:sequence></xs:complexType></xs:element></xs:schema>`,
			`<r xmlns="urn:t"><x/></r>`, "sfs-attribute", "cvc-complex-type.2.4"},
		{"notNamespace allows no namespace", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:any notNamespace="urn:o" processContents="skip"/></xs:sequence></xs:complexType></xs:element></xs:schema>`,
			`<r xmlns="urn:t"><x xmlns=""/></r>`, "sfs-attribute", "ok"},
		{"notNamespace local", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:any notNamespace="##local" processContents="skip"/></xs:sequence></xs:complexType></xs:element></xs:schema>`,
			`<r xmlns="urn:t"><x xmlns=""/></r>`, "sfs-attribute", "cvc-complex-type.2.4"},
		{"notNamespace empty", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:any notNamespace=""/></xs:sequence></xs:complexType></xs:element></xs:schema>`, ``, "sfs-attribute", "sfs-attribute-value"},
		{"namespace and notNamespace", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:any namespace="##any" notNamespace="urn:o"/></xs:sequence></xs:complexType></xs:element></xs:schema>`, ``, "sfs-attribute", "src-wildcard"},
		{"notQName", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:any notQName="a" processContents="skip" maxOccurs="2"/></xs:sequence></xs:complexType></xs:element></xs:schema>`,
			`<r xmlns="urn:t"><b/><a/></r>`, "sfs-attribute", "cvc-complex-type.2.4"},
		{"notQName outside namespace", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:any namespace="urn:o" notQName="a"/></xs:sequence></xs:complexType></xs:element></xs:schema>`, ``, "sfs-attribute", "w-props-correct"},
		{"notQName undeclared prefix", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:any notQName="p:a"/></xs:sequence></xs:complexType></xs:element></xs:schema>`, ``, "sfs-attribute", "src-qname"},
		{"definedSibling on anyAttribute", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="r"><xs:complexType>
			<xs:anyAttribute notQName="##definedSibling"/></xs:complexType></xs:element></xs:schema>`, ``, "sfs-attribute", "sfs-attribute-value"},
		{"defined", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="g"/><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:any notQName="##defined" processContents="lax" maxOccurs="2"/></xs:sequence></xs:complexType></xs:element></xs:schema>`,
			`<r xmlns="urn:t"><h/><g/></r>`, "sfs-attribute", "cvc-complex-type.2.4"},
		{"definedSibling", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:element name="s" minOccurs="0"/><xs:any notQName="##definedSibling" processContents="skip" maxOccurs="2"/>
			</xs:sequence></xs:complexType></xs:element></xs:schema>`,
			`<r xmlns="urn:t"><h/><s/></r>`, "sfs-attribute", "cvc-complex-type.2.4"},
		{"attribute notQName", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:element name="r"><xs:complexType>
			<xs:anyAttribute notQName="a" processContents="skip"/></xs:complexType></xs:element></xs:schema>`,
			`<r xmlns="urn:t" xmlns:t="urn:t" t:b="1" t:a="2"/>`, "sfs-attribute", "cvc-complex-type.3.2.2"},
		{"attribute defined", `<xs:schema ` + xsdNS + ` ` + tns + `><xs:attribute name="g"/><xs:element name="r"><xs:complexType>
			<xs:anyAttribute notQName="##defined" processContents="lax"/></xs:complexType></xs:element></xs:schema>`,
			`<r xmlns="urn:t" xmlns:t="urn:t" t:h="1" t:g="2"/>`, "sfs-attribute", "cvc-complex-type.3.2.2"},
		// Attribute Wildcard Intersection: grupa atrybutów i symbol lokalny; nazwy wykluczone przechodzą do wyniku.
		{"intersection keeps names", `<xs:schema ` + xsdNS + ` ` + tns + `>
			<xs:attributeGroup name="g"><xs:anyAttribute notNamespace="urn:o" notQName="a" processContents="skip"/></xs:attributeGroup>
			<xs:element name="r"><xs:complexType><xs:attributeGroup ref="g"/><xs:anyAttribute notNamespace="urn:p" processContents="skip"/>
			</xs:complexType></xs:element></xs:schema>`, `<r xmlns="urn:t" xmlns:t="urn:t" t:a="1"/>`, "sfs-attribute", "cvc-complex-type.3.2.2"},
		{"intersection of not sets", `<xs:schema ` + xsdNS + ` ` + tns + `>
			<xs:attributeGroup name="g"><xs:anyAttribute notNamespace="urn:o" processContents="skip"/></xs:attributeGroup>
			<xs:element name="r"><xs:complexType><xs:attributeGroup ref="g"/><xs:anyAttribute notNamespace="urn:p" processContents="skip"/>
			</xs:complexType></xs:element></xs:schema>`, `<r xmlns="urn:t" xmlns:p="urn:p" p:a="1"/>`, "sfs-attribute", "cvc-complex-type.3.2.2"},
		// Attribute Wildcard Union przy rozszerzeniu: (not {o}) ∪ (not {p}) = ##any, (not {o, p}) ∪ {o} = not {p}.
		{"union of not sets", `<xs:schema ` + xsdNS + ` ` + tns + `>
			<xs:complexType name="b"><xs:anyAttribute notNamespace="urn:o" processContents="skip"/></xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:extension base="b">
			<xs:anyAttribute notNamespace="urn:p" processContents="skip"/></xs:extension></xs:complexContent></xs:complexType></xs:element></xs:schema>`,
			`<r xmlns="urn:t" xmlns:o="urn:o" xmlns:p="urn:p" o:a="1" p:a="1"/>`, "sfs-attribute", "ok"},
		{"union of not and set", `<xs:schema ` + xsdNS + ` ` + tns + `>
			<xs:complexType name="b"><xs:anyAttribute notNamespace="urn:o urn:p" processContents="skip"/></xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:extension base="b">
			<xs:anyAttribute namespace="urn:o" processContents="skip"/></xs:extension></xs:complexContent></xs:complexType></xs:element></xs:schema>`,
			`<r xmlns="urn:t" xmlns:o="urn:o" xmlns:p="urn:p" o:a="1" p:a="1"/>`, "sfs-attribute", "cvc-complex-type.3.2.2"},
		// Wildcard Subset przy restrykcji: symbol pochodny bez nazwy wykluczonej w bazie nie jest podzbiorem.
		{"subset needs excluded name", `<xs:schema ` + xsdNS + ` ` + tns + `>
			<xs:complexType name="b"><xs:anyAttribute notQName="a" processContents="skip"/></xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:restriction base="b">
			<xs:anyAttribute processContents="skip"/></xs:restriction></xs:complexContent></xs:complexType></xs:element></xs:schema>`,
			``, "sfs-attribute", "derivation-ok-restriction.4.2"},
		{"subset with excluded name", `<xs:schema ` + xsdNS + ` ` + tns + `>
			<xs:complexType name="b"><xs:anyAttribute notQName="a" processContents="skip"/></xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:restriction base="b">
			<xs:anyAttribute notQName="a b" processContents="skip"/></xs:restriction></xs:complexContent></xs:complexType></xs:element></xs:schema>`,
			`<r xmlns="urn:t" c="1"/>`, "sfs-attribute", "ok"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version10, c.schema, c.doc); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
		})
	}
}

// TestVersion11All sprawdza grupę all z XSD 1.1 (część 1, 3.8, 3.4.2.3.3, 3.9.6.2; etap 11.3): liczności cząstek
// większe od 1, symbole wieloznaczne i odwołania do grup all w all, rozszerzenie all przez all (ten sam
// minOccurs) i treść mieszaną bez cząstki przy bazie z all. W trybie 1.0 te schematy są błędne.
// REQ: VER-016
func TestVersion11All(t *testing.T) {
	cases := []struct {
		name, schema, doc, want10, want11 string
	}{
		{"maxOccurs above 1", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType><xs:all>
			<xs:element name="a" maxOccurs="3"/><xs:element name="b"/></xs:all></xs:complexType></xs:element></xs:schema>`,
			`<r><a/><b/><a/><a/></r>`, "sfs-attribute-value", "ok"},
		{"maxOccurs exceeded", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType><xs:all>
			<xs:element name="a" maxOccurs="2"/><xs:element name="b"/></xs:all></xs:complexType></xs:element></xs:schema>`,
			`<r><a/><b/><a/><a/></r>`, "sfs-attribute-value", "cvc-complex-type.2.4"},
		{"minOccurs above 1", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType><xs:all>
			<xs:element name="a" minOccurs="2" maxOccurs="2"/><xs:element name="b"/></xs:all></xs:complexType></xs:element></xs:schema>`,
			`<r><a/><b/></r>`, "sfs-attribute-value", "cvc-complex-type.2.4"},
		{"wildcard", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType><xs:all>
			<xs:element name="a"/><xs:any processContents="skip" maxOccurs="2"/></xs:all></xs:complexType></xs:element></xs:schema>`,
			`<r><x/><a/><y/></r>`, "sfs-content", "ok"},
		{"element wins over wildcard", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType><xs:all>
			<xs:element name="a" type="xs:int"/><xs:any processContents="skip"/></xs:all></xs:complexType></xs:element></xs:schema>`,
			`<r><a>x</a><b/></r>`, "sfs-content", "cvc-datatype-valid.1.2.1"},
		{"element exhausted goes to wildcard", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType><xs:all>
			<xs:element name="a" type="xs:int"/><xs:any processContents="skip"/></xs:all></xs:complexType></xs:element></xs:schema>`,
			`<r><a>1</a><a>x</a></r>`, "sfs-content", "ok"},
		{"group reference", `<xs:schema ` + xsdNS + `><xs:group name="g"><xs:all><xs:element name="b"/></xs:all></xs:group>
			<xs:element name="r"><xs:complexType><xs:all><xs:element name="a"/><xs:group ref="g"/></xs:all></xs:complexType></xs:element></xs:schema>`,
			`<r><b/><a/></r>`, "sfs-content", "ok"},
		{"group reference to a sequence", `<xs:schema ` + xsdNS + `><xs:group name="g"><xs:sequence><xs:element name="b"/></xs:sequence></xs:group>
			<xs:element name="r"><xs:complexType><xs:all><xs:element name="a"/><xs:group ref="g"/></xs:all></xs:complexType></xs:element></xs:schema>`,
			``, "sfs-content", "cos-all-limited.2"},
		{"group reference with maxOccurs", `<xs:schema ` + xsdNS + `><xs:group name="g"><xs:all><xs:element name="b"/></xs:all></xs:group>
			<xs:element name="r"><xs:complexType><xs:all><xs:element name="a"/><xs:group ref="g" maxOccurs="2"/></xs:all></xs:complexType></xs:element></xs:schema>`,
			``, "sfs-content", "sfs-attribute-value"},
		{"all extended by all", `<xs:schema ` + xsdNS + `>
			<xs:complexType name="b"><xs:all><xs:element name="a"/></xs:all></xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:extension base="b"><xs:all><xs:element name="c"/></xs:all>
			</xs:extension></xs:complexContent></xs:complexType></xs:element></xs:schema>`, `<r><c/><a/></r>`, "cos-all-limited.1.2", "ok"},
		{"all extended with other minOccurs", `<xs:schema ` + xsdNS + `>
			<xs:complexType name="b"><xs:all><xs:element name="a"/></xs:all></xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:extension base="b"><xs:all minOccurs="0"><xs:element name="c"/></xs:all>
			</xs:extension></xs:complexContent></xs:complexType></xs:element></xs:schema>`, ``, "cos-all-limited.1.2", "cos-ct-extends.1.4.3.2.2.2"},
		{"all extended by sequence", `<xs:schema ` + xsdNS + `>
			<xs:complexType name="b"><xs:all><xs:element name="a"/></xs:all></xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:extension base="b"><xs:sequence><xs:element name="c"/></xs:sequence>
			</xs:extension></xs:complexContent></xs:complexType></xs:element></xs:schema>`, ``, "cos-all-limited.1.2", "cos-all-limited.1.2"},
		{"mixed extension keeps all", `<xs:schema ` + xsdNS + `>
			<xs:complexType name="b" mixed="true"><xs:all><xs:element name="a"/></xs:all></xs:complexType>
			<xs:element name="r"><xs:complexType mixed="true"><xs:complexContent><xs:extension base="b"/>
			</xs:complexContent></xs:complexType></xs:element></xs:schema>`, `<r>t<a/></r>`, "cos-all-limited.1.2", "ok"},
		{"mixed extension with empty sequence", `<xs:schema ` + xsdNS + `>
			<xs:complexType name="b" mixed="true"><xs:all><xs:element name="a"/></xs:all></xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent mixed="true"><xs:extension base="b"><xs:sequence/></xs:extension>
			</xs:complexContent></xs:complexType></xs:element></xs:schema>`, `<r>t<a/></r>`, "cos-all-limited.1.2", "ok"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version10, c.schema, c.doc); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
		})
	}
}

// TestVersion11OpenContent sprawdza otwartą treść XSD 1.1 (część 1, 3.4.2.3.3 punkty 5–6, 3.4.4.3, 3.4.6):
// openContent w trybach interleave, suffix i none, defaultOpenContent z appliesToEmpty, dziedziczenie przy
// rozszerzeniu i warunki restrykcji. W trybie 1.0 te elementy są błędem schematu.
// REQ: VER-017
func TestVersion11OpenContent(t *testing.T) {
	const seq = `<xs:sequence><xs:element name="a"/><xs:element name="b" minOccurs="0"/></xs:sequence>`
	ct := func(oc string) string {
		return `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType>` + oc + seq + `</xs:complexType></xs:element></xs:schema>`
	}
	const any = `<xs:any namespace="##local" processContents="skip"/>`
	cases := []struct {
		name, schema, doc, want10, want11 string
	}{
		{"interleave", ct(`<xs:openContent>` + any + `</xs:openContent>`), `<r><x/><a/><y/><b/><z/></r>`, "sfs-content", "ok"},
		{"model first", ct(`<xs:openContent>` + any + `</xs:openContent>`), `<r><a/><a/></r>`, "sfs-content", "ok"},
		{"model incomplete", ct(`<xs:openContent>` + any + `</xs:openContent>`), `<r><x/></r>`, "sfs-content", "cvc-complex-type.2.4"},
		{"suffix", ct(`<xs:openContent mode="suffix">` + any + `</xs:openContent>`), `<r><a/><b/><x/><y/></r>`, "sfs-content", "ok"},
		{"suffix takes the rest", ct(`<xs:openContent mode="suffix">` + any + `</xs:openContent>`), `<r><a/><x/><b/></r>`, "sfs-content", "ok"},
		{"suffix then model", ct(`<xs:openContent mode="suffix"><xs:any namespace="urn:o" processContents="skip"/></xs:openContent>`),
			`<r><a/><o:x xmlns:o="urn:o"/><b/></r>`, "sfs-content", "cvc-complex-type.2.4"},
		{"suffix before model", ct(`<xs:openContent mode="suffix">` + any + `</xs:openContent>`), `<r><x/><a/></r>`, "sfs-content", "cvc-complex-type.2.4"},
		{"namespace not allowed", ct(`<xs:openContent>` + any + `</xs:openContent>`), `<r><a/><x xmlns="urn:o"/></r>`, "sfs-content", "cvc-complex-type.2.4"},
		{"mode none", ct(`<xs:openContent mode="none"/>`), `<r><a/><x/></r>`, "sfs-content", "cvc-complex-type.2.4"},
		{"mode none with any", ct(`<xs:openContent mode="none">` + any + `</xs:openContent>`), ``, "sfs-content", "src-ct-open-content"},
		{"interleave without any", ct(`<xs:openContent/>`), ``, "sfs-content", "src-ct-open-content"},
		{"default open content", `<xs:schema ` + xsdNS + `><xs:defaultOpenContent>` + any + `</xs:defaultOpenContent>
			<xs:element name="r"><xs:complexType>` + seq + `</xs:complexType></xs:element></xs:schema>`, `<r><x/><a/></r>`, "sfs-content", "ok"},
		{"default open content not for empty", `<xs:schema ` + xsdNS + `><xs:defaultOpenContent>` + any + `</xs:defaultOpenContent>
			<xs:element name="r"><xs:complexType/></xs:element></xs:schema>`, `<r><x/></r>`, "sfs-content", "cvc-complex-type.2.1"},
		{"default open content applies to empty", `<xs:schema ` + xsdNS + `><xs:defaultOpenContent appliesToEmpty="true">` + any + `</xs:defaultOpenContent>
			<xs:element name="r"><xs:complexType/></xs:element></xs:schema>`, `<r><x/></r>`, "sfs-content", "ok"},
		{"overridden by none", `<xs:schema ` + xsdNS + `><xs:defaultOpenContent>` + any + `</xs:defaultOpenContent>
			<xs:element name="r"><xs:complexType><xs:openContent mode="none"/>` + seq + `</xs:complexType></xs:element></xs:schema>`,
			`<r><x/><a/></r>`, "sfs-content", "cvc-complex-type.2.4"},
		{"extension keeps base open content", `<xs:schema ` + xsdNS + `><xs:complexType name="b"><xs:openContent>` + any + `</xs:openContent>` + seq + `</xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:extension base="b"><xs:sequence><xs:element name="c"/></xs:sequence>
			</xs:extension></xs:complexContent></xs:complexType></xs:element></xs:schema>`, `<r><a/><x/><c/></r>`, "sfs-content", "ok"},
		{"extension unites wildcards", `<xs:schema ` + xsdNS + `><xs:complexType name="b"><xs:openContent>` + any + `</xs:openContent>` + seq + `</xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:extension base="b"><xs:openContent>
			<xs:any namespace="urn:o" processContents="skip"/></xs:openContent></xs:extension></xs:complexContent></xs:complexType></xs:element></xs:schema>`,
			`<r><x/><a/><o:y xmlns:o="urn:o"/></r>`, "sfs-content", "ok"},
		{"suffix cannot extend interleave", `<xs:schema ` + xsdNS + `><xs:complexType name="b"><xs:openContent>` + any + `</xs:openContent>` + seq + `</xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:extension base="b"><xs:openContent mode="suffix">` + any + `</xs:openContent>
			</xs:extension></xs:complexContent></xs:complexType></xs:element></xs:schema>`, ``, "sfs-content", "cos-ct-extends.1.4.3.2.2.3"},
		{"restriction adds open content", `<xs:schema ` + xsdNS + `><xs:complexType name="b">` + seq + `</xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:restriction base="b"><xs:openContent>` + any + `</xs:openContent>` + seq + `
			</xs:restriction></xs:complexContent></xs:complexType></xs:element></xs:schema>`, ``, "sfs-content", "derivation-ok-restriction.5.4.2"},
		{"restriction with weaker processing", `<xs:schema ` + xsdNS + `><xs:complexType name="b"><xs:openContent><xs:any namespace="##local" processContents="lax"/></xs:openContent>` + seq + `</xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:restriction base="b"><xs:openContent>` + any + `</xs:openContent>` + seq + `
			</xs:restriction></xs:complexContent></xs:complexType></xs:element></xs:schema>`, ``, "sfs-content", "derivation-ok-restriction.5.4.2"},
		{"restriction with narrower open content", `<xs:schema ` + xsdNS + `><xs:complexType name="b"><xs:openContent><xs:any processContents="skip"/></xs:openContent>` + seq + `</xs:complexType>
			<xs:element name="r"><xs:complexType><xs:complexContent><xs:restriction base="b"><xs:openContent>` + any + `</xs:openContent>` + seq + `
			</xs:restriction></xs:complexContent></xs:complexType></xs:element></xs:schema>`, `<r><a/><x/></r>`, "sfs-content", "ok"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version10, c.schema, c.doc); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
		})
	}
}

// TestVersion11DefaultAttributes sprawdza defaultAttributes i defaultAttributesApply (XSD 1.1, część 1, 3.4.2.4
// i 3.4.2.5): grupa atrybutów wskazana w elemencie schema dochodzi do każdego typu złożonego dokumentu, chyba że
// typ ma defaultAttributesApply="false". W trybie 1.0 oba atrybuty są błędem schematu.
// REQ: VER-018
func TestVersion11DefaultAttributes(t *testing.T) {
	head := `<xs:schema ` + xsdNS + ` xmlns:t="urn:t" targetNamespace="urn:t" defaultAttributes="t:g">
		<xs:attributeGroup name="g"><xs:attribute name="d" type="xs:int"/><xs:anyAttribute namespace="urn:o" processContents="skip"/></xs:attributeGroup>`
	cases := []struct {
		name, schema, doc, want10, want11 string
	}{
		{"applies", head + `<xs:element name="r"><xs:complexType/></xs:element></xs:schema>`,
			`<t:r xmlns:t="urn:t" d="1"/>`, "sfs-attribute", "ok"},
		{"typed", head + `<xs:element name="r"><xs:complexType/></xs:element></xs:schema>`,
			`<t:r xmlns:t="urn:t" d="x"/>`, "sfs-attribute", "cvc-datatype-valid.1.2.1"},
		{"wildcard", head + `<xs:element name="r"><xs:complexType/></xs:element></xs:schema>`,
			`<t:r xmlns:t="urn:t" xmlns:o="urn:o" o:x="1"/>`, "sfs-attribute", "ok"},
		{"apply false", head + `<xs:element name="r"><xs:complexType defaultAttributesApply="false"/></xs:element></xs:schema>`,
			`<t:r xmlns:t="urn:t" d="1"/>`, "sfs-attribute", "cvc-complex-type.3.2.1"},
		{"simple content", head + `<xs:element name="r"><xs:complexType><xs:simpleContent><xs:extension base="xs:string"/>
			</xs:simpleContent></xs:complexType></xs:element></xs:schema>`, `<t:r xmlns:t="urn:t" d="1">a</t:r>`, "sfs-attribute", "ok"},
		{"explicit reference too", head + `<xs:element name="r"><xs:complexType><xs:attributeGroup ref="t:g"/></xs:complexType>
			</xs:element></xs:schema>`, `<t:r xmlns:t="urn:t" d="1"/>`, "sfs-attribute", "ok"},
		{"undefined group", `<xs:schema ` + xsdNS + ` xmlns:t="urn:t" targetNamespace="urn:t" defaultAttributes="t:none">
			<xs:element name="r"/></xs:schema>`, ``, "sfs-attribute", "src-resolve"},
		{"attribute on other element", `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:complexType defaultAttributesApply="true"/>
			</xs:element></xs:schema>`, ``, "sfs-attribute", "ok"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version10, c.schema, c.doc); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
		})
	}
}

// TestVersion11LocalTargetNamespace sprawdza targetNamespace lokalnych deklaracji elementów i atrybutów (XSD 1.1,
// część 1, 3.2.2.2, 3.3.2.3, src-attribute.6, src-element.4): przestrzeń inna niż docelowa tylko w restrykcji typu
// innego niż xs:anyType. W trybie 1.0 atrybut jest błędem schematu.
// REQ: VER-019
func TestVersion11LocalTargetNamespace(t *testing.T) {
	base := `<xs:schema ` + xsdNS + ` xmlns:t="urn:t" targetNamespace="urn:t" xmlns:o="urn:o">
		<xs:import namespace="urn:o"/>
		<xs:complexType name="b"><xs:sequence><xs:any namespace="##any" processContents="lax" minOccurs="0"/></xs:sequence>
		<xs:anyAttribute namespace="##any" processContents="lax"/></xs:complexType>`
	restr := func(body string) string {
		return base + `<xs:element name="r"><xs:complexType><xs:complexContent><xs:restriction base="t:b">` + body +
			`</xs:restriction></xs:complexContent></xs:complexType></xs:element></xs:schema>`
	}
	cases := []struct {
		name, schema, doc, want10, want11 string
	}{
		{"element in restriction", restr(`<xs:sequence><xs:element name="e" targetNamespace="urn:o" type="xs:int"/></xs:sequence>`),
			`<t:r xmlns:t="urn:t"><o:e xmlns:o="urn:o">1</o:e></t:r>`, "sfs-attribute", "ok"},
		{"element typed", restr(`<xs:sequence><xs:element name="e" targetNamespace="urn:o" type="xs:int"/></xs:sequence>`),
			`<t:r xmlns:t="urn:t"><o:e xmlns:o="urn:o">x</o:e></t:r>`, "sfs-attribute", "cvc-datatype-valid.1.2.1"},
		{"element unqualified name", restr(`<xs:sequence><xs:element name="e" targetNamespace="" type="xs:int" minOccurs="0"/></xs:sequence>`),
			`<t:r xmlns:t="urn:t"><e>1</e></t:r>`, "sfs-attribute", "ok"},
		{"attribute in restriction", restr(`<xs:attribute name="a" targetNamespace="urn:o" type="xs:int"/>`),
			`<t:r xmlns:t="urn:t" xmlns:o="urn:o" o:a="x"/>`, "sfs-attribute", "cvc-datatype-valid.1.2.1"},
		{"element outside restriction", base + `<xs:element name="r"><xs:complexType><xs:sequence>
			<xs:element name="e" targetNamespace="urn:o"/></xs:sequence></xs:complexType></xs:element></xs:schema>`, ``, "sfs-attribute", "src-element.4"},
		{"attribute in extension", base + `<xs:element name="r"><xs:complexType><xs:complexContent><xs:extension base="t:b">
			<xs:attribute name="a" targetNamespace="urn:o"/></xs:extension></xs:complexContent></xs:complexType></xs:element></xs:schema>`,
			``, "sfs-attribute", "src-attribute.6"},
		{"restriction of anyType", base + `<xs:element name="r"><xs:complexType><xs:complexContent><xs:restriction base="xs:anyType">
			<xs:sequence><xs:element name="e" targetNamespace="urn:o"/></xs:sequence></xs:restriction></xs:complexContent></xs:complexType></xs:element></xs:schema>`,
			``, "sfs-attribute", "src-element.4"},
		{"own namespace anywhere", base + `<xs:element name="r"><xs:complexType><xs:sequence>
			<xs:element name="e" targetNamespace="urn:t"/></xs:sequence></xs:complexType></xs:element></xs:schema>`,
			`<t:r xmlns:t="urn:t"><t:e/></t:r>`, "sfs-attribute", "ok"},
		{"with form", restr(`<xs:sequence><xs:element name="e" targetNamespace="urn:o" form="qualified"/></xs:sequence>`),
			``, "sfs-attribute", "src-element.4"},
		{"with ref", base + `<xs:element name="g"/><xs:element name="r"><xs:complexType><xs:sequence>
			<xs:element ref="t:g" targetNamespace="urn:t"/></xs:sequence></xs:complexType></xs:element></xs:schema>`, ``, "sfs-attribute", "src-element.4"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version10, c.schema, c.doc); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
		})
	}
}

// TestVersion11Inheritable sprawdza atrybut inheritable (XSD 1.1, część 1, 3.2.2 i 3.5): {inheritable} deklaracji
// i użycia atrybutu oraz warunek restrykcji, że użycie zachowuje {inheritable} bazy (3.4.6.3, punkt 3 z 5.3).
// Atrybuty dziedziczone wykorzystają alternatywy typów i asercje (etap 11.4). W trybie 1.0 atrybut jest błędem
// schematu.
// REQ: VER-020
func TestVersion11Inheritable(t *testing.T) {
	head := `<xs:schema ` + xsdNS + `><xs:attribute name="g" type="xs:int" inheritable="true"/>
		<xs:complexType name="b"><xs:attribute name="a" inheritable="true"/><xs:attribute ref="g"/>
		<xs:attribute name="c"/></xs:complexType>`
	restr := func(attrs string) string {
		return head + `<xs:element name="r"><xs:complexType><xs:complexContent><xs:restriction base="b">` + attrs +
			`</xs:restriction></xs:complexContent></xs:complexType></xs:element></xs:schema>`
	}
	cases := []struct {
		name, schema, doc, want10, want11 string
	}{
		{"declarations", restr(``), `<r a="x" g="1" c="y"/>`, "sfs-attribute", "ok"},
		{"restriction keeps", restr(`<xs:attribute name="a" inheritable="true"/><xs:attribute ref="g"/><xs:attribute name="c" inheritable="false"/>`),
			`<r a="x" g="1"/>`, "sfs-attribute", "ok"},
		{"restriction drops", restr(`<xs:attribute name="a"/>`), ``, "sfs-attribute", "attribute-inheritable"},
		{"restriction adds", restr(`<xs:attribute name="c" inheritable="true"/>`), ``, "sfs-attribute", "attribute-inheritable"},
		{"reference overrides", restr(`<xs:attribute ref="g" inheritable="false"/>`), ``, "sfs-attribute", "attribute-inheritable"},
		{"bad value", `<xs:schema ` + xsdNS + `><xs:attribute name="g" inheritable="yes"/></xs:schema>`, ``, "sfs-attribute", "sfs-attribute-value"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version10, c.schema, c.doc); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
		})
	}
}

// TestVersion11IdentityRef sprawdza ref na key, unique i keyref (XSD 1.1, część 1, 3.11.2 i 3.11.3): odwołanie
// daje to samo ograniczenie tożsamości w innym elemencie. W trybie 1.0 ref jest błędem schematu.
// REQ: VER-021
func TestVersion11IdentityRef(t *testing.T) {
	head := `<xs:schema ` + xsdNS + `>
		<xs:element name="r"><xs:complexType><xs:sequence>
			<xs:element name="a" maxOccurs="unbounded"><xs:complexType><xs:attribute name="id"/><xs:attribute name="to"/></xs:complexType></xs:element>
			<xs:element name="s" minOccurs="0"><xs:complexType><xs:sequence>
				<xs:element name="a" maxOccurs="unbounded"><xs:complexType><xs:attribute name="id"/><xs:attribute name="to"/></xs:complexType></xs:element>
			</xs:sequence></xs:complexType>`
	tail := `</xs:element></xs:sequence></xs:complexType>
			<xs:key name="k"><xs:selector xpath="a"/><xs:field xpath="@id"/></xs:key>
			<xs:keyref name="kr" refer="k"><xs:selector xpath="a"/><xs:field xpath="@to"/></xs:keyref>
		</xs:element></xs:schema>`
	cases := []struct {
		name, schema, doc, want10, want11 string
	}{
		{"key ref", head + `<xs:key ref="k"/>` + tail, `<r><a id="1"/><s><a id="1"/><a id="2"/></s></r>`, "sfs-attribute", "ok"},
		{"key ref duplicate", head + `<xs:key ref="k"/>` + tail, `<r><a id="1"/><s><a id="2"/><a id="2"/></s></r>`, "sfs-attribute", "cvc-identity-constraint.4.2.2"},
		{"keyref ref", head + `<xs:key ref="k"/><xs:keyref ref="kr"/>` + tail, `<r><a id="1"/><s><a id="2" to="3"/></s></r>`, "sfs-attribute", "cvc-identity-constraint.4.3"},
		{"wrong category", head + `<xs:unique ref="k"/>` + tail, ``, "sfs-attribute", "src-identity-constraint.5"},
		{"ref with selector", head + `<xs:key ref="k"><xs:selector xpath="a"/><xs:field xpath="@id"/></xs:key>` + tail, ``, "sfs-attribute", "src-identity-constraint.4"},
		{"name and ref", head + `<xs:key name="k2" ref="k"/>` + tail, ``, "sfs-attribute", "src-identity-constraint.1"},
		{"name without selector", head + `<xs:key name="k2"/>` + tail, ``, "sfs-content", "src-identity-constraint.2"},
		{"keyref without refer", head + `<xs:keyref name="k2"><xs:selector xpath="a"/><xs:field xpath="@to"/></xs:keyref>` + tail, ``, "sfs-attribute-required", "src-identity-constraint.3"},
		{"undefined", head + `<xs:key ref="none"/>` + tail, ``, "sfs-attribute", "src-resolve"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version10, c.schema, c.doc); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
		})
	}
}

// TestVersion11SubstitutionGroups sprawdza listę głów w substitutionGroup (XSD 1.1, część 1, 3.3.2.2 i 3.3.6):
// element należy do grupy podstawienia każdej głowy (przechodnio), typ bez atrybutu type pochodzi z pierwszej głowy,
// a e-props-correct.4 sprawdza typ względem każdej głowy. W trybie 1.0 lista jest błędem schematu.
// REQ: VER-022
func TestVersion11SubstitutionGroups(t *testing.T) {
	head := `<xs:schema ` + xsdNS + `>
		<xs:element name="h1" type="xs:decimal"/><xs:element name="h2" type="xs:decimal"/><xs:element name="h3" type="xs:int" substitutionGroup="h2"/>`
	use := `<xs:element name="r"><xs:complexType><xs:sequence>
		<xs:element name="x" minOccurs="0"><xs:complexType><xs:sequence><xs:element ref="h1" maxOccurs="unbounded"/></xs:sequence></xs:complexType></xs:element>
		<xs:element name="y" minOccurs="0"><xs:complexType><xs:sequence><xs:element ref="h2" maxOccurs="unbounded"/></xs:sequence></xs:complexType></xs:element>
		</xs:sequence></xs:complexType></xs:element></xs:schema>`
	cases := []struct {
		name, schema, doc, want10, want11 string
	}{
		{"both heads", head + `<xs:element name="m" substitutionGroup="h1 h2"/>` + use, `<r><x><m>1.5</m></x><y><m>2</m></y></r>`, "sfs-attribute-value", "ok"},
		{"type of first head", head + `<xs:element name="m" substitutionGroup="h3 h1"/>` + use, `<r><x><m>1.5</m></x></r>`, "sfs-attribute-value", "cvc-datatype-valid.1.2.1"},
		{"transitive", head + `<xs:element name="m" substitutionGroup="h3 h1"/>` + use, `<r><x><m>1</m></x><y><m>2</m><h3>3</h3></y></r>`, "sfs-attribute-value", "ok"},
		{"type not derived from one head", head + `<xs:element name="m" type="xs:decimal" substitutionGroup="h1 h3"/>` + use, ``, "sfs-attribute-value", "e-props-correct.4"},
		{"single head", head + `<xs:element name="m" substitutionGroup="h1"/>` + use, `<r><x><m>1</m></x></r>`, "ok", "ok"},
		{"cycle", `<xs:schema ` + xsdNS + `><xs:element name="a" substitutionGroup="c b"/><xs:element name="b"/><xs:element name="c" substitutionGroup="a"/></xs:schema>`,
			``, "sfs-attribute-value", "e-props-correct.6"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version10, c.schema, c.doc); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
		})
	}
}

// TestVersion11XPathEngine: rdzeń nie ma silnika XPath; xs:assert bez Config.XPath to błąd schematu
// xsd11-xpath-engine, a błąd statyczny wyrażenia zgłoszony przez silnik to as-props-correct.2. Kontekst
// statyczny dostaje przestrzenie nazw w zasięgu, xpathDefaultNamespace i $value.
// REQ: VER-023, VER-024, VER-025
func TestVersion11XPathEngine(t *testing.T) {
	s := `<xs:schema ` + xsdNS + ` xmlns:p="urn:p" targetNamespace="urn:t" xpathDefaultNamespace="##targetNamespace">
		<xs:element name="r"><xs:complexType><xs:assert test="bad"/><xs:assert test="ok" xpathDefaultNamespace="##local"/></xs:complexType></xs:element></xs:schema>`
	if got := versionOutcome(t, Version11, s, ""); got != "xsd11-xpath-engine" {
		t.Errorf("without an engine: %s, want xsd11-xpath-engine", got)
	}
	facet := `<xs:schema ` + xsdNS + `><xs:simpleType name="t"><xs:restriction base="xs:int"><xs:assertion test="$value gt 0"/>
		</xs:restriction></xs:simpleType></xs:schema>`
	if got := versionOutcome(t, Version11, facet, ""); got != "xsd11-xpath-engine" {
		t.Errorf("assertion facet without an engine: %s, want xsd11-xpath-engine", got)
	}
	alt := `<xs:schema ` + xsdNS + `><xs:element name="r"><xs:alternative test="@a" type="xs:int"/></xs:element></xs:schema>`
	if got := versionOutcome(t, Version11, alt, ""); got != "xsd11-xpath-engine" {
		t.Errorf("type alternative without an engine: %s, want xsd11-xpath-engine", got)
	}
	eng := &fakeEngine{}
	_, err := Config{Version: Version11, XPath: eng}.Compile(fstest.MapFS{"s.xsd": {Data: []byte(s)}}, "s.xsd")
	var se *SchemaError
	if !errors.As(err, &se) || len(se.Errors) != 1 || se.Errors[0].Code != "as-props-correct.2" {
		t.Fatalf("static error: %v, want one as-props-correct.2", err)
	}
	if len(eng.contexts) != 2 {
		t.Fatalf("compiled %d expressions, want 2", len(eng.contexts))
	}
	c0, c1 := eng.contexts[0], eng.contexts[1]
	if c0.Namespaces["p"] != "urn:p" || c0.Namespaces["xs"] != "http://www.w3.org/2001/XMLSchema" || !c0.Value ||
		c0.DefaultElementNamespace != "urn:t" || c1.DefaultElementNamespace != "" {
		t.Errorf("static contexts %+v, %+v", c0, c1)
	}
}

// fakeEngine kompiluje każde wyrażenie oprócz "bad" i zapisuje konteksty statyczne.
type fakeEngine struct{ contexts []xpath.StaticContext }

func (e *fakeEngine) Compile(src string, sc xpath.StaticContext) (xpath.Expr, error) {
	e.contexts = append(e.contexts, sc)
	if src == "bad" {
		return nil, errors.New("syntax error")
	}
	return nil, nil
}

func (*fakeEngine) NewTree(xpath.TreeOptions) xpath.Tree { return nil }

// TestConditionalInclusion sprawdza warunkowe włączanie (4.2.2): elementy z atrybutami vc:, które nie pasują do
// procesora 1.1, znikają z dokumentu schematu razem z potomkami, zanim powstaną składniki; złe wartości atrybutów
// to src-cip. W trybie 1.0 atrybuty vc: są zwykłymi obcymi atrybutami.
// REQ: VER-028
func TestConditionalInclusion(t *testing.T) {
	const vc = ` xmlns:vc="http://www.w3.org/2007/XMLSchema-versioning"`
	two := func(a1, a2 string) string {
		return `<xs:schema ` + xsdNS + vc + `>
			<xs:element name="r" type="xs:int" ` + a1 + `/>
			<xs:element name="r" type="xs:boolean" ` + a2 + `/></xs:schema>`
	}
	cases := []struct {
		name, schema, doc, want11 string
	}{
		{"minVersion keeps 1.1", two(`vc:minVersion="1.1"`, `vc:minVersion="3.2"`), "<r>5</r>", "ok"},
		{"minVersion drops 3.2", two(`vc:minVersion="3.2"`, `vc:minVersion="1.0"`), "<r>true</r>", "ok"},
		{"maxVersion is exclusive", two(`vc:maxVersion="1.1"`, `vc:maxVersion="1.10001"`), "<r>true</r>", "ok"},
		{"decimal forms", two(`vc:minVersion=" +01.100 "`, `vc:maxVersion="1.1"`), "<r>5</r>", "ok"},
		{"typeAvailable", two(`vc:typeAvailable="xs:dateTimeStamp xs:error"`, `vc:typeUnavailable="xs:int"`), "<r>x</r>", "cvc-datatype-valid.1.2.1"},
		{"typeAvailable missing type", two(`vc:typeAvailable="xs:precisionDecimal"`, `vc:typeUnavailable="xs:precisionDecimal"`), "<r>true</r>", "ok"},
		{"typeUnavailable empty list", two(`vc:typeUnavailable=""`, `vc:typeAvailable=""`), "<r>true</r>", "ok"},
		{"facetAvailable", two(`vc:facetAvailable="xs:explicitTimezone"`, `vc:facetUnavailable="xs:pattern xs:length"`), "<r>5</r>", "ok"},
		{"facetUnavailable assertion without engine", two(`vc:facetUnavailable="xs:assertion"`, `vc:facetAvailable="xs:assertion"`), "<r>true</r>", "ok"},
		{"descendants go too", `<xs:schema ` + xsdNS + vc + `><xs:element name="r"><xs:complexType vc:minVersion="2">
			<xs:attribute name="a" type="xs:bogus"/></xs:complexType></xs:element></xs:schema>`, "<r/>", "ok"},
		{"whole schema ignored", `<xs:schema ` + xsdNS + vc + ` vc:minVersion="2" elementFormDefault="bogus">
			<xs:element name="r"/></xs:schema>`, "", "ok"},
		{"bad decimal", two(`vc:minVersion="1.1.3"`, `vc:minVersion="3"`), "", "src-cip.1"},
		{"bad QName", two(`vc:typeAvailable="xs:int 23"`, `vc:minVersion="3"`), "", "src-cip.2"},
		{"unbound prefix", two(`vc:typeUnavailable="nope:t"`, `vc:minVersion="3"`), "", "src-cip.2"},
		{"other vc attribute", two(`vc:other="x"`, `vc:minVersion="3"`), "<r>5</r>", "ok"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
		})
	}
	// W trybie 1.0 nic nie znika: dwie deklaracje r to błąd schematu.
	if got := versionOutcome(t, Version10, two(`vc:minVersion="1.1"`, `vc:minVersion="3.2"`), ""); got == "ok" || strings.HasPrefix(got, "unsupported:") {
		t.Errorf("Version10: got %s, want a duplicate declaration error", got)
	}
}

// overrideOutcome kompiluje schemat z kilku dokumentów (pierwszy podany wprost) w trybie v i waliduje doc.
func overrideOutcome(t *testing.T, v Version, docs map[string]string, doc string) (string, *SchemaError) {
	t.Helper()
	fsys := fstest.MapFS{}
	for name, s := range docs {
		fsys[name] = &fstest.MapFile{Data: []byte(s)}
	}
	set, err := Config{Version: v}.Compile(fsys, "new.xsd")
	if err != nil {
		var se *SchemaError
		if errors.As(err, &se) && len(se.Errors) > 0 {
			return se.Errors[0].Code, se
		}
		t.Fatalf("compile: %v", err)
	}
	if doc == "" {
		return "ok", nil
	}
	errs, err := set.Validate(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(errs) > 0 {
		return errs[0].Code, nil
	}
	return "ok", nil
}

// TestOverride sprawdza xs:override (XSD 1.1, 4.2.5, F.2): składniki wskazanego dokumentu o rodzaju i nazwie
// dziecka override są zastąpione, także w dokumentach, które ten dokument włącza albo nadpisuje; dziecko bez
// odpowiednika jest pomijane; dokument bez przestrzeni przyjmuje przestrzeń nadpisującego (kameleon).
// REQ: VER-029
func TestOverride(t *testing.T) {
	const old = `<xs:schema ` + xsdNS + `>
		<xs:simpleType name="t"><xs:restriction base="xs:int"/></xs:simpleType>
		<xs:element name="r" type="t"/></xs:schema>`
	over := func(body string) string {
		return `<xs:schema ` + xsdNS + `><xs:override schemaLocation="old.xsd">` + body + `</xs:override></xs:schema>`
	}
	boolT := `<xs:simpleType name="t"><xs:restriction base="xs:boolean"/></xs:simpleType>`
	cases := []struct {
		name string
		docs map[string]string
		doc  string
		want string
	}{
		{"replaced type", map[string]string{"new.xsd": over(boolT), "old.xsd": old}, "<r>true</r>", "ok"},
		{"replaced type rejects old values", map[string]string{"new.xsd": over(boolT), "old.xsd": old}, "<r>5</r>", "cvc-datatype-valid.1.2.1"},
		{"empty override is include", map[string]string{"new.xsd": over(""), "old.xsd": old}, "<r>5</r>", "ok"},
		{"replaced element", map[string]string{"new.xsd": over(`<xs:element name="r" type="xs:date"/>`), "old.xsd": old}, "<r>2026-12-17</r>", "ok"},
		{"unmatched child is ignored", map[string]string{"new.xsd": over(`<xs:simpleType name="u"><xs:restriction base="xs:int"/></xs:simpleType>`) +
			"", "old.xsd": old}, "<r>5</r>", "ok"},
		{"unmatched child is not a component", map[string]string{"new.xsd": `<xs:schema ` + xsdNS + `><xs:override schemaLocation="old.xsd">
			<xs:element name="r" type="u"/><xs:simpleType name="u"><xs:restriction base="xs:int"/></xs:simpleType></xs:override></xs:schema>`, "old.xsd": old}, "", "src-resolve"},
		{"different kind does not match", map[string]string{"new.xsd": over(`<xs:complexType name="t"/>`), "old.xsd": old}, "<r>5</r>", "ok"},
		{"through include", map[string]string{"new.xsd": over(boolT), "old.xsd": `<xs:schema ` + xsdNS + `><xs:include schemaLocation="inc.xsd"/>
			<xs:element name="r" type="t"/></xs:schema>`, "inc.xsd": `<xs:schema ` + xsdNS + `><xs:simpleType name="t"><xs:restriction base="xs:int"/></xs:simpleType></xs:schema>`},
			"<r>true</r>", "ok"},
		{"nested override: outer wins", map[string]string{"new.xsd": over(boolT), "old.xsd": `<xs:schema ` + xsdNS + `><xs:override schemaLocation="inc.xsd">
			<xs:simpleType name="t"><xs:restriction base="xs:date"/></xs:simpleType></xs:override><xs:element name="r" type="t"/></xs:schema>`,
			"inc.xsd": `<xs:schema ` + xsdNS + `><xs:simpleType name="t"><xs:restriction base="xs:int"/></xs:simpleType></xs:schema>`},
			"<r>true</r>", "ok"},
		{"chameleon", map[string]string{"new.xsd": `<xs:schema ` + xsdNS + ` targetNamespace="urn:n" xmlns:n="urn:n"><xs:override schemaLocation="old.xsd">` +
			boolT + `</xs:override></xs:schema>`, "old.xsd": old}, `<r xmlns="urn:n">true</r>`, "ok"},
		{"namespace mismatch", map[string]string{"new.xsd": over(boolT), "old.xsd": `<xs:schema ` + xsdNS + ` targetNamespace="urn:o"/>`}, "", "src-override.2"},
		{"not a schema document", map[string]string{"new.xsd": over(boolT), "old.xsd": `<notschema/>`}, "", "src-override.1"},
		{"missing document is ignored", map[string]string{"new.xsd": over(boolT), "x.xsd": old}, "", "ok"},
		{"two different overrides conflict", map[string]string{"new.xsd": `<xs:schema ` + xsdNS + `>
			<xs:override schemaLocation="old.xsd">` + boolT + `</xs:override>
			<xs:override schemaLocation="old.xsd"><xs:simpleType name="t"><xs:restriction base="xs:date"/></xs:simpleType></xs:override></xs:schema>`,
			"old.xsd": old}, "", "sch-props-correct.2"},
		{"equivalent overrides do not conflict", map[string]string{"new.xsd": `<xs:schema ` + xsdNS + `><xs:include schemaLocation="b.xsd"/>
			<xs:override schemaLocation="old.xsd">` + boolT + `</xs:override></xs:schema>`,
			"b.xsd":   `<xs:schema ` + xsdNS + `><xs:override schemaLocation="old.xsd">` + boolT + `</xs:override></xs:schema>`,
			"old.xsd": old}, "<r>true</r>", "ok"},
		{"overridden and plain conflict", map[string]string{"new.xsd": `<xs:schema ` + xsdNS + `><xs:include schemaLocation="old.xsd"/>
			<xs:override schemaLocation="old.xsd">` + boolT + `</xs:override></xs:schema>`, "old.xsd": old}, "", "sch-props-correct.2"},
		{"cycle terminates", map[string]string{"new.xsd": `<xs:schema ` + xsdNS + `><xs:override schemaLocation="old.xsd">` + boolT + `</xs:override>
			<xs:element name="s" type="xs:int"/></xs:schema>`,
			"old.xsd": `<xs:schema ` + xsdNS + `><xs:include schemaLocation="new.xsd"/>
			<xs:simpleType name="t"><xs:restriction base="xs:int"/></xs:simpleType><xs:element name="r" type="t"/></xs:schema>`},
			"<r>true</r>", "ok"},
		{"import of the overriding document", map[string]string{"new.xsd": `<xs:schema ` + xsdNS + ` xmlns:i="urn:i">
			<xs:import namespace="urn:i" schemaLocation="imp.xsd"/>
			<xs:override schemaLocation="old.xsd"><xs:simpleType name="t"><xs:restriction base="i:b"/></xs:simpleType></xs:override></xs:schema>`,
			"imp.xsd": `<xs:schema ` + xsdNS + ` targetNamespace="urn:i"><xs:simpleType name="b"><xs:restriction base="xs:boolean"/></xs:simpleType></xs:schema>`,
			"old.xsd": old}, "<r>true</r>", "ok"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, _ := overrideOutcome(t, Version11, c.docs, c.doc); got != c.want {
				t.Errorf("Version11: got %s, want %s", got, c.want)
			}
		})
	}
	// Błąd w kopii wskazuje miejsce w dokumencie z override.
	_, se := overrideOutcome(t, Version11, map[string]string{"new.xsd": over(`<xs:simpleType name="t"><xs:restriction base="nope"/></xs:simpleType>`),
		"old.xsd": old}, "")
	if se == nil || se.Errors[0].Document != "new.xsd" {
		t.Errorf("error in an override copy: got %+v, want a position in new.xsd", se)
	}
	// W trybie 1.0 xs:override jest nieznanym elementem schematu.
	if got, _ := overrideOutcome(t, Version10, map[string]string{"new.xsd": over(boolT), "old.xsd": old}, ""); got == "ok" {
		t.Errorf("Version10: got ok, want a schema error")
	}
}

// TestSemanticRestriction sprawdza restrykcję treści elementowej według XSD 1.1 (3.4.6.4): każdy ciąg dzieci
// poprawny względem restrykcji jest poprawny względem bazy, a wiązanie bazy obejmuje wiązanie restrykcji. Tryb 1.0
// zostaje przy regułach cząstek.
// REQ: VER-030
func TestSemanticRestriction(t *testing.T) {
	restr := func(base, r string) string {
		return `<xs:schema ` + xsdNS + `><xs:complexType name="b">` + base + `</xs:complexType>
			<xs:complexType name="r"><xs:complexContent><xs:restriction base="b">` + r + `</xs:restriction></xs:complexContent></xs:complexType>
			<xs:element name="g" type="xs:int"/></xs:schema>`
	}
	const bad = "derivation-ok-restriction.5.4.2"
	cases := []struct {
		name, schema, want11, want10 string
	}{
		{"all to sequence (particlesK006)", restr(`<xs:all minOccurs="0"><xs:element name="a0" minOccurs="0"/><xs:element name="a1"/><xs:element name="a2" minOccurs="0"/></xs:all>`,
			`<xs:sequence><xs:element name="a1" minOccurs="0"/></xs:sequence>`), "ok", bad},
		{"choice reordered", restr(`<xs:choice maxOccurs="unbounded"><xs:element name="a"/><xs:element name="b"/></xs:choice>`,
			`<xs:sequence><xs:element name="b"/><xs:element name="a"/></xs:sequence>`), "ok", "ok"},
		{"sequence not a subset", restr(`<xs:sequence><xs:element name="a"/><xs:element name="b" minOccurs="0"/></xs:sequence>`,
			`<xs:sequence><xs:element name="b"/></xs:sequence>`), bad, bad},
		{"missing required element", restr(`<xs:sequence><xs:element name="a"/></xs:sequence>`,
			`<xs:sequence><xs:element name="a" minOccurs="0"/></xs:sequence>`), bad, bad},
		{"element for a strict wildcard", restr(`<xs:sequence><xs:any processContents="strict"/></xs:sequence>`,
			`<xs:sequence><xs:element name="x"/></xs:sequence>`), "ok", "ok"},
		{"lax for strict", restr(`<xs:sequence><xs:any processContents="strict"/></xs:sequence>`,
			`<xs:sequence><xs:any processContents="lax"/></xs:sequence>`), bad, bad},
		{"wildcard for an element", restr(`<xs:sequence><xs:element name="x" type="xs:int"/></xs:sequence>`,
			`<xs:sequence><xs:any namespace="##local" notQName="g"/></xs:sequence>`), bad, "unsupported:other"},
		{"type not a restriction", restr(`<xs:sequence><xs:element name="x" type="xs:int"/></xs:sequence>`,
			`<xs:sequence><xs:element name="x" type="xs:string"/></xs:sequence>`), bad, bad},
		{"nillable widened", restr(`<xs:sequence><xs:element name="x"/></xs:sequence>`,
			`<xs:sequence><xs:element name="x" nillable="true"/></xs:sequence>`), bad, bad},
		// Wiązanie symbolu lax to deklaracja globalna g (xs:int); lokalne g typu xs:string jej nie podlega.
		{"local element against the global binding of a lax wildcard", restr(`<xs:sequence><xs:any processContents="lax" namespace="##local"/></xs:sequence>`,
			`<xs:sequence><xs:element name="g" type="xs:string"/></xs:sequence>`), bad, "ok"},
		{"global element through a lax wildcard", restr(`<xs:sequence><xs:any processContents="lax" namespace="##local"/></xs:sequence>`,
			`<xs:sequence><xs:element ref="g"/></xs:sequence>`), "ok", "ok"},
		{"unbounded all counts (all237)", restr(`<xs:all><xs:any namespace="urn:a urn:b" minOccurs="5" maxOccurs="unbounded"/><xs:any namespace="urn:c" minOccurs="0" maxOccurs="2"/></xs:all>`,
			`<xs:all><xs:any namespace="urn:a" minOccurs="3" maxOccurs="unbounded"/><xs:any namespace="urn:b" minOccurs="2" maxOccurs="2"/><xs:any namespace="urn:c" minOccurs="2" maxOccurs="2"/></xs:all>`), "ok", "unsupported:other"},
		{"open content wider than the base", restr(`<xs:openContent><xs:any namespace="urn:a"/></xs:openContent><xs:sequence><xs:element name="x" minOccurs="0"/></xs:sequence>`,
			`<xs:openContent><xs:any namespace="##any"/></xs:openContent><xs:sequence><xs:element name="x" minOccurs="0"/></xs:sequence>`), bad, "unsupported:other"},
		{"open content without a particle (complex018)", restr(`<xs:openContent><xs:any/></xs:openContent><xs:sequence><xs:element name="x" minOccurs="0"/></xs:sequence>`,
			`<xs:openContent><xs:any namespace="##other"/></xs:openContent>`), "sfs-content", "unsupported:other"},
		// Licznik z dużym maxOccurs przekracza limit stanów: rozstrzygają reguły cząstek z XSD 1.0.
		{"large counter falls back", restr(`<xs:sequence><xs:element name="a" maxOccurs="100000"/></xs:sequence>`,
			`<xs:sequence><xs:element name="a" minOccurs="2" maxOccurs="100000"/></xs:sequence>`), "ok", "ok"},
		{"large counter falls back, invalid", restr(`<xs:sequence><xs:element name="a" minOccurs="2" maxOccurs="100000"/></xs:sequence>`,
			`<xs:sequence><xs:element name="a" maxOccurs="100000"/></xs:sequence>`), bad, bad},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version11, c.schema, ""); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
			if strings.HasPrefix(c.want10, "unsupported:") {
				return // konstrukcja tylko z XSD 1.1
			}
			if got := versionOutcome(t, Version10, c.schema, ""); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
		})
	}
}

// TestLocallyDeclaredType sprawdza punkt 5 Element Locally Valid (Complex Type) w XSD 1.1 (3.4.4.2): typ dziecka
// albo atrybutu z symbolu wieloznacznego musi dać się podstawić za ·locally declared type· tej nazwy.
// REQ: VER-031
func TestLocallyDeclaredType(t *testing.T) {
	const schema = `<xs:schema ` + xsdNS + ` xmlns:a="urn:a" targetNamespace="urn:a">
		<xs:complexType name="base"><xs:sequence><xs:element name="e" type="xs:decimal" minOccurs="0" form="qualified"/>
			<xs:any namespace="##targetNamespace" processContents="strict" minOccurs="0" maxOccurs="unbounded"/></xs:sequence>
			<xs:attribute name="at" type="xs:decimal" form="qualified"/><xs:anyAttribute namespace="##targetNamespace" processContents="lax"/></xs:complexType>
		<xs:complexType name="ext"><xs:complexContent><xs:extension base="a:base"/></xs:complexContent></xs:complexType>
		<xs:complexType name="noat"><xs:complexContent><xs:restriction base="a:base"><xs:sequence><xs:element name="e" type="xs:decimal" minOccurs="0" form="qualified"/>
			<xs:any namespace="##targetNamespace" processContents="strict" minOccurs="0" maxOccurs="unbounded"/></xs:sequence>
			<xs:attribute name="at" use="prohibited" form="qualified"/><xs:anyAttribute namespace="##targetNamespace" processContents="lax"/></xs:restriction></xs:complexContent></xs:complexType>
		<xs:element name="doc" type="a:base"/><xs:element name="sub" type="a:ext"/><xs:element name="r" type="a:noat"/>
		<xs:element name="e" type="xs:string"/><xs:element name="i" type="xs:int"/><xs:element name="f" type="xs:string"/>
		<xs:attribute name="at" type="xs:string"/>
		</xs:schema>`
	cases := []struct {
		name, doc, want11 string
	}{
		{"declared type", `<a:doc xmlns:a="urn:a"><a:e>1.5</a:e></a:doc>`, "ok"},
		{"other names through the wildcard", `<a:doc xmlns:a="urn:a"><a:f>x</a:f><a:i>2</a:i></a:doc>`, "ok"},
		{"wildcard child with another type (wild061)", `<a:doc xmlns:a="urn:a"><a:e>1</a:e><a:e>2</a:e></a:doc>`, "cvc-complex-type.5"},
		{"xsi:type checked first against the global declaration", `<a:doc xmlns:a="urn:a" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xs="http://www.w3.org/2001/XMLSchema"><a:e>1</a:e><a:e xsi:type="xs:int">2</a:e></a:doc>`, "cvc-elt.4.3"},
		{"inherited through the base", `<a:sub xmlns:a="urn:a"><a:e>1</a:e><a:e>2</a:e></a:sub>`, "cvc-complex-type.5"},
		{"declared attribute", `<a:doc xmlns:a="urn:a" a:at="1.5"/>`, "ok"},
		{"wildcard attribute with another type", `<a:r xmlns:a="urn:a" a:at="x"/>`, "cvc-complex-type.5"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version11, schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
		})
	}
}

// TestUnionDerivation11 sprawdza Type Derivation OK (Simple) 2.2.4 w XSD 1.1 (część 1, 3.16.6.3): składowa unii
// jest z niej „wyprowadzona” tylko wtedy, gdy unia i unie pośrednie nie mają faset. W 1.0 wystarczy członkostwo.
// REQ: VER-032
func TestUnionDerivation11(t *testing.T) {
	const schema = `<xs:schema ` + xsdNS + `>
		<xs:simpleType name="u"><xs:union memberTypes="xs:int xs:date"/></xs:simpleType>
		<xs:simpleType name="ur"><xs:restriction base="u"><xs:pattern value="[0-9]+"/></xs:restriction></xs:simpleType>
		<xs:simpleType name="uu"><xs:union memberTypes="u xs:boolean"/></xs:simpleType>
		<xs:simpleType name="uur"><xs:union memberTypes="ur xs:boolean"/></xs:simpleType>
		<xs:element name="a" type="u"/><xs:element name="b" type="ur"/><xs:element name="c" type="uu"/><xs:element name="d" type="uur"/>
		</xs:schema>`
	const xsi = ` xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xs="http://www.w3.org/2001/XMLSchema" xsi:type="xs:int"`
	cases := []struct{ name, doc, want11, want10 string }{
		{"member of a plain union", `<a` + xsi + `>1</a>`, "ok", "ok"},
		{"member of a restricted union", `<b` + xsi + `>1</b>`, "cvc-elt.4.3", "ok"},
		{"member of a nested union", `<c` + xsi + `>1</c>`, "ok", "ok"},
		{"member through a restricted union", `<d` + xsi + `>1</d>`, "cvc-elt.4.3", "ok"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version11, schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
			if got := versionOutcome(t, Version10, schema, c.doc); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
		})
	}
}

// TestNotationListUnion11 sprawdza, że w XSD 1.1 NOTATION bez wyliczenia nie może być typem elementów listy ani
// składową unii użytej przez deklarację (część 2, 3.3.19).
// REQ: VER-033
func TestNotationListUnion11(t *testing.T) {
	schema := func(st string) string {
		return `<xs:schema ` + xsdNS + `><xs:notation name="jpeg" public="image/jpeg"/>` + st + `<xs:attribute name="a" type="t"/></xs:schema>`
	}
	cases := []struct{ name, schema, want11, want10 string }{
		{"list of NOTATION", schema(`<xs:simpleType name="t"><xs:list itemType="xs:NOTATION"/></xs:simpleType>`), "enumeration-required-notation", "ok"},
		{"union with NOTATION", schema(`<xs:simpleType name="t"><xs:union memberTypes="xs:QName xs:NOTATION"/></xs:simpleType>`), "enumeration-required-notation", "ok"},
		{"list of an enumerated NOTATION", schema(`<xs:simpleType name="t"><xs:list><xs:simpleType><xs:restriction base="xs:NOTATION"><xs:enumeration value="jpeg"/></xs:restriction></xs:simpleType></xs:list></xs:simpleType>`), "ok", "ok"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version11, c.schema, ""); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
			if got := versionOutcome(t, Version10, c.schema, ""); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
		})
	}
}

// TestRules11Step4 sprawdza reguły z etapu 11.6, krok 4: unia z fasetami jako składowa unii, lista o jednym
// elemencie w kluczu, deklaracje abstrakcyjne w grupie podstawienia i wymagane użycie atrybutu xsi.
// REQ: VER-032, VER-034, VER-035, VAL-008
func TestRules11Step4(t *testing.T) {
	cases := []struct{ name, schema, doc, want11, want10 string }{
		{"faceted union inside a union", `<xs:schema ` + xsdNS + `>
			<xs:simpleType name="u1"><xs:union memberTypes="xs:string"/></xs:simpleType>
			<xs:simpleType name="u2"><xs:restriction base="u1"><xs:pattern value="[0-9][0-9]"/></xs:restriction></xs:simpleType>
			<xs:simpleType name="u3"><xs:union memberTypes="u2"/></xs:simpleType><xs:element name="r" type="u3"/></xs:schema>`,
			`<r>122</r>`, "cvc-datatype-valid.1.2.3", "ok"},
		{"singleton list equals its item", `<xs:schema ` + xsdNS + `><xs:element name="d"><xs:complexType><xs:sequence>
			<xs:element name="p" maxOccurs="unbounded"><xs:complexType><xs:attribute name="k" type="xs:Name"/><xs:attribute name="r" type="l"/></xs:complexType></xs:element>
			</xs:sequence></xs:complexType><xs:key name="k"><xs:selector xpath="p"/><xs:field xpath="@k"/></xs:key>
			<xs:keyref name="r" refer="k"><xs:selector xpath="p"/><xs:field xpath="@r"/></xs:keyref></xs:element>
			<xs:simpleType name="l"><xs:list itemType="xs:Name"/></xs:simpleType></xs:schema>`,
			`<d><p k="a"/><p k="b" r="a"/></d>`, "ok", "cvc-identity-constraint.4.3"},
		{"abstract member competes (sg-abstract-upa)", `<xs:schema ` + xsdNS + `><xs:element name="e" type="xs:string"/>
			<xs:element name="e1" substitutionGroup="e" abstract="true"/>
			<xs:complexType name="T"><xs:choice><xs:element ref="e"/><xs:element name="e1" type="xs:string"/></xs:choice></xs:complexType></xs:schema>`,
			"", "cos-nonambig", "ok"},
		{"abstract head matches and is rejected", `<xs:schema ` + xsdNS + `><xs:element name="h" type="xs:string" abstract="true"/>
			<xs:element name="m" substitutionGroup="h"/><xs:element name="r"><xs:complexType><xs:sequence><xs:element ref="h"/></xs:sequence></xs:complexType></xs:element></xs:schema>`,
			`<r><h>x</h></r>`, "cvc-elt.2", "cvc-complex-type.2.4"},
		{"required xsi:type use", `<xs:schema ` + xsdNS + ` xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
			<xs:import namespace="http://www.w3.org/2001/XMLSchema-instance"/>
			<xs:complexType name="B"><xs:sequence/><xs:attribute ref="xsi:type" use="required"/></xs:complexType><xs:element name="r" type="B"/></xs:schema>`,
			`<r xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:type="B"/>`, "ok", "ok"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
			if got := versionOutcome(t, Version10, c.schema, c.doc); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
		})
	}
}

// TestRules11Step5 sprawdza reguły z etapu 11.6, krok 5: src-ct.5, ##defined bez wbudowanych atrybutów xml:,
// ograniczenia tożsamości przy treści pominiętej i EDC z symbolem wieloznacznym.
// REQ: VER-036, VER-037, VER-038, VER-039
func TestRules11Step5(t *testing.T) {
	cases := []struct{ name, schema, doc, want11, want10 string }{
		{"mixed differs (complex002)", `<xs:schema ` + xsdNS + `><xs:complexType name="b" mixed="true"><xs:sequence/></xs:complexType>
			<xs:complexType name="t" mixed="true"><xs:complexContent mixed="false"><xs:extension base="xs:anyType"/></xs:complexContent></xs:complexType></xs:schema>`,
			"", "src-ct.5", "ok"},
		{"mixed agrees", `<xs:schema ` + xsdNS + `><xs:complexType name="t" mixed="true"><xs:complexContent mixed="1"><xs:extension base="xs:anyType"/></xs:complexContent></xs:complexType></xs:schema>`,
			"", "ok", "ok"},
		{"##defined and xml:lang (wild054)", `<xs:schema ` + xsdNS + `><xs:element name="z"><xs:complexType><xs:sequence/>
			<xs:anyAttribute notQName="##defined" processContents="skip"/></xs:complexType></xs:element><xs:attribute name="d" type="xs:date"/></xs:schema>`,
			`<z xml:lang="de"/>`, "ok", "unsupported:other"},
		{"##defined excludes a declared attribute", `<xs:schema ` + xsdNS + `><xs:element name="z"><xs:complexType><xs:sequence/>
			<xs:anyAttribute notQName="##defined" processContents="skip"/></xs:complexType></xs:element><xs:attribute name="d" type="xs:date"/></xs:schema>`,
			`<z d="x"/>`, "cvc-complex-type.3.2.2", "unsupported:other"},
		{"key ignores skipped content (wild101)", `<xs:schema ` + xsdNS + `><xs:element name="d"><xs:complexType><xs:choice maxOccurs="unbounded">
			<xs:element ref="n"/><xs:element name="w"><xs:complexType><xs:sequence><xs:any processContents="skip" minOccurs="0" maxOccurs="unbounded"/></xs:sequence></xs:complexType></xs:element>
			</xs:choice></xs:complexType><xs:key name="k"><xs:selector xpath=".//n"/><xs:field xpath="@id"/></xs:key></xs:element>
			<xs:element name="n"><xs:complexType><xs:attribute name="id" type="xs:string"/></xs:complexType></xs:element></xs:schema>`,
			`<d><n id="a"/><w><n/></w></d>`, "ok", "cvc-identity-constraint.4.2.1"},
		{"wildcard matches a global with another type table (wild079)", `<xs:schema ` + xsdNS + `><xs:complexType name="z"><xs:sequence>
			<xs:element name="a"/><xs:any namespace="##local" processContents="lax"/></xs:sequence></xs:complexType>
			<xs:element name="a"><xs:alternative type="xs:integer"/></xs:element></xs:schema>`,
			"", "cos-element-consistent", "unsupported:other"},
		{"skip wildcard does not count", `<xs:schema ` + xsdNS + `><xs:complexType name="z"><xs:sequence>
			<xs:element name="a"/><xs:any namespace="##local" processContents="skip"/></xs:sequence></xs:complexType>
			<xs:element name="a"><xs:alternative type="xs:integer"/></xs:element></xs:schema>`,
			"", "ok", "unsupported:other"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := versionOutcome(t, Version11, c.schema, c.doc); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
			if strings.HasPrefix(c.want10, "unsupported:") {
				return
			}
			if got := versionOutcome(t, Version10, c.schema, c.doc); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
		})
	}
}

// TestRedefineGroup11 sprawdza src-redefine.6.2.2 w trybie 1.1: grupa po redefinicji przyjmuje podzbiór ciągów
// elementów oryginału (relacja na językach), a nie restrykcję według reguł cząstek z XSD 1.0 (schL5).
// REQ: VER-040
func TestRedefineGroup11(t *testing.T) {
	const old = `<xs:schema ` + xsdNS + `><xs:group name="g"><xs:all>
		<xs:element name="a" type="xs:string"/><xs:element name="b" type="xs:string"/><xs:element name="c" type="xs:string"/>
		</xs:all></xs:group></xs:schema>`
	cases := []struct{ name, group, want11, want10 string }{
		{"all in another order (schL5)", `<xs:all><xs:element name="c" type="xs:string"/><xs:element name="a" type="xs:string"/>
			<xs:element name="b" type="xs:string"/></xs:all>`, "ok", "src-redefine.6.2.2"},
		{"sequence of the same elements", `<xs:sequence><xs:element name="b" type="xs:string"/><xs:element name="a" type="xs:string"/>
			<xs:element name="c" type="xs:string"/></xs:sequence>`, "ok", "ok"},
		{"missing required element", `<xs:all><xs:element name="a" type="xs:string"/><xs:element name="b" type="xs:string"/></xs:all>`,
			"src-redefine.6.2.2", "src-redefine.6.2.2"},
		{"new element", `<xs:all><xs:element name="a" type="xs:string"/><xs:element name="b" type="xs:string"/>
			<xs:element name="c" type="xs:string"/><xs:element name="d" type="xs:string" minOccurs="0"/></xs:all>`,
			"src-redefine.6.2.2", "src-redefine.6.2.2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			docs := map[string]string{
				"old.xsd": old,
				"new.xsd": `<xs:schema ` + xsdNS + `><xs:redefine schemaLocation="old.xsd"><xs:group name="g">` + c.group +
					`</xs:group></xs:redefine></xs:schema>`,
			}
			if got, _ := overrideOutcome(t, Version11, docs, ""); got != c.want11 {
				t.Errorf("Version11: got %s, want %s", got, c.want11)
			}
			if got, _ := overrideOutcome(t, Version10, docs, ""); got != c.want10 {
				t.Errorf("Version10: got %s, want %s", got, c.want10)
			}
		})
	}
}

// TestOverrideCycleUnnamed sprawdza, że cykl include–override z dzieckiem override bez nazwy (schemat błędny)
// kończy się od razu błędem, a nie wykładniczym wzrostem przekształconych dokumentów (fuzzing FuzzCompileV11
// i FuzzValidateV11 na pgx2, 2026-12-17: ponad 10 s na wejście).
// REQ: VER-029
func TestOverrideCycleUnnamed(t *testing.T) {
	ov := `<xs:override schemaLocation="old.xsd"><xs:simpleType><xs:restriction base="xs:boolean"/></xs:simpleType></xs:override>`
	docs := map[string]string{
		"old.xsd": `<xs:schema ` + xsdNS + `><xs:include schemaLocation="new.xsd"/></xs:schema>`,
		"new.xsd": `<xs:schema ` + xsdNS + `>` + ov + ov + ov + ov + `</xs:schema>`,
	}
	start := time.Now()
	got, se := overrideOutcome(t, Version11, docs, "")
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("compile took %v", d)
	}
	if got != "sfs-attribute-required" {
		t.Errorf("got %s, want sfs-attribute-required", got)
	}
	if se != nil && len(se.Errors) > 4 {
		t.Errorf("%d errors, want one per nameless simpleType: %v", len(se.Errors), se)
	}
}
