package daemon

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestEnvironmentOmitsDisabledEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	t.Setenv("KERO_CONFIG", path)
	if err := os.WriteFile(path, []byte("env = KERO_TEST_CHOICE=first\nenv = KERO_TEST_CHOICE=second\nenv-disabled = KERO_TEST_DISABLED=value\n"), 0600); err != nil {
		t.Fatal(err)
	}
	d := &Daemon{dir: t.TempDir()}
	env := d.environment("session", "pane", "sh", nil)
	if !slices.Contains(env, "KERO_TEST_CHOICE=second") || slices.Contains(env, "KERO_TEST_CHOICE=first") || slices.Contains(env, "KERO_TEST_DISABLED=value") {
		t.Fatalf("configured environment does not follow enabled entries")
	}
}
