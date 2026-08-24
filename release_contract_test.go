package cmg_test

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestPullRequestCIContract(t *testing.T) {
	workflow := readRepoFile(t, ".github/workflows/ci.yml")
	for _, required := range []string{"pull_request:", "push:", "main", "go test ./..."} {
		if !strings.Contains(workflow, required) {
			t.Errorf("CI workflow is missing %q", required)
		}
	}
}

func TestReleaseConfigurationContainsBothBinariesChecksumsAndHomebrew(t *testing.T) {
	config := readRepoFile(t, ".goreleaser.yaml")
	for _, required := range []string{
		"id: codemagic", "binary: codemagic", "id: cmg", "binary: cmg",
		"checksums.txt", "homebrew-tap", `bin.install "codemagic"`, `bin.install "cmg"`,
	} {
		if !strings.Contains(config, required) {
			t.Errorf("GoReleaser configuration is missing %q", required)
		}
	}
}

func TestReleaseWorkflowRunsTestsAndPublishesTags(t *testing.T) {
	workflow := readRepoFile(t, ".github/workflows/release.yml")
	for _, required := range []string{`- "v*"`, "go test ./...", "release --clean", "HOMEBREW_TAP_TOKEN"} {
		if !strings.Contains(workflow, required) {
			t.Errorf("release workflow is missing %q", required)
		}
	}
}

func TestPublishedInstallerSmokeWorkflowCoversSupportedPlatforms(t *testing.T) {
	workflow := readRepoFile(t, ".github/workflows/install-smoke.yml")
	for _, required := range []string{
		"ubuntu-latest", "macos-latest", "windows-latest",
		"release_e2e", "brew install", "CMG_E2E_VERSION",
	} {
		if !strings.Contains(workflow, required) {
			t.Errorf("installer smoke workflow is missing %q", required)
		}
	}
}

func TestInstallersMatchReleaseArchiveAndBinaryNames(t *testing.T) {
	unix := readRepoFile(t, "install.sh")
	for _, required := range []string{
		`cmg_${version#v}_${os}_${arch}.tar.gz`,
		`$INSTALL_DIR/codemagic`, `$INSTALL_DIR/cmg`,
	} {
		if !strings.Contains(unix, required) {
			t.Errorf("Unix installer is missing %q", required)
		}
	}
	info, err := os.Stat("install.sh")
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
		t.Error("install.sh is not executable")
	}

	powershell := readRepoFile(t, "install.ps1")
	for _, required := range []string{
		`cmg_$($version.TrimStart('v'))_${os}_${arch}.zip`,
		"codemagic.exe", "cmg.exe",
	} {
		if !strings.Contains(powershell, required) {
			t.Errorf("PowerShell installer is missing %q", required)
		}
	}
}

func readRepoFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}
