package xsd11_test

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goxsdgo/xsd"
	"github.com/polestorm/goxsdgo/xsd11"
)

// TestTypeAlternatives: tabela typów wybiera typ przed xsi:type (3.3.4.1, 3.12.4): testy po kolei na drzewie
// z elementem i atrybutami (także dziedziczonymi, 3.3.5.6), błąd dynamiczny to fałsz, bez trafienia typ
// domyślny; xs:error czyni element błędnym; xsi:type musi zastępować typ wybrany.
// REQ: VER-026
func TestTypeAlternatives(t *testing.T) {
	set := compile(t, `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:complexType name="base"><xs:simpleContent><xs:extension base="xs:string">
		<xs:attribute name="kind" type="xs:string"/></xs:extension></xs:simpleContent></xs:complexType>
	<xs:complexType name="int"><xs:simpleContent><xs:restriction base="base"><xs:pattern value="[0-9]+"/></xs:restriction></xs:simpleContent></xs:complexType>
	<xs:complexType name="word"><xs:simpleContent><xs:restriction base="base"><xs:pattern value="[a-z]+"/></xs:restriction></xs:simpleContent></xs:complexType>
	<xs:element name="v" type="base">
		<xs:alternative test="@kind = 'int'" type="int"/>
		<xs:alternative test="xs:integer(@kind) gt 0" type="word"/>
		<xs:alternative test="@kind = 'bad'" type="xs:error"/>
	</xs:element>
	<xs:element name="r"><xs:complexType><xs:sequence><xs:element name="w" maxOccurs="unbounded">
		<xs:alternative test="@lang = 'pl'" type="xs:integer"/><xs:alternative type="xs:string"/></xs:element></xs:sequence>
		<xs:attribute name="lang" type="xs:string" inheritable="true"/></xs:complexType></xs:element>
	<xs:element name="z"><xs:complexType><xs:attribute name="no" type="xs:error"/></xs:complexType></xs:element>
	</xs:schema>`)
	for _, c := range []struct{ doc, want string }{
		{`<v kind="int">12</v>`, ""},
		{`<v kind="int">ab</v>`, "cvc-pattern-valid"},
		{`<v kind="5">ab</v>`, ""},               // druga alternatywa
		{`<v kind="x">ab1</v>`, ""},              // xs:integer("x") to błąd dynamiczny: fałsz; typ domyślny base
		{`<v kind="bad">x</v>`, "xs-error-type"}, // xs:error
		{`<v kind="int" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:type="word">ab</v>`, "cvc-elt.4.3 cvc-pattern-valid"}, // word nie zastępuje int, obowiązuje int
		{`<r lang="pl"><w>1</w><w>x</w></r>`, "cvc-datatype-valid.1.2.1"},                                                               // lang dziedziczone
		{`<r lang="en"><w>x</w></r>`, ""},
		{`<z/>`, ""},
		{`<z no=""/>`, "xs-error-type"},
		{`<r lang="en"><w lang="pl">x</w></r>`, "cvc-type.3.1.1 cvc-datatype-valid.1.2.1"}, // własny atrybut wygrywa; typ prosty nie ma atrybutów
	} {
		if got := codes(t, set, c.doc); got != c.want {
			t.Errorf("%s: %q, want %q", c.doc, got, c.want)
		}
	}
}

// TestTypeAlternativeSchema: błędy schematu z alternatywami typów: src-ta (dokładnie jeden typ), src-element.5
// (test przy każdej alternatywie oprócz ostatniej), ta-props-correct.2 (błędny test), e-props-correct.7 (typ
// alternatywy nie zastępuje typu deklaracji), cos-element-consistent i restrykcja cząstek z tabelami typów,
// które nie są równoważne (3.8.6.3, 3.9.6.4); xs:error jest dozwolony zawsze.
// REQ: VER-027
func TestTypeAlternativeSchema(t *testing.T) {
	const head = `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">`
	for _, c := range []struct{ name, body, want string }{
		{"ok", `<xs:element name="e" type="xs:decimal"><xs:alternative test="@a" type="xs:integer"/>
			<xs:alternative test="@b" type="xs:error"/><xs:alternative type="xs:decimal"/></xs:element>`, ""},
		{"no type", `<xs:element name="e"><xs:alternative test="@a"/></xs:element>`, "src-ta"},
		{"two types", `<xs:element name="e"><xs:alternative test="@a" type="xs:int"><xs:simpleType>
			<xs:restriction base="xs:int"/></xs:simpleType></xs:alternative></xs:element>`, "src-ta"},
		{"default not last", `<xs:element name="e"><xs:alternative type="xs:int"/><xs:alternative test="@a" type="xs:int"/></xs:element>`, "src-element.5"},
		{"bad test", `<xs:element name="e"><xs:alternative test="@a = " type="xs:int"/></xs:element>`, "ta-props-correct.2"},
		{"not substitutable", `<xs:element name="e" type="xs:integer"><xs:alternative test="@a" type="xs:string"/></xs:element>`, "e-props-correct.7"},
		{"blocked", `<xs:element name="e" type="xs:decimal" block="restriction"><xs:alternative test="@a" type="xs:integer"/></xs:element>`, "e-props-correct.7"},
		{"edc", `<xs:complexType name="t"><xs:sequence><xs:element name="a" type="xs:decimal"><xs:alternative test="@x" type="xs:int"/></xs:element>
			<xs:element name="a" type="xs:decimal"/></xs:sequence></xs:complexType>`, "cos-element-consistent"},
		{"edc same", `<xs:complexType name="t"><xs:sequence><xs:element name="a" type="xs:decimal"><xs:alternative test="@x" type="xs:int"/></xs:element>
			<xs:element name="a" type="xs:decimal"><xs:alternative test="@x" type="xs:int"/></xs:element></xs:sequence></xs:complexType>`, ""},
		{"restriction", `<xs:complexType name="b"><xs:sequence><xs:element name="a" type="xs:decimal"><xs:alternative test="@x" type="xs:int"/></xs:element>
			</xs:sequence></xs:complexType><xs:complexType name="r"><xs:complexContent><xs:restriction base="b"><xs:sequence>
			<xs:element name="a" type="xs:decimal"/></xs:sequence></xs:restriction></xs:complexContent></xs:complexType>`, "derivation-ok-restriction.5.4.2"},
	} {
		cfg := xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath()}
		_, err := cfg.Compile(fstest.MapFS{"s.xsd": {Data: []byte(head + c.body + `</xs:schema>`)}}, "s.xsd")
		var got []string
		var se *xsd.SchemaError
		if errors.As(err, &se) {
			for _, e := range se.Errors {
				got = append(got, e.Code)
			}
		} else if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("%s: %q, want %q", c.name, g, c.want)
		}
	}
}

// TestBaseURI: fn:base-uri w testach alternatyw i w asercjach widzi nazwę dokumentu z ValidateDocument,
// rozwiniętą przez xml:base przodków i samego elementu (XML Base, 4.2).
// REQ: VER-026
func TestBaseURI(t *testing.T) {
	set := compile(t, `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:element name="r"><xs:complexType><xs:sequence><xs:element name="w" maxOccurs="unbounded">
		<xs:alternative test="base-uri(.) = @want" type="xs:anyType"/><xs:alternative type="xs:error"/></xs:element>
	</xs:sequence><xs:anyAttribute processContents="lax"/>
	<xs:assert test="base-uri(.) = 'dir/doc.xml' or @xml:base"/></xs:complexType></xs:element></xs:schema>`)
	for _, c := range []struct{ name, doc, want string }{
		{"dir/doc.xml", `<r><w want="dir/doc.xml"/></r>`, ""},
		{"dir/doc.xml", `<r><w want="dir/other.xml"/></r>`, "xs-error-type"},
		{"dir/doc.xml", `<r xmlns:xml="http://www.w3.org/XML/1998/namespace" xml:base="sub/"><w want="dir/sub/x.xml" xml:base="x.xml"/></r>`, ""},
		{"dir/doc.xml", `<r xml:base="http://example.org/a/"><w want="http://example.org/a/"/></r>`, ""},
		{"other.xml", `<r><w want="other.xml"/></r>`, "cvc-assertion"},
	} {
		errs, err := set.ValidateDocument(strings.NewReader(c.doc), c.name)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, e := range errs {
			got = append(got, e.Code)
		}
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("%s %s: %q, want %q", c.name, c.doc, g, c.want)
		}
	}
}
