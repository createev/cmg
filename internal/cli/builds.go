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

func NewBuildsCmd(opts *RootOptions) *cobra.Command {
	buildsCmd := &cobra.Command{
		Use:   "builds",
		Short: "Browse Codemagic builds",
	}

	buildsCmd.AddCommand(newBuildsListCmd(opts))
	buildsCmd.AddCommand(newBuildsGetCmd(opts))
	return buildsCmd
}

func newBuildsListCmd(opts *RootOptions) *cobra.Command {
	var teamID string
	var appID string
	var status string
	var limit int

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List builds",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(opts)
			if err != nil {
				return err
			}
			if teamID == "" {
				return fmt.Errorf("--team is required")
			}
			if limit <= 0 {
				limit = 20
			}
			if limit > 100 {
				limit = 100
			}

			builds, err := client.ListBuilds(cmd.Context(), teamID, codemagic.Pagination{Page: 1, PageSize: limit}, codemagic.BuildListFilter{AppID: appID, Status: status})
			if err != nil {
				return err
			}

			if opts.JSON {
				return output.WriteJSON(os.Stdout, builds)
			}
			printBuildsTable(builds)
			return nil
		},
	}

	cmd.Flags().StringVar(&teamID, "team", "", "Team ID")
	cmd.Flags().StringVar(&appID, "app", "", "Filter by app ID")
	cmd.Flags().StringVar(&status, "status", "", "Filter by status (queued|fetching|building|publishing|finished|failed|cancelled|skipped)")
	cmd.Flags().IntVar(&limit, "limit", 20, "Maximum number of builds to fetch (1-100)")
	return cmd
}

func newBuildsGetCmd(opts *RootOptions) *cobra.Command {
	var teamID string

	cmd := &cobra.Command{
		Use:   "get <build_id>",
		Short: "Get a single build by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(opts)
			if err != nil {
				return err
			}
			if teamID == "" {
				return fmt.Errorf("--team is required")
			}

			build, err := client.GetBuild(cmd.Context(), teamID, args[0])
			if err != nil {
				return err
			}

			if opts.JSON {
				return output.WriteJSON(os.Stdout, build)
			}
			printBuildsTable([]codemagic.Build{*build})
			return nil
		},
	}

	cmd.Flags().StringVar(&teamID, "team", "", "Team ID")
	return cmd
}

func printBuildsTable(builds []codemagic.Build) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "ID\tSTATUS\tAPP_ID\tWORKFLOW\tINDEX\tCREATED_AT")
	for _, build := range builds {
		workflow := build.Workflow.ID
		if build.Workflow.Name != nil && *build.Workflow.Name != "" {
			workflow = *build.Workflow.Name
		}
		_, _ = fmt.Fprintf(
			w,
			"%s\t%s\t%s\t%s\t%s\t%s\n",
			build.ID,
			codemagic.NormalizeBuildStatus(build.Status),
			build.AppID,
			workflow,
			strconv.Itoa(build.Index),
			build.CreatedAt,
		)
	}
	_ = w.Flush()
}
