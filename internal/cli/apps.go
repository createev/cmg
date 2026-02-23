package cli

import (
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"

	"codemagic/internal/codemagic"
	"codemagic/internal/output"

	"github.com/spf13/cobra"
)

func NewAppsCmd(opts *RootOptions) *cobra.Command {
	appsCmd := &cobra.Command{
		Use:   "apps",
		Short: "Browse Codemagic applications",
	}

	appsCmd.AddCommand(newAppsListCmd(opts))
	appsCmd.AddCommand(newAppsGetCmd(opts))
	return appsCmd
}

func newAppsListCmd(opts *RootOptions) *cobra.Command {
	var limit int
	var teamID string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List applications",
		Example: "  codemagic apps list\n" +
			"  codemagic apps list --team <team_id> --limit 100 --json",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(opts)
			if err != nil {
				return err
			}

			if limit <= 0 {
				limit = 50
			}
			if limit > 100 {
				limit = 100
			}

			apps, err := client.ListApps(cmd.Context(), teamID, codemagic.Pagination{Page: 1, PageSize: limit})
			if err != nil {
				return err
			}

			if opts.JSON {
				return output.WriteJSON(os.Stdout, apps)
			}
			printAppsTable(apps)
			return nil
		},
	}

	cmd.Flags().IntVar(&limit, "limit", 50, "Maximum number of apps to fetch (1-100)")
	cmd.Flags().StringVar(&teamID, "team", "", "Team ID (optional, defaults to user apps)")
	return cmd
}

func newAppsGetCmd(opts *RootOptions) *cobra.Command {
	var teamID string

	cmd := &cobra.Command{
		Use:   "get <app_id>",
		Short: "Get a single application by ID",
		Args:  cobra.ExactArgs(1),
		Example: "  codemagic apps get <app_id>\n" +
			"  codemagic apps get <app_id> --team <team_id> --json",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(opts)
			if err != nil {
				return err
			}

			app, err := client.GetApp(cmd.Context(), teamID, args[0])
			if err != nil {
				return err
			}

			if opts.JSON {
				return output.WriteJSON(os.Stdout, app)
			}

			printAppsTable([]codemagic.App{*app})
			return nil
		},
	}

	cmd.Flags().StringVar(&teamID, "team", "", "Team ID (optional, defaults to user apps)")
	return cmd
}

func printAppsTable(apps []codemagic.App) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "ID\tNAME\tARCHIVED\tLAST_BUILD_ID")
	for _, app := range apps {
		archived := ""
		if app.Archived != nil {
			archived = strconv.FormatBool(*app.Archived)
		}
		lastBuildID := ""
		if app.LastBuildID != nil {
			lastBuildID = *app.LastBuildID
		}
		_, _ = fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", app.ID, app.Name, archived, lastBuildID)
	}
	_ = w.Flush()
}
