package xsd11_test

import (
	"errors"
	"flag"
	"io/fs"
	"testing"

	"github.com/polestorm/goxsdgo/internal/w3c"
	"github.com/polestorm/goxsdgo/internal/w3crun"
	"github.com/polestorm/goxsdgo/xsd"
	"github.com/polestorm/goxsdgo/xsd11"
)

var update = flag.Bool("update", false, "rewrite the XSD 1.1 ratchet (the list of passing cases)")

// TestW3CSuite11 mierzy tryb XSD 1.1 z silnikiem XPath na zestawie W3C (żetony 1.1 i full-xpath-in-CTA). To jedyny
// przebieg, który rozstrzyga wszystkie przypadki 1.1, więc tylko on zapisuje zapadkę
// testdata/w3c/xsdtests-1.1.ratchet (`go test ./xsd11 -update` z katalogu xsd11); TestW3CSuite11 rdzenia
// pomija przypadki wymagające silnika i tylko sprawdza zapadkę (ADR 0016).
// REQ: VER-001
func TestW3CSuite11(t *testing.T) {
	w3crun.Run(t, w3crun.Options{Root: "../testdata/w3c/xsdtests", Schemas: "../testdata/w3c/schemas", Repo: "..",
		Tokens: w3c.Tokens1_1, Compile: compileW3C, Ratchet: "../testdata/w3c/xsdtests-1.1.ratchet",
		Header: "W3C XML Schema test suite, XSD 1.1 mode (TestW3CSuite11 in the module xsd11, go test ./... -update there; ADR 0016).\n" +
			"A case stops passing only with an explanation in the commit message.",
		Update: *update, Title: "W3C XSD 1.1"})
}

func compileW3C(fsys fs.FS, locations map[string]string, docs []string) (w3crun.Schema, w3c.Validity) {
	cfg := xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath(), Locations: locations, SchemaLocationHints: true}
	set, err := cfg.Compile(fsys, docs...)
	switch {
	case errors.Is(err, errors.ErrUnsupported):
		return nil, ""
	case err != nil:
		return nil, w3c.Invalid
	}
	return schema{set}, ""
}

type schema struct{ set *xsd.Set }

func (s schema) Validate(fsys fs.FS, instance string) w3c.Validity {
	f, err := fsys.Open(instance)
	if err != nil {
		return ""
	}
	defer f.Close()
	errs, err := s.set.ValidateDocument(f, instance)
	switch {
	case errors.Is(err, xsd.ErrTooManyErrors):
		return w3c.Invalid
	case err != nil:
		return ""
	case len(errs) > 0:
		return w3c.Invalid
	}
	return w3c.Valid
}
