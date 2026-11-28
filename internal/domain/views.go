package domain

import "strings"

// SnapshotView contains structured evidence only. Configuration text is fetched
// separately, one source at a time, and never crosses the bridge implicitly.
type SnapshotView struct {
	ID                     string         `json:"id"`
	DeviceID               string         `json:"deviceId"`
	Identity               Identity       `json:"identity"`
	At                     string         `json:"at"`
	Main                   ConfigFileInfo `json:"main"`
	Backup                 ConfigFileInfo `json:"backup"`
	State                  State          `json:"state"`
	Complete               bool           `json:"complete"`
	Problems               []string       `json:"problems"`
	Fingerprint            string         `json:"fingerprint"`
	RestoreScope           string         `json:"restoreScope"`
	RunningDiffersFromMain bool           `json:"runningDiffersFromMain"`
}

type ConfigFileInfo struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

func (s Snapshot) View() SnapshotView {
	return SnapshotView{
		ID: s.ID, DeviceID: s.DeviceID, Identity: s.Identity, At: s.At,
		Main:   ConfigFileInfo{Path: s.Main.Path, Status: s.Main.Status},
		Backup: ConfigFileInfo{Path: s.Backup.Path, Status: s.Backup.Status},
		State:  s.State, Complete: s.Complete, Problems: s.Problems,
		Fingerprint: s.Fingerprint, RestoreScope: s.RestoreScope,
		RunningDiffersFromMain: s.Main.Status == "complete" && strings.TrimSpace(s.Main.Raw) != strings.TrimSpace(s.Raw),
	}
}

// JobSummary is the status/history read model. Events have their own bounded API.
type JobSummary struct {
	RecordPending       bool           `json:"recordPending"`
	SaveRequested       bool           `json:"saveRequested"`
	ID                  string         `json:"id"`
	PlanID              string         `json:"planId"`
	DeviceID            string         `json:"deviceId"`
	RequestID           string         `json:"requestId"`
	Kind                string         `json:"kind"`
	Status              JobStatus      `json:"status"`
	Applied             AppliedState   `json:"applied"`
	Verified            VerifiedState  `json:"verified"`
	Persisted           PersistedState `json:"persisted"`
	At                  string         `json:"at"`
	FinishedAt          string         `json:"finishedAt"`
	Error               string         `json:"error"`
	Recovery            string         `json:"recovery"`
	AfterSnapshotID     string         `json:"afterSnapshotId"`
	EvidenceSnapshotIDs []string       `json:"evidenceSnapshotIds,omitempty"`
	EventCount          int            `json:"eventCount"`
}

func (j Job) Summary() JobSummary {
	return JobSummary{
		RecordPending: j.RecordPending, SaveRequested: j.SaveRequested, ID: j.ID, PlanID: j.PlanID,
		DeviceID: j.DeviceID, RequestID: j.RequestID, Kind: j.Kind,
		Status: j.Status, Applied: j.Applied, Verified: j.Verified, Persisted: j.Persisted,
		At: j.At, FinishedAt: j.FinishedAt, Error: j.Error, Recovery: j.Recovery,
		AfterSnapshotID: j.AfterSnapshotID, EvidenceSnapshotIDs: j.EvidenceSnapshotIDs,
		EventCount: j.EventCount,
	}
}

type EventPage struct {
	Items []Event `json:"items"`
	Next  int     `json:"next"`
	Total int     `json:"total"`
}
