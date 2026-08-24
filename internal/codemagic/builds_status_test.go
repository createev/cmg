package codemagic

import "testing"

func TestNormalizeBuildStatus(t *testing.T) {
	tests := map[string]string{
		" Cancelled ": "canceled",
		"canceled":    "canceled",
		" FAILED ":    "failed",
		"timeout":     "timeout",
	}
	for input, want := range tests {
		if got := NormalizeBuildStatus(input); got != want {
			t.Errorf("NormalizeBuildStatus(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestIsTerminalBuildStatus(t *testing.T) {
	terminal := []string{"finished", "failed", "canceled", "cancelled", "skipped", "timeout"}
	for _, status := range terminal {
		if !IsTerminalBuildStatus(status) {
			t.Fatalf("expected terminal status: %s", status)
		}
	}
	active := []string{"initializing", "queued", "preparing", "fetching", "testing", "building", "publishing", "finishing"}
	for _, status := range active {
		if IsTerminalBuildStatus(status) {
			t.Fatalf("active status must not be terminal: %s", status)
		}
	}
}
