package domain

type VLANChange struct {
	ID     int     `json:"id"`
	Name   *string `json:"name,omitempty"`
	Delete bool    `json:"delete"`
}
type InterfaceChange struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Enabled     *bool   `json:"enabled,omitempty"`
	Mode        *string `json:"mode,omitempty"`
	AccessVLAN  *int    `json:"accessVlan,omitempty"`
	PVID        *int    `json:"pvid,omitempty"`
	AddVLANs    []int   `json:"addVlans,omitempty"`
	RemoveVLANs []int   `json:"removeVlans,omitempty"`
	IPv4        *string `json:"ipv4,omitempty"`
}
type RouteChange struct {
	Route
	Delete bool `json:"delete"`
}
type SSHVerification struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Fingerprint string `json:"fingerprint"`
	LegacySSH   bool   `json:"legacySSH"`
}

func (v SSHVerification) Endpoint() Endpoint {
	return Endpoint{Kind: "ssh", Host: v.Host, Port: v.Port, Fingerprint: v.Fingerprint, LegacySSH: v.LegacySSH}
}

type SSHIntent struct {
	Username     string          `json:"username"`
	SecretRef    string          `json:"secretRef"`
	Verification SSHVerification `json:"verification"`
}
type Intent struct {
	Sysname    *string           `json:"sysname,omitempty"`
	VLANs      []VLANChange      `json:"vlans,omitempty"`
	Interfaces []InterfaceChange `json:"interfaces,omitempty"`
	Routes     []RouteChange     `json:"routes,omitempty"`
	SSH        *SSHIntent        `json:"ssh,omitempty"`
}

func (i Intent) Empty() bool {
	return i.Sysname == nil && len(i.VLANs) == 0 && len(i.Interfaces) == 0 && len(i.Routes) == 0 && i.SSH == nil
}

type Reply struct {
	Pattern string `json:"pattern"`
	Answer  string `json:"answer"`
}
type Step struct {
	// RestartPrompt authorizes only this confirmed restart to change hostnames.
	RestartPrompt string  `json:"restartPrompt,omitempty"`
	Command       string  `json:"command"`
	SecretRef     string  `json:"secretRef,omitempty"`
	Replies       []Reply `json:"replies,omitempty"`
	Purpose       string  `json:"purpose"`
	Effect        string  `json:"effect"`
}
type Diff struct {
	Resource string `json:"resource"`
	Before   string `json:"before"`
	After    string `json:"after"`
}
type Plan struct {
	ID             string   `json:"id"`
	DeviceID       string   `json:"deviceId"`
	SnapshotID     string   `json:"snapshotId"`
	Identity       Identity `json:"identity"`
	ProfileVersion string   `json:"profileVersion"`
	Epoch          int      `json:"epoch"`
	SessionID      string   `json:"sessionId"`
	Kind           string   `json:"kind"`
	At             string   `json:"at"`
	Intent         Intent   `json:"intent"`
	Diff           []Diff   `json:"diff"`
	Steps          []Step   `json:"steps"`
	Warnings       []string `json:"warnings"`
	Required       []string `json:"required"`
	Executable     bool     `json:"executable"`
	BlockReason    string   `json:"blockReason"`
	Digest         string   `json:"digest"`
}

func (p *Plan) Seal()                    { p.Digest = ""; p.Digest = Hash(p) }
func (p Plan) ValidDigest(d string) bool { p.Seal(); return d != "" && p.Digest == d }
