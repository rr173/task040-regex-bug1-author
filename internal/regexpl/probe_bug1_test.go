package regexpl

import "testing"

func TestProbeEmptyExplainHasEmptyTree(t *testing.T) {
	res := Explain("")
	if !res.OK {
		t.Fatalf("Explain empty pattern: %v", res.Error)
	}
	if res.Tree == nil || len(res.Tree) != 0 {
		t.Fatalf("empty pattern tree=%v want non-nil empty slice", res.Tree)
	}
}
