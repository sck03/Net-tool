package bootstrap

import (
	"context"
	"slices"
	"testing"

	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/domain"
)

func TestRuntimeUsesExactFamilyQueryAllowlist(t *testing.T) {
	runtime, err := Open(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	for _, family := range commands.Families() {
		d, err := runtime.Service.SaveDevice(domain.Device{Name: family.ID, Platform: family.ID, Endpoints: []domain.Endpoint{{Kind: "sim"}}}, domain.ID())
		if err != nil {
			t.Fatal(err)
		}
		got, err := runtime.App.ReadCommands(d.ID)
		if err != nil || !slices.Equal(got, commands.Queries(family.ID)) {
			t.Fatalf("%s runtime/catalog divergence: %v %v", family.ID, got, err)
		}
		if family.ID == "comware5" {
			if _, err := runtime.Service.Connect(context.Background(), d.ID, d.Endpoints[0].ID, domain.Credentials{}); err != nil {
				t.Fatal(err)
			}
			if _, err := runtime.Service.RunQuery(context.Background(), d.ID, "display nat session"); err == nil {
				t.Fatal("Comware 5 inherited an MSR7-only query")
			}
		}
	}
}
