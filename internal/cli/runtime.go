package cli

import (
	"fmt"

	"codemagic/internal/codemagic"
	"codemagic/internal/config"
)

func newClient(opts *RootOptions) (*codemagic.Client, error) {
	cfg, _, err := config.Load()
	if err != nil {
		return nil, err
	}

	token, _ := config.ResolveToken(cfg, opts.Profile, opts.Token)
	if token == "" {
		return nil, fmt.Errorf("authentication required: run `codemagic auth login --token <token>` or set %s", config.TokenEnvKey())
	}

	client, err := codemagic.NewClient(opts.APIURL, token)
	if err != nil {
		return nil, err
	}

	return client, nil
}
