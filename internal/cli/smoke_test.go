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

func TestBuildsIncludesMVPControlCommandsAndFlags(t *testing.T) {
	root := NewRootCmd()
	builds, _, err := root.Find([]string{"builds"})
	if err != nil {
		t.Fatal(err)
	}

	required := map[string][]string{
		"run":    {"app", "workflow", "branch", "tag", "label", "wait", "interval", "timeout"},
		"retry":  {"dry-run", "wait", "interval", "timeout"},
		"cancel": nil,
	}
	for name, flags := range required {
		var childFound bool
		for _, child := range builds.Commands() {
			if child.Name() != name {
				continue
			}
			childFound = true
			for _, flag := range flags {
				if child.Flags().Lookup(flag) == nil {
					t.Errorf("builds %s is missing --%s", name, flag)
				}
			}
		}
		if !childFound {
			t.Errorf("missing builds subcommand: %s", name)
		}
	}
}
