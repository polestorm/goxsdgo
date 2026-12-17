package xsd11_test

import "testing"

// TestConditionalInclusionAssertion: faseta xs:assertion jest obsługiwana, więc vc:facetAvailable="xs:assertion"
// zostawia element, a vc:facetUnavailable go usuwa (4.2.2); bez silnika XPath tak samo (TestConditionalInclusion
// w pakiecie xsd), a asercja w zostawionym fragmencie to wtedy xsd11-xpath-engine.
// REQ: VER-028
func TestConditionalInclusionAssertion(t *testing.T) {
	set := compile(t, `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:vc="http://www.w3.org/2007/XMLSchema-versioning">
	<xs:element name="r" type="xs:int" vc:facetAvailable="xs:assertion"/>
	<xs:element name="r" type="xs:boolean" vc:facetUnavailable="xs:assertion"/></xs:schema>`)
	if got := codes(t, set, "<r>5</r>"); got != "" {
		t.Errorf("got %q, want no errors (the xs:int declaration is kept)", got)
	}
}
