package storage

import (
	"networkworkbench/internal/domain"
	"testing"
)

func TestRecoveryPreservesIndependentPersistenceEvidence(t *testing.T) {
	for _, state := range []domain.PersistedState{"not_requested", "not_attempted", "unknown", "confirmed"} {
		j := domain.Job{Applied: "partial", Verified: "configuration_passed", Persisted: state, SaveRequested: state != "not_requested"}
		recoverJob(&j)
		if j.Persisted != state || j.Status != "recovery_required" {
			t.Fatalf("save evidence overwritten: %+v", j)
		}
	}
}
