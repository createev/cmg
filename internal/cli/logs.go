package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"codemagic/internal/codemagic"

	"github.com/spf13/cobra"
)

func NewLogsCmd(opts *RootOptions) *cobra.Command {
	var teamID string
	var follow bool
	var outputPath string
	var interval time.Duration
	var timeout time.Duration

	logsCmd := &cobra.Command{
		Use:   "logs <build_id>",
		Short: "Fetch build logs",
		Args:  cobra.ExactArgs(1),
		Example: "  codemagic logs <build_id> --team <team_id>\n" +
			"  codemagic logs <build_id> --team <team_id> --follow --output build.log",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(opts)
			if err != nil {
				return err
			}
			if teamID == "" {
				return fmt.Errorf("--team is required")
			}

			buildID := args[0]
			if follow {
				if interval <= 0 {
					interval = 5 * time.Second
				}
				if timeout <= 0 {
					timeout = 30 * time.Minute
				}

				ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
				defer cancel()

				if err := waitForTerminalBuild(ctx, client, teamID, buildID, interval); err != nil {
					if errors.Is(err, context.DeadlineExceeded) {
						return WithExitCode(ExitTimeout, fmt.Errorf("logs follow timeout after %s", timeout))
					}
					return err
				}
			}

			logURL, err := client.GetBuildLogURL(cmd.Context(), teamID, buildID)
			if err != nil {
				return err
			}
			content, err := client.Download(cmd.Context(), logURL)
			if err != nil {
				return err
			}

			if outputPath != "" {
				if err := os.WriteFile(outputPath, content, 0o644); err != nil {
					return fmt.Errorf("write output file %s: %w", outputPath, err)
				}
			}

			_, _ = os.Stdout.Write(content)
			if len(content) > 0 && content[len(content)-1] != '\n' {
				_, _ = fmt.Fprintln(os.Stdout)
			}
			return nil
		},
	}

	logsCmd.Flags().StringVar(&teamID, "team", "", "Team ID")
	logsCmd.Flags().BoolVar(&follow, "follow", false, "Poll build status until terminal state before downloading logs")
	logsCmd.Flags().StringVar(&outputPath, "output", "", "Write logs to file")
	logsCmd.Flags().DurationVar(&interval, "interval", 5*time.Second, "Polling interval for --follow")
	logsCmd.Flags().DurationVar(&timeout, "timeout", 30*time.Minute, "Maximum follow duration")

	logsCmd.AddCommand(newLogsURLCmd(opts))
	return logsCmd
}

func newLogsURLCmd(opts *RootOptions) *cobra.Command {
	var teamID string

	cmd := &cobra.Command{
		Use:   "url <build_id>",
		Short: "Get build log URL",
		Args:  cobra.ExactArgs(1),
		Example: "  codemagic logs url <build_id> --team <team_id>",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(opts)
			if err != nil {
				return err
			}
			if teamID == "" {
				return fmt.Errorf("--team is required")
			}

			logURL, err := client.GetBuildLogURL(cmd.Context(), teamID, args[0])
			if err != nil {
				return err
			}
			fmt.Println(logURL)
			return nil
		},
	}

	cmd.Flags().StringVar(&teamID, "team", "", "Team ID")
	return cmd
}

func waitForTerminalBuild(ctx context.Context, client *codemagic.Client, teamID, buildID string, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		build, err := client.GetBuild(ctx, teamID, buildID)
		if err != nil {
			return err
		}
		status := codemagic.NormalizeBuildStatus(build.Status)
		fmt.Printf("%s status=%s\n", build.ID, status)
		if codemagic.IsTerminalBuildStatus(status) {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
