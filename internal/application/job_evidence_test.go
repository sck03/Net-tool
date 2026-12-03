package application_test

import (
	"slices"
	"testing"

	"networkworkbench/internal/domain"
)

func TestJobRetainsIntermediateSnapshotEvidence(t *testing.T) {
	for _, reset := range []bool{false, true} {
		f := setup(t, "comware5")
		p := plan(t, f, domain.Intent{Sysname: ptr("EVIDENCE")})
		if reset {
			var err error
			p, err = f.s.CreatePlan(f.d.ID, p.SnapshotID, domain.Intent{}, "reset", nil)
			if err != nil {
				t.Fatal(err)
			}
		}
		j := execute(t, f, p, !reset)
		if len(j.EvidenceSnapshotIDs) < 3 || !slices.Contains(j.EvidenceSnapshotIDs, j.AfterSnapshotID) {
			t.Fatalf("intermediate evidence lost: reset=%v job=%+v", reset, j)
		}
		for _, id := range j.EvidenceSnapshotIDs {
			if _, err := storedSnapshot(f.s, id); err != nil {
				t.Fatal("evidence not readable", err)
			}
		}
	}
}
