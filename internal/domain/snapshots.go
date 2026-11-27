package domain

type Interface struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Enabled     bool     `json:"enabled"`
	Mode        string   `json:"mode"`
	AccessVLAN  int      `json:"accessVlan"`
	PVID        int      `json:"pvid"`
	Allowed     []int    `json:"allowed"`
	IPv4        string   `json:"ipv4"`
	Protected   bool     `json:"protected"`
	Unknown     []string `json:"unknown"`
}
type Route struct {
	Prefix  string `json:"prefix"`
	NextHop string `json:"nextHop"`
}
type State struct {
	Sysname    string               `json:"sysname"`
	Interfaces map[string]Interface `json:"interfaces"`
	VLANs      map[int]string       `json:"vlans"`
	Routes     []Route              `json:"routes"`
	SSHUsers   []string             `json:"sshUsers"`
	SSHEnabled bool                 `json:"sshEnabled"`
	Unknown    []string             `json:"unknown"`
}
type ConfigFile struct {
	Path   string `json:"path"`
	Status string `json:"status"`
	Raw    string `json:"raw"`
}
type Snapshot struct {
	ID           string     `json:"id"`
	DeviceID     string     `json:"deviceId"`
	Identity     Identity   `json:"identity"`
	At           string     `json:"at"`
	Raw          string     `json:"raw"`
	StartupRaw   string     `json:"startupRaw"`
	Main         ConfigFile `json:"main"`
	Backup       ConfigFile `json:"backup"`
	State        State      `json:"state"`
	Complete     bool       `json:"complete"`
	Problems     []string   `json:"problems"`
	Fingerprint  string     `json:"fingerprint"`
	RestoreScope string     `json:"restoreScope"`
}

// SnapshotSummary is the history read model, deliberately excluding all
// configuration text, parsed resources, and device identity details.
type SnapshotSummary struct {
	ID       string `json:"id"`
	DeviceID string `json:"deviceId"`
	At       string `json:"at"`
	Complete bool   `json:"complete"`
}

// Page uses an opaque string cursor so JavaScript never rounds a SQLite revision.
type Page[T any] struct {
	Items []T    `json:"items"`
	Next  string `json:"next"`
}
