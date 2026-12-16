package xsd11_test

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goxsdgo/xsd"
	"github.com/polestorm/goxsdgo/xsd11"
)

// BenchmarkCost11 powtarza pomiar kosztu z ADR 0016 („Pomiar 2026-12-15”): dokument syntetyczny ze 100 000
// elementów item, każdy z trzema atrybutami i trzema dziećmi x (400 001 elementów), walidowany według czterech
// schematów: bez konstrukcji 1.1, z alternatywą na item, z asercją na typie item i z obiema. Polecenie:
// go -C xsd11 test -run '^$' -bench BenchmarkCost11 -benchtime 1x -count 7 .
func BenchmarkCost11(b *testing.B) {
	doc := costDocument()
	for _, c := range []struct{ name, alt, assert string }{
		{"plain", "", ""},
		{"alternative", `<xs:alternative test="@c = 'odd'" type="itemType"/>`, ""},
		{"assert", "", `<xs:assert test="@a lt @b and count(x) le 10 and sum(x) ge 0"/>`},
		{"both", `<xs:alternative test="@c = 'odd'" type="itemType"/>`, `<xs:assert test="@a lt @b and count(x) le 10 and sum(x) ge 0"/>`},
	} {
		schema := `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
	<xs:element name="r"><xs:complexType><xs:sequence>
		<xs:element name="item" type="itemType" maxOccurs="unbounded">` + c.alt + `</xs:element>
	</xs:sequence></xs:complexType></xs:element>
	<xs:complexType name="itemType"><xs:sequence><xs:element name="x" type="xs:int" maxOccurs="10"/></xs:sequence>
		<xs:attribute name="a" type="xs:int"/><xs:attribute name="b" type="xs:int"/><xs:attribute name="c" type="xs:string"/>` +
			c.assert + `</xs:complexType></xs:schema>`
		cfg := xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath()}
		set, err := cfg.Compile(fstest.MapFS{"s.xsd": {Data: []byte(schema)}}, "s.xsd")
		if err != nil {
			b.Fatal(err)
		}
		b.Run(c.name, func(b *testing.B) {
			b.SetBytes(int64(len(doc)))
			for b.Loop() {
				errs, err := set.Validate(bytes.NewReader(doc))
				if err != nil || len(errs) > 0 {
					b.Fatalf("%v %v", errs, err)
				}
			}
		})
	}
}

var costDoc = sync.OnceValue(func() []byte {
	var buf bytes.Buffer
	buf.WriteString("<r>\n")
	for i := range 100000 {
		parity := "even"
		if i%2 == 1 {
			parity = "odd"
		}
		fmt.Fprintf(&buf, "  <item a=\"%d\" b=\"%d\" c=\"%s\"><x>%d</x><x>%d</x><x>%d</x></item>\n", i, i+1, parity, i%1000, i%997, i%991)
	}
	buf.WriteString("</r>\n")
	return buf.Bytes()
})

func costDocument() []byte { return costDoc() }
