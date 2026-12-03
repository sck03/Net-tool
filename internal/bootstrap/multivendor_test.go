package bootstrap

import (
	"context"
	"networkworkbench/internal/domain"
	"testing"
)

func TestMultiVendorReadOnlyWorkflow(t *testing.T) {
	r, err := Open(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for _, platform := range []string{"vrp5", "vrp8", "rgos11", "rgos12"} {
		t.Run(platform, func(t *testing.T) {
			d, err := r.Service.SaveDevice(domain.Device{Name: platform, Platform: platform, Endpoints: []domain.Endpoint{{Kind: "sim"}}}, domain.ID())
			if err != nil {
				t.Fatal(err)
			}
			snap, err := r.Service.Connect(context.Background(), d.ID, d.Endpoints[0].ID, domain.Credentials{})
			if err != nil || snap.Complete {
				t.Fatalf("%+v %v", snap, err)
			}
			queries, err := r.App.ReadCommands(d.ID)
			if err != nil || len(queries) < 10 {
				t.Fatal(err)
			}
			for _, q := range queries {
				if _, err := r.Service.RunQuery(context.Background(), d.ID, q); err != nil {
					t.Fatal(q, err)
				}
			}
			for _, q := range []string{"reboot", "save", "show version;reload", "display version\nreboot"} {
				if _, err := r.Service.RunQuery(context.Background(), d.ID, q); err == nil {
					t.Fatal("unsafe query accepted")
				}
			}
			snap, err = r.Service.Collect(context.Background(), d.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := r.Service.CreatePlan(d.ID, snap.ID, domain.Intent{}, "change", nil); err == nil {
				t.Fatal("plan allowed")
			}
			if _, err := r.Service.CreatePlan(d.ID, snap.ID, domain.Intent{}, "reset", nil); err == nil {
				t.Fatal("reset allowed")
			}
			sessions, err := r.Service.Sessions()
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range sessions {
				if s.DeviceID == d.ID && len(s.Capabilities) == 0 {
					t.Fatal("missing capabilities without serial")
				}
			}
			if err := r.Service.Disconnect(d.ID); err != nil {
				t.Fatal(err)
			}
		})
	}
	if _, err := r.Service.SaveDevice(domain.Device{Name: "unknown", Platform: "unknown", Endpoints: []domain.Endpoint{{Kind: "sim"}}}, domain.ID()); err == nil {
		t.Fatal("unknown platform accepted")
	}
}
