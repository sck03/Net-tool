package storage

import (
	"encoding/json"

	"networkworkbench/internal/domain"
)

// Only opaque IDs and recovery timestamps enter this derived index. It is
// rebuilt from authenticated bodies on import, and committed with each owner.
func syncReferences(db recordWriter, kind, id string, body []byte) error {
	if kind != "device" && kind != "plan" && kind != "job" {
		return nil
	}
	type reference struct{ kind, id string }
	var refs []reference
	add := func(kind, id string) {
		if id != "" {
			refs = append(refs, reference{kind, id})
		}
	}
	switch kind {
	case "device":
		var d domain.Device
		if err := json.Unmarshal(body, &d); err != nil {
			return err
		}
		for _, endpoint := range d.Endpoints {
			add("secret", endpoint.CredentialRef)
		}
	case "plan":
		var p domain.Plan
		if err := json.Unmarshal(body, &p); err != nil {
			return err
		}
		add("snapshot", p.SnapshotID)
		add("session", p.SessionID)
		if p.Intent.SSH != nil {
			add("secret", p.Intent.SSH.SecretRef)
		}
		for _, step := range p.Steps {
			add("secret", step.SecretRef)
		}
	case "job":
		var j domain.Job
		if err := json.Unmarshal(body, &j); err != nil {
			return err
		}
		add("plan", j.PlanID)
		add("snapshot", j.AfterSnapshotID)
		for _, snapshot := range j.EvidenceSnapshotIDs {
			add("snapshot", snapshot)
		}
		start, end := "", ""
		if j.FinishedAt == "" || j.Status == "recovery_required" {
			start, end = j.At, j.FinishedAt
		}
		if _, err := db.Exec("UPDATE records SET observed_from=?,observed_until=? WHERE kind='job' AND id=?", start, end, id); err != nil {
			return err
		}
	}
	if _, err := db.Exec("DELETE FROM record_refs WHERE kind=? AND id=?", kind, id); err != nil {
		return err
	}
	for _, ref := range refs {
		if _, err := db.Exec("INSERT OR IGNORE INTO record_refs VALUES(?,?,?,?)", kind, id, ref.kind, ref.id); err != nil {
			return err
		}
	}
	return nil
}
