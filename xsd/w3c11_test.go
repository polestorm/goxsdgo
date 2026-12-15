package xsd

import (
	"testing"

	"github.com/polestorm/goxsdgo/internal/w3c"
)

// TestW3CSuite11 mierzy tryb XSD 1.1 (Config.Version = Version11, ADR 0016) na zestawie W3C z żetonami 1.1
// i full-xpath-in-CTA. Zapadka testdata/w3c/xsdtests-1.1.ratchet działa jak w TestW3CSuite; konstrukcje 1.1 bez
// implementacji dają errors.ErrUnsupported i nie są zaliczane.
// REQ: VER-001
func TestW3CSuite11(t *testing.T) {
	runW3CSuite(t, w3c.Tokens1_1, Version11, w3cRatchet11, "W3C XML Schema test suite, XSD 1.1 mode (TestW3CSuite11, go test ./xsd -update; ADR 0016).\n"+
		"A case stops passing only with an explanation in the commit message.")
}
