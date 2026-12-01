package application_test

import (
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestDescriptionCanonicalizationPersistsAndVerifies(t *testing.T) {
	for _, platform := range []string{"comware5", "comware7"} {
		t.Run(platform, func(t *testing.T) {
			f := setup(t, platform)
			name := "GigabitEthernet1/0/1"
			if platform == "comware7" {
				name = "GigabitEthernet0/0"
			}
			for _, text := range []string{"Office-01 ", " Office-02", "Office-03\u3000\u00a0", "   "} {
				wanted := strings.TrimRight(text, " \u3000\u00a0")
				intent := domain.Intent{Interfaces: []domain.InterfaceChange{{Name: name, Description: ptr(text)}}}
				p := plan(t, f, intent)
				if *intent.Interfaces[0].Description != text || *p.Intent.Interfaces[0].Description != wanted {
					t.Fatalf("canonicalization mutated input or missed the stored intent: %+v", p.Intent)
				}
				stored, err := f.s.Plan(p.ID)
				if err != nil || *stored.Intent.Interfaces[0].Description != wanted || !stored.ValidDigest(p.Digest) {
					t.Fatalf("canonical intent not sealed and stored: %v", err)
				}
				j := execute(t, f, p, true)
				if j.Status != "persisted" || j.Verified != "configuration_passed" || j.Persisted != "confirmed" {
					t.Fatalf("description %q failed readback/save: %+v", text, j)
				}
				snapshot, err := f.s.SnapshotView(j.AfterSnapshotID)
				if err != nil || snapshot.State.Interfaces[name].Description != wanted {
					t.Fatalf("description %q readback mismatch: %v", text, err)
				}
				if again := plan(t, f, intent); len(again.Diff) != 0 {
					t.Fatalf("normalized description is not idempotent: %+v", again.Diff)
				}
			}
		})
	}
}
