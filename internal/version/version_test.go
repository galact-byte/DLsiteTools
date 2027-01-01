package version

import "testing"

func TestNormalize(t *testing.T) {
	if got := Normalize(" v0.1.1 "); got != "0.1.1" {
		t.Fatalf("Normalize = %q", got)
	}
}
