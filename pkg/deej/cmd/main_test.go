package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCrashVersion(t *testing.T) {
	for _, tc := range []struct{ version, commit, want string }{
		{"v1.2.0", "abc", "v1.2.0-abc"}, {"abc", "abc", "abc"}, {"dev-abc", "abc", "dev-abc"},
		{"development", "", "development"}, {"v1.2.0", "", "v1.2.0"}, {"", "abc", "abc"},
	} {
		if got := crashVersion(tc.version, tc.commit); got != tc.want {
			t.Errorf("crashVersion(%q,%q) = %q, want %q", tc.version, tc.commit, got, tc.want)
		}
	}
}

func TestMissingConfigDirectory(t *testing.T) {
	if path := os.Getenv("DEEJ_TEST_MISSING_DIR"); path != "" {
		os.Args = []string{os.Args[0], "--check-config", "--config", path}
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestMissingConfigDirectory$")
	cmd.Env = append(os.Environ(), "DEEJ_TEST_MISSING_DIR="+filepath.Join(t.TempDir(), "missing", "config.yaml"))
	out, err := cmd.CombinedOutput()
	if err == nil || cmd.ProcessState.ExitCode() != 1 || !bytes.Contains(out, []byte("open config directory")) || bytes.Contains(out, []byte("panic:")) {
		t.Fatalf("startup error: %v %s", err, out)
	}
}
