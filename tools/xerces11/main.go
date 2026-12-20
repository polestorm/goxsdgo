// Command xerces11 compares goxsdgo in XSD 1.1 mode with Xerces-J 2.12.2 (XSD 1.1 variant) on the W3C test
// suite (ADR 0016, point 7; docs/methodology.md, section "XSD 1.1 mode: Xerces-J").
//
//	go run . -root ../.. -out DIR cases        # DIR/cases.tsv and DIR/locations.tsv for xerces11.js
//	go run . -root ../.. compare xerces.tsv    # docs/results/xerces11/: verdicts.tsv and summary.json
//
// Xerces-J runs as a black box (xerces11.js, run.sh); its code is not read (docs/provenance.md).
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/polestorm/goxsdgo/internal/testkit"
	"github.com/polestorm/goxsdgo/internal/w3c"
	"github.com/polestorm/goxsdgo/xsd"
	"github.com/polestorm/goxsdgo/xsd11"
)

func main() {
	root := flag.String("root", "../..", "goxsdgo repository root")
	out := flag.String("out", "", "cases: output directory")
	flag.Parse()
	var err error
	switch flag.Arg(0) {
	case "cases":
		err = writeCases(*root, *out)
	case "compare":
		err = compare(*root, flag.Arg(1))
	default:
		err = errors.New("usage: xerces11 [-root DIR] -out DIR cases | compare xerces.tsv")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "xerces11:", err)
		os.Exit(1)
	}
}

// inScope reads the cases of XSD 1.1 mode, as TestW3CSuite11 does (tokens 1.1 and full-xpath-in-CTA).
func inScope(root string) ([]*w3c.Case, error) {
	suite := filepath.Join(root, "testdata", "w3c", "xsdtests")
	if _, err := os.Stat(filepath.Join(suite, "suite.xml")); err != nil {
		return nil, errors.New(testkit.FetchHint)
	}
	all, err := w3c.Load(testkit.CaseSensitive(os.DirFS(suite)), w3c.Tokens1_1)
	if err != nil {
		return nil, err
	}
	var cases []*w3c.Case
	for _, c := range all {
		if c.InScope() {
			cases = append(cases, c)
		}
	}
	return cases, nil
}

func writeCases(root, out string) error {
	if out == "" {
		return errors.New("cases needs -out")
	}
	cases, err := inScope(root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	var b strings.Builder
	for _, c := range cases {
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", c.ID, c.Kind, strings.Join(c.SchemaDocs, "|"), c.Instance)
	}
	if err := os.WriteFile(filepath.Join(out, "cases.tsv"), []byte(b.String()), 0o644); err != nil {
		return err
	}
	src, err := testkit.LoadSources(root)
	if err != nil {
		return err
	}
	b.Reset()
	locs := src.Locations("w3c-schemas")
	urls := make([]string, 0, len(locs))
	for u := range locs {
		urls = append(urls, u)
	}
	sort.Strings(urls)
	for _, u := range urls {
		fmt.Fprintf(&b, "%s\t%s\n", u, locs[u])
	}
	return os.WriteFile(filepath.Join(out, "locations.tsv"), []byte(b.String()), 0o644)
}

// hostPath matches an absolute path of the suite or the schemas on the Xerces-J host, replaced by <suite>/ or
// <schemas>/ so the results do not depend on where they were run.
var hostPath = regexp.MustCompile(`(?:file:)?/[^\s'"]*?/w3c/(xsdtests|schemas)/`)

// xerces is one line of xerces11.js output.
type xerces struct{ schema, instance, note string }

func readXerces(path string) (map[string]xerces, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	m := map[string]xerces{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		p := strings.SplitN(sc.Text(), "\t", 4)
		if len(p) < 3 {
			continue
		}
		x := xerces{schema: p[1], instance: p[2]}
		if len(p) == 4 {
			x.note = hostPath.ReplaceAllStringFunc(p[3], func(m string) string {
				if strings.HasSuffix(m, "/schemas/") {
					return "<schemas>/"
				}
				return "<suite>/"
			})
		}
		m[p[0]] = x
	}
	return m, sc.Err()
}

// verdict applies the rule of TestW3CSuite11 (internal/w3crun) to both validators: a schema test is valid when
// the schema compiles; a document whose schema is rejected counts as invalid only when the suite expects the
// schema to be invalid, and otherwise has no verdict ("").
func verdict(c *w3c.Case, schemaOK bool, schemaErr bool, instance string, schemaExpected map[string]w3c.Validity) w3c.Validity {
	switch {
	case c.Kind == w3c.SchemaTest && schemaOK:
		return w3c.Valid
	case c.Kind == w3c.SchemaTest && schemaErr:
		return w3c.Invalid
	case c.Kind == w3c.SchemaTest:
		return ""
	case !schemaOK && schemaErr && schemaExpected[c.Set+"/"+c.Group] == w3c.Invalid:
		return w3c.Invalid
	case !schemaOK:
		return ""
	}
	switch instance {
	case "valid":
		return w3c.Valid
	case "invalid":
		return w3c.Invalid
	}
	return ""
}

func compare(root, xercesPath string) error {
	cases, err := inScope(root)
	if err != nil {
		return err
	}
	xr, err := readXerces(xercesPath)
	if err != nil {
		return err
	}
	src, err := testkit.LoadSources(root)
	if err != nil {
		return err
	}
	suite := filepath.Join(root, "testdata", "w3c", "xsdtests")
	const extra = "_w3c-schemas"
	fsys := testkit.Overlay(testkit.CaseSensitive(os.DirFS(suite)), extra,
		testkit.CaseSensitive(os.DirFS(filepath.Join(root, "testdata", "w3c", "schemas"))))
	cfg := xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath(),
		Locations: testkit.PrefixLocations(src.Locations("w3c-schemas"), extra), SchemaLocationHints: true}
	schemaExpected := map[string]w3c.Validity{}
	for _, c := range cases {
		if c.Kind == w3c.SchemaTest {
			schemaExpected[c.Set+"/"+c.Group] = c.Expected
		}
	}
	type compiled struct {
		set *xsd.Set
		err error
	}
	sets := map[string]compiled{}
	gox := func(c *w3c.Case) w3c.Validity {
		key := strings.Join(c.SchemaDocs, "\x00")
		x, ok := sets[key]
		if !ok {
			x.set, x.err = cfg.Compile(fsys, c.SchemaDocs...)
			sets[key] = x
		}
		unsupported := errors.Is(x.err, errors.ErrUnsupported)
		inst := ""
		if c.Kind == w3c.InstanceTest && x.err == nil {
			inst = validate(x.set, fsys, c.Instance)
		}
		return verdict(c, x.err == nil, x.err != nil && !unsupported, inst, schemaExpected)
	}

	var s summary
	var b strings.Builder
	b.WriteString("id\tkind\texpected\tgoxsdgo\txerces\txerces_note\n")
	for _, c := range cases {
		g := gox(c)
		x, ok := xr[c.ID]
		var xv w3c.Validity
		if ok {
			xv = verdict(c, x.schema == "ok", x.schema == "error", x.instance, schemaExpected)
		} else {
			s.Missing++
		}
		s.Cases++
		gp, xp := g != "" && c.Matches(g), xv != "" && c.Matches(xv)
		switch {
		case gp && xp:
			s.BothPass++
		case gp:
			s.OnlyGoxsdgo++
		case xp:
			s.OnlyXerces++
		default:
			s.NeitherPasses++
		}
		if gp {
			s.GoxsdgoPass++
		}
		if xp {
			s.XercesPass++
		}
		if x.schema == "timeout" || x.instance == "timeout" {
			s.XercesTimeouts++
		}
		if g != "" && xv != "" && g == xv {
			s.SameVerdict++
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\n", c.ID, c.Kind, c.Expected, show(g), show(xv), x.note)
	}
	dir := filepath.Join(root, "docs", "results", "xerces11")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "verdicts.tsv"), []byte(b.String()), 0o644); err != nil {
		return err
	}
	j, _ := json.MarshalIndent(s, "", "  ")
	fmt.Println(string(j))
	return os.WriteFile(filepath.Join(dir, "summary.json"), append(j, '\n'), 0o644)
}

type summary struct {
	Cases          int `json:"cases_in_scope"`
	GoxsdgoPass    int `json:"goxsdgo_pass"`
	XercesPass     int `json:"xerces_pass"`
	BothPass       int `json:"both_pass"`
	OnlyGoxsdgo    int `json:"only_goxsdgo_pass"`
	OnlyXerces     int `json:"only_xerces_pass"`
	NeitherPasses  int `json:"neither_passes"`
	SameVerdict    int `json:"same_verdict"`
	XercesTimeouts int `json:"xerces_timeouts"`
	Missing        int `json:"xerces_missing"`
}

func show(v w3c.Validity) string {
	if v == "" {
		return "-"
	}
	return string(v)
}

func validate(set *xsd.Set, fsys fs.FS, instance string) string {
	f, err := fsys.Open(instance)
	if err != nil {
		return ""
	}
	defer f.Close()
	errs, err := set.ValidateDocument(f, instance)
	switch {
	case errors.Is(err, xsd.ErrTooManyErrors):
		return "invalid"
	case err != nil:
		return ""
	case len(errs) > 0:
		return "invalid"
	}
	return "valid"
}
