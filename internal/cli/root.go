package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Build metadata set via ldflags during release.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

type RootOptions struct {
	JSON    bool
	Profile string
	APIURL  string
	Verbose bool
	NoColor bool
	Token   string
}

func NewRootCmd() *cobra.Command {
	opts := &RootOptions{}

	cmd := &cobra.Command{
		Use:   "codemagic",
		Short: "Codemagic monitoring CLI",
		Long:  "CLI for browsing Codemagic apps, builds, statuses, and logs.",
		Example: "  codemagic auth login --token <token>\n" +
			"  codemagic apps list --limit 20\n" +
			"  codemagic builds list --team <team_id> --app <app_id>\n" +
			"  codemagic logs url <build_id> --team <team_id>",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.Version = fmt.Sprintf("%s (commit=%s, date=%s)", version, commit, date)

	cmd.PersistentFlags().BoolVar(&opts.JSON, "json", false, "Output as JSON")
	cmd.PersistentFlags().StringVar(&opts.Profile, "profile", "default", "Configuration profile")
	cmd.PersistentFlags().StringVar(&opts.APIURL, "api-url", "https://codemagic.io", "Codemagic API base URL")
	cmd.PersistentFlags().BoolVar(&opts.Verbose, "verbose", false, "Enable verbose output")
	cmd.PersistentFlags().BoolVar(&opts.NoColor, "no-color", false, "Disable colorized output")
	cmd.PersistentFlags().StringVar(&opts.Token, "token", "", "Codemagic API token override")
	_ = cmd.PersistentFlags().MarkHidden("token")

	cmd.AddCommand(NewAuthCmd(opts))
	cmd.AddCommand(NewAppsCmd(opts))
	cmd.AddCommand(NewBuildsCmd(opts))
	cmd.AddCommand(NewLogsCmd(opts))

	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	return cmd
}
