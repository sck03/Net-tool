package bridge

import (
	"encoding/json"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestPlanPresentationRedactsWithoutChangingExecutableDigest(t *testing.T) {
	description := "password SYNTHETIC-ONLY-123"
	p := domain.Plan{Diff: []domain.Diff{{Before: description}}, Intent: domain.Intent{Interfaces: []domain.InterfaceChange{{Name: "GE1", Description: &description}}}, Steps: []domain.Step{{Command: description}}}
	p.Seal()
	view := redactPlan(p)
	body, _ := json.Marshal(view)
	if strings.Contains(string(body), "SYNTHETIC-ONLY-123") {
		t.Fatal("secret reached plan presentation")
	}
	if !p.ValidDigest(view.Digest) || p.Diff[0].Before != description || *p.Intent.Interfaces[0].Description != description {
		t.Fatal("presentation changed executable plan")
	}
}

func TestRedactedSnapshotOwnsMutableFields(t *testing.T) {
	original := domain.Snapshot{
		Raw: "password cipher SECRET", Main: domain.ConfigFile{Raw: "community SECRET"},
		Backup: domain.ConfigFile{Raw: "secret SECRET"}, StartupRaw: "password SECRET",
		Problems: []string{"password SECRET"},
		State: domain.State{
			Unknown: []string{"password SECRET"}, SSHUsers: []string{"operator"},
			VLANs: map[int]string{10: "Office"}, Routes: []domain.Route{{Prefix: "192.0.2.0/24"}},
			Interfaces: map[string]domain.Interface{"GE1": {Description: "password SECRET", Unknown: []string{"secret SECRET"}, Allowed: []int{10}}},
		},
	}
	redacted := redactSnapshot(original.View())
	for _, value := range []string{redacted.Problems[0], redacted.State.Unknown[0], redacted.State.Interfaces["GE1"].Unknown[0], redacted.State.Interfaces["GE1"].Description} {
		if strings.Contains(value, "SECRET") {
			t.Fatal("secret reached the UI", value)
		}
	}
	redacted.State.VLANs[10] = "Changed"
	redacted.State.Routes[0].Prefix = "changed"
	redacted.State.SSHUsers[0] = "changed"
	redacted.State.Interfaces["GE1"].Allowed[0] = 20
	if original.State.VLANs[10] != "Office" || original.State.Routes[0].Prefix != "192.0.2.0/24" || original.State.SSHUsers[0] != "operator" || original.State.Interfaces["GE1"].Allowed[0] != 10 || original.State.Interfaces["GE1"].Unknown[0] != "secret SECRET" || original.State.Unknown[0] != "password SECRET" || original.Problems[0] != "password SECRET" {
		t.Fatal("UI redaction or mutations changed the stored snapshot")
	}
}

func TestSnapshotViewDoesNotExposeRawFields(t *testing.T) {
	snapshot := domain.Snapshot{Raw: "PRIVATE", Main: domain.ConfigFile{Raw: "PRIVATE"}, StartupRaw: "PRIVATE"}
	body, err := json.Marshal(redactSnapshot(snapshot.View()))
	if err != nil || strings.Contains(string(body), "PRIVATE") || strings.Contains(string(body), `"raw"`) || strings.Contains(string(body), `"startupRaw"`) {
		t.Fatalf("configuration leaked into structured view: %s %v", body, err)
	}
}
