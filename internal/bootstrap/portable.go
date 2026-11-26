package bootstrap

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// DesktopDirectory resolves portable data relative to the executable, never the cwd.
// An explicit directory always wins; ordinary builds retain their existing default.
func DesktopDirectory(explicit, executable string) (string, error) {
	if explicit != "" {
		return filepath.Abs(explicit)
	}
	base := filepath.Dir(executable)
	marker, err := os.Stat(filepath.Join(base, "portable.txt"))
	if errors.Is(err, os.ErrNotExist) {
		return DefaultDirectory(), nil
	}
	if err != nil {
		return "", err
	}
	if !marker.Mode().IsRegular() {
		return "", fmt.Errorf("portable.txt 必须是普通文件")
	}
	return filepath.Join(base, "data"), nil
}
