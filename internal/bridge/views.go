package bridge

import "networkworkbench/internal/domain"

// Presentation contracts are deliberately separate from stored execution and
// planning evidence. Adding an internal field does not expose it to the UI.
type PlanView struct {
	ID             string          `json:"id"`
	DeviceID       string          `json:"deviceId"`
	SnapshotID     string          `json:"snapshotId"`
	Identity       domain.Identity `json:"identity"`
	ProfileVersion string          `json:"profileVersion"`
	Kind           string          `json:"kind"`
	Diff           []domain.Diff   `json:"diff"`
	Steps          []PlanStep      `json:"steps"`
	Warnings       []string        `json:"warnings"`
	Executable     bool            `json:"executable"`
	BlockReason    string          `json:"blockReason"`
	Digest         string          `json:"digest"`
}

type PlanStep struct {
	Command string      `json:"command"`
	Purpose string      `json:"purpose"`
	Replies []PlanReply `json:"replies,omitempty"`
}

type PlanReply struct {
	Answer string `json:"answer"`
}

type SnapshotView struct {
	ID           string                `json:"id"`
	DeviceID     string                `json:"deviceId"`
	Identity     domain.Identity       `json:"identity"`
	At           string                `json:"at"`
	Main         domain.ConfigFileInfo `json:"main"`
	Backup       domain.ConfigFileInfo `json:"backup"`
	State        ResourceState         `json:"state"`
	Complete     bool                  `json:"complete"`
	Problems     []string              `json:"problems"`
	RestoreScope string                `json:"restoreScope"`
}

type ResourceState struct {
	Sysname    string                   `json:"sysname"`
	Interfaces map[string]InterfaceView `json:"interfaces"`
	VLANs      map[int]string           `json:"vlans"`
	Routes     []domain.Route           `json:"routes"`
	SSHUsers   []string                 `json:"sshUsers"`
	SSHEnabled bool                     `json:"sshEnabled"`
}

type InterfaceView struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Enabled      bool   `json:"enabled"`
	Mode         string `json:"mode"`
	AccessVLAN   int    `json:"accessVlan"`
	PVID         int    `json:"pvid"`
	Allowed      []int  `json:"allowed"`
	IPv4         string `json:"ipv4"`
	Protected    bool   `json:"protected"`
	UnknownCount int    `json:"unknownCount"`
}
