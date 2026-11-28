package simulator

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"networkworkbench/internal/adapters/comware"
)

func configVersion(platform string) string {
	if platform == "comware5" {
		return "5.20"
	}
	return "7.1.070"
}

func (m *Machine) render() string {
	s := m.State
	lines := []string{"version " + configVersion(m.Identity.OS), "#", "sysname " + s.Sysname, "#"}
	vlans := []int{}
	for id := range s.VLANs {
		if id != 1 || s.VLANs[id] != "" {
			vlans = append(vlans, id)
		}
	}
	sort.Ints(vlans)
	for _, id := range vlans {
		lines = append(lines, fmt.Sprintf("vlan %d", id))
		if s.VLANs[id] != "" {
			lines = append(lines, " name "+s.VLANs[id])
		}
		lines = append(lines, "#")
	}
	names := []string{}
	for n := range s.Interfaces {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		p := s.Interfaces[name]
		lines = append(lines, "interface "+name)
		if p.Description != "" {
			lines = append(lines, " description "+p.Description)
		}
		if !p.Enabled {
			lines = append(lines, " shutdown")
		}
		if p.Mode == "route" && !strings.HasPrefix(name, "Vlan-interface") {
			lines = append(lines, " port link-mode route")
		}
		if p.Mode == "trunk" {
			lines = append(lines, " port link-type trunk")
			if !slices.Contains(p.Allowed, 1) {
				lines = append(lines, " undo port trunk permit vlan 1")
			}
			extras := []string{}
			for _, v := range p.Allowed {
				if v != 1 {
					extras = append(extras, strconv.Itoa(v))
				}
			}
			if len(extras) > 0 {
				lines = append(lines, " port trunk permit vlan "+strings.Join(extras, " "))
			}
			if p.PVID != 1 {
				lines = append(lines, fmt.Sprintf(" port trunk pvid vlan %d", p.PVID))
			}
		}
		if p.Mode == "access" && p.AccessVLAN != 1 {
			lines = append(lines, fmt.Sprintf(" port access vlan %d", p.AccessVLAN))
		}
		if p.IPv4 != "" {
			ip, mask := comware.IPMask(p.IPv4)
			lines = append(lines, " ip address "+ip+" "+mask)
		}
		for _, u := range p.Unknown {
			lines = append(lines, " "+u)
		}
		lines = append(lines, "#")
	}
	for _, r := range s.Routes {
		ip, mask := comware.IPMask(r.Prefix)
		lines = append(lines, "ip route-static "+ip+" "+mask+" "+r.NextHop)
	}
	if s.SSHEnabled {
		lines = append(lines, "ssh server enable")
	}
	users := slices.Clone(s.SSHUsers)
	slices.Sort(users)
	for _, u := range users {
		lines = append(lines, "#", "local-user "+u, " service-type ssh", "#")
	}
	lines = append(lines, s.Unknown...)
	lines = append(lines, "#", "return")
	return strings.Join(lines, "\n")
}
