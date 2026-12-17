package schema

import "testing"

// REQ: VER-028
func TestCmpVersion11(t *testing.T) {
	for v, want := range map[string]int{
		"1.1": 0, "01.10": 0, " +1.1000 ": 0, "1.10001": 1, "1.09": -1, "1": -1, "1.": -1, ".5": -1, "0": -1,
		"-0": -1, "-3": -1, "2": 1, "10": 1, "3.2": 1, "0001.2": 1, "1.2": 1,
	} {
		got, ok := cmpVersion11(v)
		if !ok || got != want {
			t.Errorf("cmpVersion11(%q) = %d, %v; want %d", v, got, ok, want)
		}
	}
	for _, v := range []string{"1.1.3", "10g", "", "1e1", "+", "."} {
		if _, ok := cmpVersion11(v); ok {
			t.Errorf("cmpVersion11(%q) accepted", v)
		}
	}
}
