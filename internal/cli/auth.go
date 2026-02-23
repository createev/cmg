package cli

import (
	"errors"
	"fmt"

	"codemagic/internal/config"

	"github.com/spf13/cobra"
)

func NewAuthCmd(opts *RootOptions) *cobra.Command {
	authCmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage Codemagic authentication",
	}

	authCmd.AddCommand(newAuthLoginCmd(opts))
	authCmd.AddCommand(newAuthStatusCmd(opts))
	authCmd.AddCommand(newAuthLogoutCmd(opts))

	return authCmd
}

func newAuthLoginCmd(opts *RootOptions) *cobra.Command {
	var token string

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Save API token for a profile",
		Example: "  codemagic auth login --token <token>\n" +
			"  codemagic auth login --profile prod --token <token>",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, cfgPath, err := config.Load()
			if err != nil {
				return err
			}

			resolvedToken, source := config.ResolveToken(cfg, opts.Profile, firstNonEmpty(token, opts.Token))
			if resolvedToken == "" {
				return fmt.Errorf("token not provided: use --token or set %s", config.TokenEnvKey())
			}

			config.SetToken(cfg, opts.Profile, resolvedToken)
			if err := config.Save(cfg, cfgPath); err != nil {
				return err
			}

			fmt.Printf("saved token for profile %q in %s (source=%s)\n", opts.Profile, cfgPath, source)
			return nil
		},
	}

	cmd.Flags().StringVar(&token, "token", "", "Codemagic API token")
	return cmd
}

func newAuthStatusCmd(opts *RootOptions) *cobra.Command {
	var token string

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show authentication status for active profile",
		Example: "  codemagic auth status\n" +
			"  codemagic auth status --profile prod",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, cfgPath, err := config.Load()
			if err != nil {
				return err
			}

			resolvedToken, source := config.ResolveToken(cfg, opts.Profile, firstNonEmpty(token, opts.Token))
			if resolvedToken == "" {
				return errors.New("not authenticated")
			}

			fmt.Printf("authenticated=true profile=%q source=%s token=%s\n", opts.Profile, source, maskToken(resolvedToken))
			fmt.Printf("config_path=%s\n", cfgPath)
			return nil
		},
	}

	cmd.Flags().StringVar(&token, "token", "", "Override token for status check")
	return cmd
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func newAuthLogoutCmd(opts *RootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Remove saved token from active profile",
		Example: "  codemagic auth logout\n" +
			"  codemagic auth logout --profile prod",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, cfgPath, err := config.Load()
			if err != nil {
				return err
			}

			config.RemoveToken(cfg, opts.Profile)
			if err := config.Save(cfg, cfgPath); err != nil {
				return err
			}

			fmt.Printf("removed saved token for profile %q\n", opts.Profile)
			return nil
		},
	}

	return cmd
}
