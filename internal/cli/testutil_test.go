package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type cliTestResult struct {
	stdout string
	stderr string
	err    error
	code   int
}

func runTestCLI(t *testing.T, args ...string) cliTestResult {
	t.Helper()

	stdoutReader, stdoutWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stderrReader, stderrWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	originalStdout := os.Stdout
	originalStderr := os.Stderr
	os.Stdout = stdoutWriter
	os.Stderr = stderrWriter

	cmd := NewRootCmd()
	cmd.SetArgs(args)
	execErr := cmd.Execute()
	if execErr != nil {
		_, _ = fmt.Fprintln(os.Stderr, execErr)
	}

	_ = stdoutWriter.Close()
	_ = stderrWriter.Close()
	os.Stdout = originalStdout
	os.Stderr = originalStderr

	stdout, readStdoutErr := io.ReadAll(stdoutReader)
	stderr, readStderrErr := io.ReadAll(stderrReader)
	_ = stdoutReader.Close()
	_ = stderrReader.Close()
	if readStdoutErr != nil {
		t.Fatal(readStdoutErr)
	}
	if readStderrErr != nil {
		t.Fatal(readStderrErr)
	}

	return cliTestResult{
		stdout: string(stdout),
		stderr: string(stderr),
		err:    execErr,
		code:   ResolveExitCode(execErr),
	}
}

func isolatedCLIEnv(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("CODEMAGIC_TOKEN", "")
	t.Setenv("CODEMAGIC_TEAM_ID", "")
}

func apiArgs(serverURL string, command ...string) []string {
	args := []string{"--api-url", serverURL, "--token", "test-token"}
	return append(args, command...)
}

func writeTestConfig(t *testing.T, token, teamID string) {
	t.Helper()
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		t.Fatal("XDG_CONFIG_HOME is not set")
	}
	path := filepath.Join(configDir, "codemagic", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	contents := "profiles:\n  default:\n"
	if token != "" {
		contents += "    token: " + token + "\n"
	}
	if teamID != "" {
		contents += "    team_id: " + teamID + "\n"
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func decodeSingleJSON(t *testing.T, raw string) map[string]any {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		t.Fatalf("stdout is not one JSON document: %v\nstdout:\n%s", err, raw)
	}
	return value
}

func decodeJSONArray(t *testing.T, raw string) []map[string]any {
	t.Helper()
	var value []map[string]any
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		t.Fatalf("stdout is not a JSON array: %v\nstdout:\n%s", err, raw)
	}
	return value
}
