// shellcheck for the fork's own shell scripts. Replaces the shellcheck job of
// the archived GitHub workflow tests.yml (GitHub test runs are off since
// 10.12.2026). Skipped where shellcheck is not installed (Mac Mini); the
// script itself only runs on the MacBook, where shellcheck is installed.
package automation

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// shellcheck checks a script in bash mode. bumblebee-scan is a zsh script,
// shellcheck knows no zsh; the constructs it uses behave the same in both.
func shellcheck(t *testing.T, path string) (string, error) {
	t.Helper()
	out, err := exec.Command("shellcheck", "--shell=bash", path).CombinedOutput()
	return string(out), err
}

func needShellcheck(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("shellcheck"); err != nil {
		t.Skip("shellcheck not installed")
	}
}

func TestScanScriptPassesShellcheck(t *testing.T) {
	needShellcheck(t)
	if out, err := shellcheck(t, "bumblebee-scan"); err != nil {
		t.Fatalf("shellcheck found problems in bumblebee-scan:\n%s", out)
	}
}

func TestShellcheckReportsBrokenScript(t *testing.T) {
	needShellcheck(t)
	bad := filepath.Join(t.TempDir(), "bad")
	if err := os.WriteFile(bad, []byte("#!/bin/bash\nrm -rf $DIR/*\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := shellcheck(t, bad); err == nil {
		t.Fatalf("shellcheck accepted an unquoted rm -rf:\n%s", out)
	}
}
