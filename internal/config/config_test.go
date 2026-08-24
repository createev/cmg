package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveTokenPriority(t *testing.T) {
	t.Setenv(TokenEnvKey(), "environment-token")
	cfg := &Config{Profiles: map[string]Profile{
		"default": {Token: "profile-token"},
	}}

	tests := []struct {
		name       string
		flagToken  string
		wantToken  string
		wantSource TokenSource
	}{
		{name: "flag wins", flagToken: "flag-token", wantToken: "flag-token", wantSource: TokenSourceFlag},
		{name: "environment wins over profile", wantToken: "environment-token", wantSource: TokenSourceEnv},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotToken, gotSource := ResolveToken(cfg, "default", tt.flagToken)
			if gotToken != tt.wantToken || gotSource != tt.wantSource {
				t.Fatalf("ResolveToken() = (%q, %q), want (%q, %q)", gotToken, gotSource, tt.wantToken, tt.wantSource)
			}
		})
	}
}

func TestResolveTokenFallsBackToActiveProfile(t *testing.T) {
	t.Setenv(TokenEnvKey(), "")
	cfg := &Config{Profiles: map[string]Profile{
		"work": {Token: "work-token"},
	}}

	gotToken, gotSource := ResolveToken(cfg, "work", "")
	if gotToken != "work-token" || gotSource != TokenSourceConfig {
		t.Fatalf("ResolveToken() = (%q, %q), want profile token", gotToken, gotSource)
	}
}

func TestConfigRoundTripPreservesDefaultTeam(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "codemagic", "config.yaml")
	original := []byte("profiles:\n  default:\n    token: profile-token\n    team_id: team-default\n")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, original, 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("XDG_CONFIG_HOME", filepath.Dir(filepath.Dir(configPath)))
	cfg, loadedPath, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if loadedPath != configPath {
		t.Fatalf("Load() path = %q, want %q", loadedPath, configPath)
	}
	if err := Save(cfg, loadedPath); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	saved, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !containsYAMLField(saved, "team_id: team-default") {
		t.Fatalf("default team was lost during config round trip:\n%s", saved)
	}
}

func containsYAMLField(data []byte, field string) bool {
	for i := 0; i+len(field) <= len(data); i++ {
		if string(data[i:i+len(field)]) == field {
			return true
		}
	}
	return false
}
