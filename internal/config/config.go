package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const envTokenKey = "CODEMAGIC_TOKEN"

type Profile struct {
	Token string `yaml:"token,omitempty"`
}

type Config struct {
	Profiles map[string]Profile `yaml:"profiles"`
}

type TokenSource string

const (
	TokenSourceFlag   TokenSource = "flag"
	TokenSourceEnv    TokenSource = "env"
	TokenSourceConfig TokenSource = "config"
)

func ConfigPath() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "codemagic", "config.yaml"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	if home == "" {
		return "", errors.New("home directory is empty")
	}

	return filepath.Join(home, ".config", "codemagic", "config.yaml"), nil
}

func Load() (*Config, string, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, "", err
	}

	cfg := &Config{Profiles: map[string]Profile{}}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, path, nil
		}
		return nil, "", fmt.Errorf("read config %s: %w", path, err)
	}

	if len(data) == 0 {
		return cfg, path, nil
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, "", fmt.Errorf("parse config %s: %w", path, err)
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string]Profile{}
	}

	return cfg, path, nil
}

func Save(cfg *Config, path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create config dir %s: %w", dir, err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write config %s: %w", path, err)
	}

	return nil
}

func SetToken(cfg *Config, profileName, token string) {
	p := cfg.Profiles[profileName]
	p.Token = token
	cfg.Profiles[profileName] = p
}

func RemoveToken(cfg *Config, profileName string) {
	p, ok := cfg.Profiles[profileName]
	if !ok {
		return
	}
	p.Token = ""
	cfg.Profiles[profileName] = p
}

func ResolveToken(cfg *Config, profileName, flagToken string) (string, TokenSource) {
	if flagToken != "" {
		return flagToken, TokenSourceFlag
	}
	if envToken := os.Getenv(envTokenKey); envToken != "" {
		return envToken, TokenSourceEnv
	}
	if p, ok := cfg.Profiles[profileName]; ok && p.Token != "" {
		return p.Token, TokenSourceConfig
	}
	return "", ""
}

func TokenEnvKey() string {
	return envTokenKey
}
