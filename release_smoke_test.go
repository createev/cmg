//go:build release_e2e

package cmg_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPublishedInstallerFromCleanDirectory(t *testing.T) {
	version := os.Getenv("CMG_E2E_VERSION")
	if version == "" {
		t.Skip("set CMG_E2E_VERSION to a published tag, for example v0.1.0")
	}
	installDir := filepath.Join(t.TempDir(), "bin")

	var command *exec.Cmd
	if runtime.GOOS == "windows" {
		command = exec.Command("pwsh", "-NoProfile", "-File", "install.ps1")
	} else {
		command = exec.Command("sh", "install.sh")
	}
	command.Env = append(os.Environ(), "VERSION="+version, "INSTALL_DIR="+installDir)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("installer failed: %v\n%s", err, output)
	}

	binary := filepath.Join(installDir, "codemagic")
	alias := filepath.Join(installDir, "cmg")
	if runtime.GOOS == "windows" {
		binary += ".exe"
		alias += ".exe"
	}
	for _, path := range []string{binary, alias} {
		if output, err := exec.Command(path, "--version").CombinedOutput(); err != nil {
			t.Errorf("%s --version failed: %v\n%s", path, err, output)
		}
	}
}
