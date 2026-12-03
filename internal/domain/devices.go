package domain

type Endpoint struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Host          string `json:"host"`
	Port          int    `json:"port"`
	Fingerprint   string `json:"fingerprint"`
	LegacySSH     bool   `json:"legacySSH,omitempty"`
	SerialPort    string `json:"serialPort"`
	Baud          int    `json:"baud"`
	DataBits      int    `json:"dataBits"`
	StopBits      int    `json:"stopBits"`
	Parity        string `json:"parity"`
	FlowControl   string `json:"flowControl"`
	CredentialRef string `json:"credentialRef"`
}
type Device struct {
	ID                  string     `json:"id"`
	Name                string     `json:"name"`
	Group               string     `json:"group"`
	Platform            string     `json:"platform"`
	Endpoints           []Endpoint `json:"endpoints"`
	ProtectedInterfaces []string   `json:"protectedInterfaces"`
	Identity            *Identity  `json:"identity,omitempty"`
	CreatedAt           string     `json:"createdAt"`
}

// DeviceSummary contains only the fields used to navigate and search inventory.
// Endpoints and credentials are read when a device is selected.
type DeviceSummary struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Group     string    `json:"group"`
	Platform  string    `json:"platform"`
	Identity  *Identity `json:"identity,omitempty"`
	Simulated bool      `json:"simulated"`
}

func (d Device) Summary() DeviceSummary {
	return DeviceSummary{ID: d.ID, Name: d.Name, Group: d.Group, Platform: d.Platform, Identity: d.Identity, Simulated: len(d.Endpoints) > 0 && d.Endpoints[0].Kind == "sim"}
}

type Credentials struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	PrivateKey string `json:"privateKey"`
	Passphrase string `json:"passphrase"`
}

// SSHConnectionSettings accompanies an explicit terminal takeover. Credentials
// remain a separate input so an unsaved login never becomes a stored secret.
type SSHConnectionSettings struct {
	Fingerprint     string `json:"fingerprint"`
	LegacySSH       bool   `json:"legacySSH"`
	SaveCredentials bool   `json:"saveCredentials"`
}
type Identity struct {
	Vendor   string `json:"vendor"`
	Model    string `json:"model"`
	OS       string `json:"os"`
	Software string `json:"software"`
	Serial   string `json:"serial"`
	Mode     string `json:"mode"`
}
type Capability struct {
	IPv4        *InterfaceIPv4Constraints `json:"ipv4,omitempty"`
	Implemented bool                      `json:"implemented"`
	ID          CapabilityID              `json:"id"`
	Status      CapabilityStatus          `json:"status"`
	Enabled     bool                      `json:"enabled"`
	Reason      string                    `json:"reason"`
}
