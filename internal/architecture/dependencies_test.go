// Package architecture_test checks source imports, including inactive OS files.
package architecture_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Dependencies are exact package imports. New boundaries require an explicit review.
// The simulator intentionally reuses Comware parsing; production drivers do not
// depend on each other. The desktop bridge currently owns native utilities.
var allowed = map[string][]string{
	"domain":             {},
	"audit":              {"domain"},
	"ports":              {"domain"},
	"application":        {"domain", "ports"},
	"adapters/commands":  {},
	"adapters/discovery": {"domain", "ports", "adapters/commands"},
	"adapters/comware":   {"domain", "ports", "adapters/commands"},
	"adapters/readonly":  {"domain", "ports", "adapters/commands"},
	"adapters/simulator": {"domain", "ports", "adapters/commands", "adapters/comware", "session/terminal"},
	"session/cli":        {"domain"},
	"session/terminal":   {"domain"},
	"transport":          {"domain", "ports", "session/cli", "session/terminal", "go.bug.st/serial", "go.bug.st/serial/enumerator", "golang.org/x/crypto/ssh"},
	"storage":            {"domain", "ports", "github.com/gofrs/flock", "golang.org/x/crypto/argon2", "modernc.org/sqlite"},
	"vault":              {"golang.org/x/sys/windows"},
	"bridge":             {"domain", "application", "audit", "adapters/commands", "session/cli", "transport", "github.com/wailsapp/wails/v2/pkg/runtime"},
	"bootstrap":          {"domain", "ports", "application", "bridge", "adapters/commands", "adapters/comware", "adapters/discovery", "adapters/readonly", "adapters/simulator", "storage", "transport", "vault"},
}

func permitted(module, dependency string) bool {
	deps, known := allowed[module]
	if !known {
		return false
	}
	if local, ok := strings.CutPrefix(dependency, "networkworkbench/internal/"); ok {
		return slices.Contains(deps, local)
	}
	if strings.HasPrefix(dependency, "networkworkbench/") {
		return false
	}
	// Standard-library import paths have no dot in their first component.
	return !strings.Contains(strings.Split(dependency, "/")[0], ".") || slices.Contains(deps, dependency)
}

func TestProductionDependencyBoundaries(t *testing.T) {
	root := ".."
	count := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		module := filepath.ToSlash(rel)
		if _, ok := allowed[module]; !ok {
			t.Errorf("%s: module has no dependency rule", path)
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		count++
		for _, spec := range file.Imports {
			dependency, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if !permitted(module, dependency) {
				t.Errorf("%s imports forbidden dependency %s", path, dependency)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("no production files checked")
	}
	t.Logf("checked %d production files, including all OS variants", count)
}

func TestDependencyPolicyRejectsReverseAndVendorCoupling(t *testing.T) {
	for _, tc := range []struct {
		module, dependency string
		want               bool
	}{
		{"domain", "encoding/json", true},
		{"audit", "networkworkbench/internal/domain", true},
		{"audit", "networkworkbench/internal/storage", false},
		{"application", "networkworkbench/internal/ports", true},
		{"domain", "networkworkbench/internal/application", false},
		{"ports", "networkworkbench/internal/application", false},
		{"application", "networkworkbench/internal/bootstrap", false},
		{"application", "example.org/new-database", false},
		{"adapters/readonly", "networkworkbench/internal/adapters/comware", false},
		{"adapters/comware", "networkworkbench/internal/storage", false},
		{"adapters/simulator", "networkworkbench/internal/adapters/comware", true},
		{"transport", "networkworkbench/internal/application", false},
		{"new-module", "fmt", false},
	} {
		if got := permitted(tc.module, tc.dependency); got != tc.want {
			t.Errorf("%s -> %s: got %v, want %v", tc.module, tc.dependency, got, tc.want)
		}
	}
}
