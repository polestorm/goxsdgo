package xsd11_test

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goxsdgo/xsd"
	"github.com/polestorm/goxsdgo/xsd11"
)

// TestXPathExprLinks: an expression with more links of chains (operators, path steps, predicates, calls) than
// goxpath3go compiles (MaxExprLinks, 100,000) is a static error of the schema, reported with the code of the
// construct, not a panic or a long compilation; an expression below the limit compiles.
// REQ: VER-042
func TestXPathExprLinks(t *testing.T) {
	expr := func(links int) string { return "1" + strings.Repeat(" + 1", links) + " gt 0" }
	for _, c := range []struct {
		name, body, want string
	}{
		{"assert below", `<xs:complexType name="t"><xs:assert test="` + expr(10_000) + `"/></xs:complexType>`, ""},
		{"assert over", `<xs:complexType name="t"><xs:assert test="` + expr(100_001) + `"/></xs:complexType>`, "as-props-correct.2"},
		{"facet over", `<xs:simpleType name="s"><xs:restriction base="xs:int"><xs:assertion test="` + expr(100_001) + `"/></xs:restriction></xs:simpleType>`, "as-props-correct.2"},
		{"alternative over", `<xs:element name="e"><xs:alternative test="` + expr(100_001) + `" type="xs:int"/></xs:element>`, "ta-props-correct.2"},
	} {
		cfg := xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath()}
		_, err := cfg.Compile(fstest.MapFS{"s.xsd": {Data: []byte(`<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">` + c.body + `</xs:schema>`)}}, "s.xsd")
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
