//go:build windows

package vault

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestDPAPIKeyRoundtripAndMissingKeyGuard(t *testing.T) {
	dir := t.TempDir()
	key, err := LoadKey(dir)
	if err != nil {
		t.Fatal(err)
	}
	again, err := LoadKey(dir)
	if err != nil || !bytes.Equal(key, again) {
		t.Fatal("DPAPI roundtrip failed", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "key.dpapi"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, key) {
		t.Fatal("data key stored as plaintext")
	}
	other := t.TempDir()
	if err = os.WriteFile(filepath.Join(other, "metadata.db"), []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = LoadKey(other); err == nil {
		t.Fatal("generated replacement for missing database key")
	}
}
