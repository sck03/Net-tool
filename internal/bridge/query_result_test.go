package bridge_test

import (
	"networkworkbench/internal/bootstrap"
	"networkworkbench/internal/domain"
	"testing"
)

func TestQueryResultOwnershipAndRelease(t *testing.T) {
	runtime, err := bootstrap.Open(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	d, err := runtime.App.SaveDevice(domain.Device{Name: "Query", Platform: "comware7", Endpoints: []domain.Endpoint{{Kind: "sim"}}}, domain.ID())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.App.Connect(d.ID, d.Endpoints[0].ID, domain.Credentials{}); err != nil {
		t.Fatal(err)
	}
	first, err := runtime.App.RunQuery(d.ID, "display version")
	if err != nil || first.ID == "" || first.Content.Text == "" {
		t.Fatal(first, err)
	}
	second, err := runtime.App.RunQuery(d.ID, "display version")
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.App.ReleaseQuery(second.ID)
	runtime.App.ReleaseQuery(first.ID)
	if _, err := runtime.App.QueryPage(first.ID, 1); err == nil {
		t.Fatal("superseded query is still available")
	}
	page, err := runtime.App.QueryPage(second.ID, 1)
	if err != nil || page != second.Content {
		t.Fatal("old release cleared newer result", page, err)
	}
	for _, n := range []int{0, 2} {
		if _, err := runtime.App.QueryPage(second.ID, n); err == nil {
			t.Fatal("invalid query page accepted", n)
		}
	}
	runtime.App.ReleaseQuery(second.ID)
	if _, err := runtime.App.QueryPage(second.ID, 1); err == nil {
		t.Fatal("released result still available")
	}
}
