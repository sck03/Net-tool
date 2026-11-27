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
