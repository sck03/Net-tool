package application_test

import (
	"context"
	"testing"

	"networkworkbench/internal/domain"
)

func TestFailedMutationInvalidatesBaseline(t *testing.T) {
	for _, fault := range []string{"command", "reboot"} {
		t.Run(fault, func(t *testing.T) {
			f := setup(t, "comware5")
			kind := "change"
			intent := domain.Intent{Sysname: ptr("CHANGED")}
			if fault == "reboot" {
				kind, intent = "reset", domain.Intent{}
			}
			p, err := f.s.CreatePlan(f.d.ID, f.snap.ID, intent, kind, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := f.sim.Fault(f.d.ID, fault); err != nil {
				t.Fatal(err)
			}
			j := execute(t, f, p, false)
			if j.Error == "" {
				t.Fatalf("fault did not interrupt execution: %+v", j)
			}
			infos, err := f.s.Sessions()
			if err != nil || len(infos) != 1 || infos[0].LatestSnapshotID != "" {
				t.Fatalf("uncertain mutation kept a planning baseline: %+v, %v", infos, err)
			}
			// The simulator remains readable: a deliberate fresh collection restores
			// planning, without deleting the historical preflight evidence.
			snap, err := f.s.Collect(context.Background(), f.d.ID)
			if err != nil {
				t.Fatal(err)
			}
			infos, err = f.s.Sessions()
			if err != nil || infos[0].LatestSnapshotID != snap.ID {
				t.Fatalf("fresh collection did not restore baseline: %+v, %v", infos, err)
			}
		})
	}
}
