//go:build windows

package vault

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sync"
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

func TestKeyPublicationFailureLeavesNoFinalOrTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "key.dpapi")
	failure := errors.New("injected partial write or sync failure")
	if err := publishKey(path, func(file *os.File) error {
		_, _ = file.Write([]byte("partial"))
		return failure
	}); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 {
		t.Fatal("failed creation left files", files, err)
	}
	if _, err := LoadKey(dir); err != nil {
		t.Fatal("failed creation blocked next startup", err)
	}
}

func TestConcurrentFirstLaunchUsesOneKey(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup
	keys := make([][]byte, 8)
	for i := range keys {
		wg.Go(func() {
			key, err := LoadKey(dir)
			if err != nil {
				t.Error(err)
				return
			}
			keys[i] = key
		})
	}
	wg.Wait()
	for _, key := range keys {
		if len(key) != 32 || !bytes.Equal(key, keys[0]) {
			t.Fatal("launches used different keys")
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != "key.dpapi" {
		t.Fatal(files, err)
	}
}
