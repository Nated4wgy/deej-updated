package util

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInterfaceTheme(t *testing.T) {
	dir := t.TempDir()
	if InterfaceTheme(dir) != "" {
		t.Fatal("unexpected saved theme")
	}
	for _, mode := range []string{"dark", "light", "light"} {
		if err := SaveInterfaceTheme(dir, mode); err != nil || InterfaceTheme(dir) != mode {
			t.Fatal(mode, err)
		}
	}
	if SaveInterfaceTheme(dir, "unknown") == nil || InterfaceTheme(dir) != "light" {
		t.Fatal("invalid preference replaced saved theme")
	}
	if err := os.WriteFile(filepath.Join(dir, ".deej-theme"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if InterfaceTheme(dir) != "" {
		t.Fatal("invalid preference loaded")
	}
}
