//go:build e2e

package cli

import (
	"os"
	"testing"
)

func TestLiveMVPReadFlow(t *testing.T) {
	token := requireLiveEnv(t, "CODEMAGIC_TOKEN")
	teamID := requireLiveEnv(t, "CODEMAGIC_TEAM_ID")
	buildID := requireLiveEnv(t, "CMG_E2E_BUILD_ID")

	commands := [][]string{
		{"--token", token, "auth", "status"},
		{"--token", token, "--json", "apps", "list", "--team", teamID, "--limit", "5"},
		{"--token", token, "--json", "builds", "list", "--team", teamID, "--limit", "5"},
		{"--token", token, "--json", "builds", "get", buildID},
		{"--token", token, "logs", "url", buildID},
	}

	for _, command := range commands {
		result := runTestCLI(t, command...)
		if result.code != ExitSuccess {
			t.Fatalf("live command %v failed: code=%d err=%v stderr=%s", command, result.code, result.err, result.stderr)
		}
	}
}

func TestLiveMVPBuildControlFlow(t *testing.T) {
	if os.Getenv("CMG_E2E_ALLOW_MUTATION") != "1" {
		t.Skip("set CMG_E2E_ALLOW_MUTATION=1 to start and cancel real Codemagic builds")
	}
	token := requireLiveEnv(t, "CODEMAGIC_TOKEN")
	appID := requireLiveEnv(t, "CMG_E2E_APP_ID")
	workflowID := requireLiveEnv(t, "CMG_E2E_WORKFLOW_ID")
	branch := requireLiveEnv(t, "CMG_E2E_BRANCH")

	run := runTestCLI(t,
		"--token", token, "--json", "builds", "run",
		"--app", appID, "--workflow", workflowID, "--branch", branch,
	)
	if run.code != ExitSuccess {
		t.Fatalf("live builds run failed: code=%d err=%v stderr=%s", run.code, run.err, run.stderr)
	}
	startedID, _ := decodeSingleJSON(t, run.stdout)["build_id"].(string)
	if startedID == "" {
		t.Fatalf("live builds run returned no build_id: %s", run.stdout)
	}

	cancel := runTestCLI(t, "--token", token, "--json", "builds", "cancel", startedID)
	if cancel.code != ExitSuccess {
		t.Fatalf("live builds cancel failed: code=%d err=%v stderr=%s", cancel.code, cancel.err, cancel.stderr)
	}

	retry := runTestCLI(t, "--token", token, "--json", "builds", "retry", startedID)
	if retry.code != ExitSuccess {
		t.Fatalf("live builds retry failed: code=%d err=%v stderr=%s", retry.code, retry.err, retry.stderr)
	}
	retriedID, _ := decodeSingleJSON(t, retry.stdout)["build_id"].(string)
	if retriedID == "" {
		t.Fatalf("live builds retry returned no build_id: %s", retry.stdout)
	}

	watch := runTestCLI(t,
		"--token", token, "builds", "watch", retriedID,
		"--interval", "5s", "--timeout", "30m",
	)
	if watch.code != ExitSuccess {
		t.Fatalf("live builds watch failed: code=%d err=%v stderr=%s", watch.code, watch.err, watch.stderr)
	}

	logs := runTestCLI(t, "--token", token, "logs", retriedID, "--output", t.TempDir()+"/build.log")
	if logs.code != ExitSuccess {
		t.Fatalf("live logs failed: code=%d err=%v stderr=%s", logs.code, logs.err, logs.stderr)
	}
}

func requireLiveEnv(t *testing.T, key string) string {
	t.Helper()
	value := os.Getenv(key)
	if value == "" {
		t.Skipf("set %s to run live MVP tests", key)
	}
	return value
}
