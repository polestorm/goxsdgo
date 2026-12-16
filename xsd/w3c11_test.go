package xsd

import (
	"testing"

	"github.com/polestorm/goxsdgo/internal/w3c"
)

// TestW3CSuite11 mierzy tryb XSD 1.1 (Config.Version = Version11, ADR 0016) na zestawie W3C z żetonami 1.1
// i full-xpath-in-CTA, bez silnika XPath. Konstrukcje 1.1 bez implementacji dają errors.ErrUnsupported i nie są
// zaliczane; przypadki z asercjami i alternatywami (kod xsd11-xpath-engine) rozstrzyga TestW3CSuite11 modułu xsd11,
// który jako jedyny zapisuje zapadkę testdata/w3c/xsdtests-1.1.ratchet; ten test ją tylko sprawdza.
// REQ: VER-001
func TestW3CSuite11(t *testing.T) {
	runW3CSuite(t, w3c.Tokens1_1, Version11, w3cRatchet11, "W3C XML Schema test suite, XSD 1.1 mode (TestW3CSuite11 in the module xsd11, go test ./... -update there; ADR 0016).\n"+
		"A case stops passing only with an explanation in the commit message.")
}
