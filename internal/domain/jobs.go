package domain

type Event struct {
	Sequence int       `json:"sequence"`
	At       string    `json:"at"`
	Stage    JobStatus `json:"stage"`
	Step     int       `json:"step"`
	Message  string    `json:"message"`
	Effect   string    `json:"effect"`
}
type Job struct {
	RecordPending       bool           `json:"-"` // Overlay only; never persist a transient storage failure.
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
	Events              []Event        `json:"events"`
	EventCount          int            `json:"eventCount"`
}

func (j *Job) Event(stage JobStatus, step int, message, effect string) {
	j.EventCount = max(j.EventCount, len(j.Events)) + 1
	j.Events = append(j.Events, Event{j.EventCount, Now(), stage, step, message, effect})
	j.Status = stage
}
