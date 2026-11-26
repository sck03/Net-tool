package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPortableDirectory(t *testing.T) {
	base := filepath.Join(t.TempDir(), "便携 工具")
	if err := os.MkdirAll(base, 0700); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(base, "NetWorkbench.exe")
	got, err := DesktopDirectory("", exe)
	if err != nil || got != DefaultDirectory() {
		t.Fatalf("ordinary build: %q %v", got, err)
	}
	if err = os.WriteFile(filepath.Join(base, "portable.txt"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	got, err = DesktopDirectory("", exe)
	if err != nil || got != filepath.Join(base, "data") {
		t.Fatalf("portable: %q %v", got, err)
	}
	explicit := t.TempDir()
	got, err = DesktopDirectory(explicit, exe)
	if err != nil || got != explicit {
		t.Fatalf("explicit override: %q %v", got, err)
	}
}
