package bridge

import (
	"os"
	"reflect"
	"regexp"
	"testing"
)

// The generator checks field/signature drift. Also keep the simulator allowlist
// exhaustive so native-only methods cannot accidentally disappear in review UI.
func TestReviewAllowlistMatchesBridge(t *testing.T) {
	source, err := os.ReadFile("../../cmd/review/main.go")
	if err != nil {
		t.Fatal(err)
	}
	app := reflect.TypeFor[*App]()
	for i := 0; i < app.NumMethod(); i++ {
		name := app.Method(i).Name
		if !regexp.MustCompile("\"" + name + "\"").Match(source) {
			t.Errorf("%s missing from review allowlist", name)
		}
	}
}

func TestFrontendCallsCoverBridge(t *testing.T) {
	source, err := os.ReadFile("../../frontend/src/shared/api.ts")
	if err != nil {
		t.Fatal(err)
	}
	calls := map[string]bool{}
	app := reflect.TypeFor[*App]()
	for _, match := range regexp.MustCompile(`call\("([A-Za-z]+)"`).FindAllSubmatch(source, -1) {
		name := string(match[1])
		calls[name] = true
		if _, ok := app.MethodByName(name); !ok {
			t.Errorf("frontend calls absent bridge method %s", name)
		}
	}
	for i := 0; i < app.NumMethod(); i++ {
		name := app.Method(i).Name
		if !calls[name] {
			t.Errorf("bridge method %s lacks frontend adaptation", name)
		}
	}
}
