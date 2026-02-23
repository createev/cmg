package codemagic

import "testing"

func TestNormalizeBuildStatus(t *testing.T) {
	if got := NormalizeBuildStatus("canceled"); got != "cancelled" {
		t.Fatalf("expected cancelled, got %q", got)
	}
}

func TestIsTerminalBuildStatus(t *testing.T) {
	terminal := []string{"finished", "failed", "cancelled", "skipped"}
	for _, status := range terminal {
		if !IsTerminalBuildStatus(status) {
			t.Fatalf("expected terminal status: %s", status)
		}
	}
	if IsTerminalBuildStatus("building") {
		t.Fatal("building must not be terminal")
	}
}
