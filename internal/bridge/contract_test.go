package bridge

import (
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestFrontendBridgeContractMatchesMethodsAndDTOs(t *testing.T) {
	contract, err := os.ReadFile("../../frontend/src/shared/contract.ts")
	if err != nil {
		t.Fatal(err)
	}
	methods := regexp.MustCompile(`(?ms)^  (\w+)\((.*?)\): Promise<`).FindAllStringSubmatch(string(contract), -1)
	typeOfApp := reflect.TypeFor[*App]()
	seen := map[string]bool{}
	for _, method := range methods {
		goMethod, ok := typeOfApp.MethodByName(method[1])
		if !ok {
			t.Errorf("frontend method %s has no Go binding", method[1])
			continue
		}
		params := strings.Trim(strings.TrimSpace(method[2]), ",")
		count := 0
		if params != "" {
			count = len(strings.Split(params, ","))
		}
		if count != goMethod.Type.NumIn()-1 {
			t.Errorf("%s argument count: frontend=%d Go=%d", method[1], count, goMethod.Type.NumIn()-1)
		}
		seen[method[1]] = true
	}
	for i := 0; i < typeOfApp.NumMethod(); i++ {
		if name := typeOfApp.Method(i).Name; !seen[name] {
			t.Errorf("Go method %s missing from frontend contract", name)
		}
	}
	types, err := os.ReadFile("../../frontend/src/shared/types.ts")
	if err != nil {
		t.Fatal(err)
	}
	for _, dto := range []reflect.Type{reflect.TypeFor[domain.Plan](), reflect.TypeFor[domain.Job](), reflect.TypeFor[domain.Snapshot]()} {
		body := regexp.MustCompile(`(?s)export interface ` + dto.Name() + ` \{(.*?)\n\}`).FindSubmatch(types)
		if len(body) != 2 {
			t.Fatalf("missing %s DTO", dto.Name())
		}
		fields := map[string]bool{}
		for _, field := range regexp.MustCompile(`(?m)^  (\w+)\??:`).FindAllSubmatch(body[1], -1) {
			fields[string(field[1])] = true
		}
		for i := 0; i < dto.NumField(); i++ {
			name := strings.Split(dto.Field(i).Tag.Get("json"), ",")[0]
			if !fields[name] {
				t.Errorf("%s.%s missing from UI DTO", dto.Name(), name)
			}
		}
	}
}
