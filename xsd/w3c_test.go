package xsd

import (
	"errors"
	"flag"
	"io/fs"
	"os"
	"testing"

	"github.com/polestorm/goxsdgo/internal/w3c"
	"github.com/polestorm/goxsdgo/internal/w3crun"
)

var update = flag.Bool("update", false, "rewrite ratchet files (lists of passing cases) and expected results")

const (
	w3cRoot      = "../testdata/w3c/xsdtests"
	w3cRatchet   = "../testdata/w3c/xsdtests.ratchet"
	w3cRatchet11 = "../testdata/w3c/xsdtests-1.1.ratchet"
	w3cSchemas   = "../testdata/w3c/schemas"
)

// TestW3CSuite mierzy kryterium K1 na zestawie W3C XML Schema: każdy przypadek objęty zakresem XSD 1.0 2e
// (internal/w3c) ma dać oczekiwany werdykt. Zapadka testdata/w3c/xsdtests.ratchet mówi, które przypadki
// już przechodzą; test kończy się błędem, gdy któryś z nich przestaje przechodzić. Nowe zaliczenia zapisuje `go test ./xsd -update`.
// REQ: VAL-021
func TestW3CSuite(t *testing.T) {
	runW3CSuite(t, w3c.Tokens1_0, Version10, w3cRatchet, "W3C XML Schema test suite, XSD 1.0 2e (TestW3CSuite, go test ./xsd -update).\n"+
		"A case stops passing only with an explanation in the commit message.")
}

// runW3CSuite uruchamia zestaw W3C dla żetonów tokens w trybie version i pilnuje zapadki ratchet.
func runW3CSuite(t *testing.T, tokens []string, version Version, ratchet, header string) {
	obs := newCodeObserver()
	title := ""
	if version == Version11 {
		title = "W3C XSD 1.1"
	}
	w3crun.Run(t, w3crun.Options{Root: w3cRoot, Schemas: w3cSchemas, Repo: repoRoot, Tokens: tokens,
		Compile: coreCompile(Config{Version: version}, obs), Ratchet: ratchet, Header: header, Update: *update, Title: title})
	if p := os.Getenv("GOXSDGO_CODE_DUMP"); p != "" {
		if err := obs.dump(p); err != nil {
			t.Fatal(err)
		}
	}
	checkObservedCodes(t, obs)
}

// w3cSchema to schemat przypadku W3C skompilowany przez rdzeń.
type w3cSchema struct {
	set *Set
	obs *codeObserver
}

// coreCompile daje funkcję kompilacji dla w3crun z konfiguracją cfg (Locations uzupełnia przebieg). Błąd
// errors.ErrUnsupported nie daje werdyktu: taki przypadek nigdy nie jest zaliczony.
func coreCompile(cfg Config, obs *codeObserver) w3crun.CompileFunc {
	return func(fsys fs.FS, locations map[string]string, docs []string) (w3crun.Schema, w3c.Validity) {
		cfg := cfg
		cfg.Locations = locations
		// Dokumenty zestawu wskazują schematy (także dodatkowe przestrzenie) przez xsi:schemaLocation, a grupy bez
		// schematu w metadanych tylko tak (ADR 0008). W teście zestawu wskazówki są więc włączone; domyślnie nie są.
		cfg.SchemaLocationHints = true
		set, err := cfg.Compile(fsys, docs...)
		obs.schemaErr(err)
		var se *SchemaError
		switch {
		case errors.Is(err, errors.ErrUnsupported):
			return nil, ""
		case errors.As(err, &se) && cfg.XPath == nil && hasCode(se.Errors, "xsd11-xpath-engine"):
			// Przypadek z asercją albo alternatywą rozstrzyga test modułu xsd11 (z silnikiem XPath), nie rdzeń.
			return nil, w3crun.Excluded
		case err != nil:
			return nil, w3c.Invalid
		}
		return w3cSchema{set, obs}, ""
	}
}

func (s w3cSchema) Validate(fsys fs.FS, instance string) w3c.Validity {
	f, err := fsys.Open(instance)
	if err != nil {
		return ""
	}
	defer f.Close()
	errs, err := s.set.ValidateDocument(f, instance)
	s.obs.add(KindDocument, errs)
	switch {
	case errors.Is(err, ErrTooManyErrors):
		return w3c.Invalid
	case err != nil:
		return ""
	case len(errs) > 0:
		return w3c.Invalid
	}
	return w3c.Valid
}

func hasCode(errs []Error, code string) bool {
	for _, e := range errs {
		if e.Code == code {
			return true
		}
	}
	return false
}
