package datatypes

import "testing"

var ctx11 = &Context{XSD11: true}

// valid11 mówi, czy tekst s należy do typu t w trybie XSD 1.1 i w trybie 1.0.
func valid11(t *Type, s string) (v11, v10 bool) {
	_, e11 := t.Validate(s, ctx11)
	_, e10 := t.Validate(s, nil)
	return e11 == nil, e10 == nil
}

// TestLexical11 sprawdza przestrzenie leksykalne zmienione w XSD 1.1: +INF, rok 0000, anyURI.
// REQ: VER-013
func TestLexical11(t *testing.T) {
	cases := []struct {
		typ, s   string
		v11, v10 bool
	}{
		{"float", "+INF", true, false},
		{"double", "+INF", true, false},
		{"double", "++INF", false, false},
		{"dateTime", "0000-01-01T00:00:00", true, false},
		{"dateTime", "-0000-01-01T00:00:00", true, false},
		{"date", "0000-02-29", true, false}, // rok 0 (1 p.n.e.) jest przestępny w XSD 1.1
		{"date", "-0004-02-29", true, true}, // przestępność liczymy od zapisanego roku w obu trybach
		{"date", "-0001-02-29", false, false},
		{"gYear", "0000", true, false},
		{"anyURI", "%", true, false},
		{"anyURI", ":a", true, false},
		{"anyURI", "http://example.com/ x", true, true},
	}
	for _, c := range cases {
		v11, v10 := valid11(bt(t, c.typ), c.s)
		if v11 != c.v11 || v10 != c.v10 {
			t.Errorf("%s %q: 1.1 %v (want %v), 1.0 %v (want %v)", c.typ, c.s, v11, c.v11, v10, c.v10)
		}
	}
}

// TestYearZero11 sprawdza arytmetykę i porządek dat z rokiem 0000 w XSD 1.1: przed 0001-01-01 jest
// 0000-12-31, a przed 0000-01-01 jest -0001-12-31.
// REQ: VER-013
func TestYearZero11(t *testing.T) {
	dt := bt(t, "dateTime")
	parse := func(s string) Value {
		v, err := dt.Validate(s, ctx11)
		if err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		return v
	}
	if got := Canonical(parse("0001-01-01T00:00:00+01:00")); got != "0000-12-31T23:00:00Z" {
		t.Errorf("0001-01-01T00:00:00+01:00 in UTC: got %s", got)
	}
	if got := Canonical(parse("0000-01-01T00:00:00+01:00")); got != "-0001-12-31T23:00:00Z" {
		t.Errorf("0000-01-01T00:00:00+01:00 in UTC: got %s", got)
	}
	order := []string{"-0001-12-31T23:59:59Z", "0000-01-01T00:00:00Z", "0000-12-31T23:59:59Z", "0001-01-01T00:00:00Z"}
	for i := 1; i < len(order); i++ {
		if Compare(parse(order[i-1]), parse(order[i])) != Less {
			t.Errorf("%s should be less than %s", order[i-1], order[i])
		}
	}
	// Rok 0000 ma 366 dni: od 0000-01-01 do 0001-01-01 jest 366 dni.
	a, b := parse("0000-01-01T00:00:00Z").(*DateTimeValue), parse("0001-01-01T00:00:00Z").(*DateTimeValue)
	sa, _ := a.instant()
	sb, _ := b.instant()
	if (sb-sa)/secondsPerDay != 366 {
		t.Errorf("year 0000 has %d days, want 366", (sb-sa)/secondsPerDay)
	}
}

// TestBuiltins11 sprawdza typy dodane w XSD 1.1 i to, że Builtin (tryb 1.0) ich nie zna.
// REQ: VER-014
func TestBuiltins11(t *testing.T) {
	for _, name := range []string{"anyAtomicType", "dateTimeStamp", "dayTimeDuration", "yearMonthDuration"} {
		if Builtin(name) != nil {
			t.Errorf("Builtin(%q) exists in XSD 1.0", name)
		}
		if Builtin11(name) == nil {
			t.Errorf("Builtin11(%q) is missing", name)
		}
	}
	if Builtin11("precisionDecimal") != nil || Builtin11("error") != nil {
		t.Error("precisionDecimal is not in XSD 1.1; xs:error comes with stage 11.4")
	}
	cases := []struct {
		typ, s string
		ok     bool
	}{
		{"dateTimeStamp", "2026-12-15T10:00:00Z", true},
		{"dateTimeStamp", "2026-12-15T10:00:00+14:00", true},
		{"dateTimeStamp", "2026-12-15T10:00:00", false},
		{"dayTimeDuration", "P1DT2H", true},
		{"dayTimeDuration", "-PT0.5S", true},
		{"dayTimeDuration", "P1Y", false},
		{"dayTimeDuration", "P0M1D", false},
		{"yearMonthDuration", "P1Y2M", true},
		{"yearMonthDuration", "-P13M", true},
		{"yearMonthDuration", "P1D", false},
		{"yearMonthDuration", "P1YT0S", false},
		{"anyAtomicType", "anything at all", true},
	}
	for _, c := range cases {
		_, err := Builtin11(c.typ).Validate(c.s, ctx11)
		if (err == nil) != c.ok {
			t.Errorf("%s %q: err %v, want ok=%v", c.typ, c.s, err, c.ok)
		}
	}
	if Builtin11("dateTimeStamp").Base() != Builtin("dateTime") || Builtin11("dayTimeDuration").Base() != Builtin("duration") {
		t.Error("wrong base types")
	}
	_, err := Builtin11("dateTimeStamp").Validate("2026-12-15T10:00:00", ctx11)
	if code(err) != CodeExplicitTimezone {
		t.Errorf("dateTimeStamp without zone: code %s, want %s", code(err), CodeExplicitTimezone)
	}
}

// TestExplicitTimezone sprawdza aspekt explicitTimezone (część 2 XSD 1.1, 4.3.14): wartości, walidację
// i timezone-valid-restriction.
// REQ: VER-014
func TestExplicitTimezone(t *testing.T) {
	tz := func(base *Type, v string, fixed bool) (*Type, error) {
		return Restrict(base, []FacetSpec{{Kind: FacetExplicitTimezone, Value: v, Fixed: fixed}}, ctx11)
	}
	req, err := tz(bt(t, "date"), "required", false)
	if err != nil {
		t.Fatal(err)
	}
	pro, err := tz(bt(t, "time"), " prohibited ", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		typ  *Type
		s    string
		want string
	}{
		{req, "2026-12-15Z", ""}, {req, "2026-12-15", CodeExplicitTimezone},
		{pro, "10:00:00", ""}, {pro, "10:00:00-05:00", CodeExplicitTimezone},
	} {
		_, err := c.typ.Validate(c.s, ctx11)
		if code(err) != c.want {
			t.Errorf("%q: code %q, want %q", c.s, code(err), c.want)
		}
	}
	if _, err := tz(bt(t, "decimal"), "required", false); code(err) != CodeApplicableFacets {
		t.Errorf("explicitTimezone on decimal: %v", err)
	}
	if _, err := tz(bt(t, "date"), "sometimes", false); code(err) != CodeFacetValue {
		t.Errorf("bad value: %v", err)
	}
	if _, err := tz(req, "optional", false); code(err) != CodeTimezoneRestriction {
		t.Errorf("loosening required: %v", err)
	}
	if _, err := tz(req, "required", false); err != nil {
		t.Errorf("repeating required: %v", err)
	}
	opt, err := tz(bt(t, "gYear"), "optional", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tz(opt, "required", false); code(err) != CodeFacetFixed {
		t.Errorf("changing a fixed optional: %v", err)
	}
	// Granica z typu z explicitTimezone=required musi mieć strefę (należy do przestrzeni wartości bazy).
	if _, err := Restrict(Builtin11("dateTimeStamp"), []FacetSpec{{Kind: FacetMinInclusive, Value: "2026-01-01T00:00:00"}}, ctx11); err == nil {
		t.Error("minInclusive without zone on dateTimeStamp should be rejected")
	}
}

// TestTimeEquality11 sprawdza równość wartości time na osi czasu w XSD 1.1 (część 2, 3.3.8): bez zawijania doby.
// REQ: VER-013
func TestTimeEquality11(t *testing.T) {
	tm := bt(t, "time")
	key := func(s string, c *Context) string {
		v, err := tm.Validate(s, c)
		if err != nil {
			t.Fatal(err)
		}
		return EqualityKey(v)
	}
	if key("12:00:00Z", ctx11) != key("13:00:00+01:00", ctx11) {
		t.Error("12:00:00Z and 13:00:00+01:00 should be equal")
	}
	if key("12:00:00Z", ctx11) == key("02:00:00+14:00", ctx11) {
		t.Error("12:00:00Z and 02:00:00+14:00 differ in XSD 1.1")
	}
	if key("12:00:00Z", nil) != key("02:00:00+14:00", nil) {
		t.Error("XSD 1.0 keeps the 1.0 key (canonical form)")
	}
}
