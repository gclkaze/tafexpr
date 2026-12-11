package tafexpr

import "testing"

func TestCanParseNonNumericExpressionsDoNotPanic(t *testing.T) {
	for _, s := range []string{"true", "null", "hello world", ""} {
		p := SetupParser()
		if p.CanParse(s) {
			t.Errorf("CanParse(%q) = true, want false", s)
		}
	}
	if !SetupParser().CanParse("1 + 2") {
		t.Error("CanParse(\"1 + 2\") = false, want true")
	}
}
