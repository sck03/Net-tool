//go:build windows

package vault

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"golang.org/x/sys/windows"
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

func TestRejectedDirectoryPreservesPermissionsAndContents(t *testing.T) {
	for _, name := range []string{"metadata.db", "unrelated.txt", "key.dpapi"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, name)
			original := []byte("fixture invalid database, key or unrelated document")
			if err := os.WriteFile(path, original, 0600); err != nil {
				t.Fatal(err)
			}
			before, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = LoadKey(dir); err == nil {
				t.Fatal("invalid directory accepted")
			}
			after, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
			if err != nil {
				t.Fatal(err)
			}
			if before.String() != after.String() {
				t.Fatal("rejected startup changed directory ACL or inheritance")
			}
			files, err := os.ReadDir(dir)
			if err != nil || len(files) != 1 {
				t.Fatal("rejected startup changed contents", files, err)
			}
			body, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(body, original) {
				t.Fatal("original file changed", err)
			}
		})
	}
}

func TestKeyReopensWithWebviewCache(t *testing.T) {
	dir := t.TempDir()
	key, err := LoadKey(dir)
	if err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(dir, "webview2", "EBWebView", "Default")
	if err := os.MkdirAll(cache, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(cache, "Preferences")
	if err := os.WriteFile(path, []byte("fixture browser preferences"), 0600); err != nil {
		t.Fatal(err)
	}
	again, err := LoadKey(dir)
	if err != nil || !bytes.Equal(key, again) {
		t.Fatal("desktop cannot reopen after WebView2 creates its cache", err)
	}
	if body, err := os.ReadFile(path); err != nil || string(body) != "fixture browser preferences" {
		t.Fatal("browser cache changed during startup", err)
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
