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
	Findings    []AuditFinding `json:"findings"`
	Addresses   []AuditAddress `json:"addresses"`
	Limitations []string       `json:"limitations"`
}
type auditRange struct{ start, end netip.Addr }

func (r auditRange) contains(a netip.Addr) bool {
	return a.Is4() && a.Compare(r.start) >= 0 && a.Compare(r.end) <= 0
}

type auditPool struct {
	prefix           netip.Prefix
	ranges, excluded []auditRange
	explicitRange    bool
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
}
