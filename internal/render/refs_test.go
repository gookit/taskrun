package render

import "testing"

func TestEscapedVariableReferences(t *testing.T) {
	level := map[string]any{
		"label": "$${vars.label}=${vars.value}",
		"value": "ok",
	}
	if err := DetectCycle(level); err != nil {
		t.Errorf("escaped reference reported as a cycle: %v", err)
	}
	got, err := ResolveLevel(level, Vars{})
	if err != nil {
		t.Fatal(err)
	}
	if got["label"] != "${vars.label}=ok" {
		t.Errorf("unexpected label: %v", got["label"])
	}
}
