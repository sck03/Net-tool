// Package audit performs bounded offline configuration review without device I/O.
package audit

import "net/netip"

// Offline partial review. No transport, persistence, plan or certification.
type AuditInput struct {
	Devices  []AuditDevice `json:"devices"`
	Reserved []string      `json:"reserved"`
}
type AuditDevice struct {
	Name     string `json:"name"`
	Platform string `json:"platform"`
	Model    string `json:"model"`
	Config   string `json:"config"`
}
type AuditFinding struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Device   string `json:"device"`
	Message  string `json:"message"`
}
type AuditAddress struct {
	Device    string `json:"device"`
	Interface string `json:"interface"`
	Address   string `json:"address"`
	Network   string `json:"network"`
}
type AuditReport struct {
	Findings    []AuditFinding   `json:"findings"`
	Addresses   []AuditAddress   `json:"addresses"`
	DHCP        []AuditDHCPRange `json:"dhcp"`
	Limitations []string         `json:"limitations"`
}

// One row per configured range; never expand into individual IPv4 addresses.
// Client identifiers and hardware addresses are deliberately not returned.
type AuditDHCPRange struct {
	Device  string `json:"device"`
	Pool    string `json:"pool"`
	Kind    string `json:"kind"`
	Class   string `json:"class"`
	Network string `json:"network"`
	Start   string `json:"start"`
	End     string `json:"end"`
}
type auditRange struct{ start, end netip.Addr }

func (r auditRange) contains(a netip.Addr) bool {
	return a.Is4() && a.Compare(r.start) >= 0 && a.Compare(r.end) <= 0
}

type auditPool struct {
	name                        string
	prefix                      netip.Prefix
	ranges                      []auditClassRange
	dynamic                     []auditRange
	excluded                    []auditRange
	bindings                    []netip.Addr
	rangeConfigured, incomplete bool
}
type auditClassRange struct {
	auditRange
	class string
}
type auditIP struct {
	device, iface string
	prefix        netip.Prefix
}
type auditRoute struct {
	prefix netip.Prefix
	next   netip.Addr
}
type auditNATServer struct {
	iface  string
	inside netip.Addr
}
type auditParsed struct {
	ips      []auditIP
	pools    []*auditPool
	excluded []auditRange
	routes   []auditRoute
	servers  []auditNATServer
	spans    int
}
