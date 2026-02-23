package cli

import "testing"

func TestRootIncludesCoreCommands(t *testing.T) {
	root := NewRootCmd()

	required := map[string]bool{
		"auth":   false,
		"apps":   false,
		"builds": false,
		"logs":   false,
	}

	for _, cmd := range root.Commands() {
		if _, ok := required[cmd.Name()]; ok {
			required[cmd.Name()] = true
		}
	}

	for name, found := range required {
		if !found {
			t.Fatalf("missing root command: %s", name)
		}
	}
}
