// Package comware implements the Comware family, keeping vendor syntax out of use cases.
package comware

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/domain"
)

var interfaceName = regexp.MustCompile(`^(?:GigabitEthernet|Ten-GigabitEthernet|FortyGigE|HundredGigE|Ethernet|Vlan-interface|LoopBack|Bridge-Aggregation|Route-Aggregation)[0-9][0-9/.:]*$`)
var modelPattern = regexp.MustCompile(`\b(?:S5120-28C-EI|MSR3610-X1-DP)\b`)
var serialPattern = regexp.MustCompile(`(?im)^\s*(?:DEVICE_SERIAL_NUMBER|Serial(?:\s+Number)?|Device serial number)\s*[:=]\s*(\S+)`)
var versionPattern = regexp.MustCompile(`(?im)^.*(?:Comware.*Version|Comware Software|Software Version).*$`)
var memberPattern = regexp.MustCompile(`(?m)^\s*\*?\+?\s*([1-9][0-9]*)\s+(?:Master|Standby|Slave)\b`)

func ParseIdentity(version, hardware, mode string) domain.Identity {
	id := domain.Identity{Vendor: "h3c", Model: modelPattern.FindString(version + "\n" + hardware), Software: strings.TrimSpace(versionPattern.FindString(version)), Mode: "unknown"}
	if platform := commands.IdentifyVersion(version); strings.HasPrefix(platform, "comware") {
		id.OS = platform
	}
	if m := serialPattern.FindStringSubmatch(hardware); len(m) > 1 {
		id.Serial = m[1]
	}
	if strings.Contains(mode, "Mode: standalone") {
		id.Mode = "standalone"
	} else {
		members := memberPattern.FindAllStringIndex(mode, -1)
		if len(members) == 1 {
			id.Mode = "standalone"
		}
		if len(members) > 1 {
			id.Mode = "irf"
		}
	}
	return id
}
func ParseVLANs(s string) ([]int, error) {
	expanded := 0
	return parseVLANs(s, &expanded)
}

var errVLANBudget = errors.New("累计 VLAN 展开超过 262144 项解析上限")

func parseVLANs(s string, expanded *int) ([]int, error) {
	f := strings.Fields(s)
	if len(f) == 0 {
		return nil, fmt.Errorf("VLAN 列表不能为空")
	}
	// The finite VLAN domain needs neither a hash table nor a sorting pass.
	var set [4095]bool
	count, highest := 0, 0
	add := func(n int) {
		if !set[n] {
			set[n] = true
			count++
			highest = max(highest, n)
		}
	}
	if len(f) == 1 && f[0] == "all" {
		*expanded += 4094
		if *expanded > domain.MaxVLANExpansion {
			return nil, errVLANBudget
		}
		for n := 1; n <= 4094; n++ {
			add(n)
		}
	} else {
		for i := 0; i < len(f); i++ {
			start, err := strconv.Atoi(f[i])
			if err != nil || start < 1 || start > 4094 {
				return nil, fmt.Errorf("VLAN 列表无法解析")
			}
			end := start
			if i+1 < len(f) && f[i+1] == "to" {
				if i+2 >= len(f) {
					return nil, fmt.Errorf("VLAN 范围缺失")
				}
				end, err = strconv.Atoi(f[i+2])
				if err != nil || end < start || end > 4094 {
					return nil, fmt.Errorf("VLAN 范围无效")
				}
				i += 2
			}
			*expanded += end - start + 1
			if *expanded > domain.MaxVLANExpansion {
				return nil, errVLANBudget
			}
			for n := start; n <= end; n++ {
				add(n)
			}
		}
	}
	v := make([]int, 0, count)
	for n := 1; n <= highest; n++ {
		if set[n] {
			v = append(v, n)
		}
	}
	return v, nil
}
func DefaultInterface(name string) domain.Interface {
	mode := "access"
	if strings.HasPrefix(name, "Vlan-interface") || strings.HasPrefix(name, "LoopBack") || strings.HasPrefix(name, "Route-Aggregation") {
		mode = "route"
	}
	return domain.Interface{Name: name, Enabled: true, Mode: mode, AccessVLAN: 1, PVID: 1, Allowed: []int{1}, Unknown: []string{}}
}

// Completeness is a framing check. Startup-file collection needs the original
// text, not a second expanded resource graph; persistence parses it separately.
func hasConfigTerminator(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	return strings.TrimSpace(trimmed[strings.LastIndexByte(trimmed, '\n')+1:]) == "return"
}

func ParseConfig(raw string) (domain.State, error) {
	state := domain.State{Sysname: "H3C", Interfaces: map[string]domain.Interface{}, VLANs: map[int]string{1: ""}, Routes: []domain.Route{}, SSHUsers: []string{}, Unknown: []string{}}
	if len(raw) > domain.MaxConfigBytes {
		return state, fmt.Errorf("配置超过 4 MiB 解析上限")
	}
	if !hasConfigTerminator(raw) {
		return state, fmt.Errorf("配置缺少结束标记，不能证明采集完整")
	}
	scope := ""
	vid := 0
	name := ""
	lines, expandedVLANs, mergedVLANs := 0, 0, 0
	for line := range strings.SplitSeq(raw, "\n") {
		lines++
		if lines > domain.MaxConfigLines {
			return state, fmt.Errorf("配置超过 32768 行解析上限")
		}
		v := strings.TrimSpace(line)
		if v == "" || v == "#" {
			scope = ""
			continue
		}
		switch {
		case strings.HasPrefix(v, "version ") || v == "return":
			continue
		case strings.HasPrefix(v, "sysname "):
			state.Sysname = strings.TrimPrefix(v, "sysname ")
			scope = ""
			continue
		case strings.HasPrefix(v, "interface "):
			name = strings.TrimPrefix(v, "interface ")
			if !interfaceName.MatchString(name) {
				state.Unknown = append(state.Unknown, v)
				scope = "other"
				continue
			}
			state.Interfaces[name] = DefaultInterface(name)
			if len(state.Interfaces) > domain.MaxInterfaces {
				delete(state.Interfaces, name)
				return state, fmt.Errorf("接口数量超过 512 个解析上限")
			}
			scope = "interface"
			continue
		case strings.HasPrefix(v, "vlan "):
			id, e := strconv.Atoi(strings.TrimPrefix(v, "vlan "))
			if e != nil || id < 1 || id > 4094 {
				state.Unknown = append(state.Unknown, v)
				scope = "other"
				continue
			}
			vid = id
			state.VLANs[id] = ""
			scope = "vlan"
			continue
		case strings.HasPrefix(v, "local-user "):
			f := strings.Fields(v)
			if len(f) >= 2 {
				if len(state.SSHUsers) >= domain.MaxSSHUsers {
					return state, fmt.Errorf("用户数量超过 4096 个解析上限")
				}
				state.SSHUsers = append(state.SSHUsers, f[1])
			}
			scope = "user"
			continue
		case v == "ssh server enable" || v == "stelnet server enable":
			state.SSHEnabled = true
			scope = ""
			continue
		case strings.HasPrefix(v, "ip route-static "):
			f := strings.Fields(v)
			if len(f) == 5 {
				p, e := prefix(f[2], f[3])
				n, e2 := netip.ParseAddr(f[4])
				if e == nil && e2 == nil && n.Is4() {
					if len(state.Routes) >= domain.MaxRoutes {
						return state, fmt.Errorf("静态路由超过 4096 条解析上限")
					}
					state.Routes = append(state.Routes, domain.Route{Prefix: netip.MustParsePrefix(p).Masked().String(), NextHop: n.String()})
					scope = ""
					continue
				}
			}
			state.Unknown = append(state.Unknown, v)
			scope = ""
			continue
		}
		switch scope {
		case "vlan":
			if strings.HasPrefix(v, "name ") {
				state.VLANs[vid] = strings.TrimPrefix(v, "name ")
			} else {
				state.Unknown = append(state.Unknown, fmt.Sprintf("vlan %d: %s", vid, v))
			}
		case "interface":
			p := state.Interfaces[name]
			switch {
			case strings.HasPrefix(v, "description "):
				p.Description = strings.TrimPrefix(v, "description ")
			case v == "shutdown":
				p.Enabled = false
			case v == "undo shutdown":
				p.Enabled = true
			case v == "port link-mode route":
				p.Mode = "route"
			case v == "port link-mode bridge":
				p.Mode = "access"
			case strings.HasPrefix(v, "port link-type "):
				p.Mode = strings.TrimPrefix(v, "port link-type ")
			case strings.HasPrefix(v, "port access vlan "), strings.HasPrefix(v, "port trunk pvid vlan "):
				_, value, _ := strings.Cut(v, "vlan ")
				id, err := strconv.Atoi(value)
				if err != nil || id < 1 || id > 4094 {
					p.Unknown = append(p.Unknown, v)
				} else if strings.HasPrefix(v, "port access ") {
					p.AccessVLAN = id
				} else {
					p.PVID = id
				}
			case v == "undo port access vlan":
				p.AccessVLAN = 1
			case strings.HasPrefix(v, "port trunk permit vlan "):
				vs, e := parseVLANs(strings.TrimPrefix(v, "port trunk permit vlan "), &expandedVLANs)
				if errors.Is(e, errVLANBudget) {
					return state, e
				}
				if e != nil {
					p.Unknown = append(p.Unknown, v)
				} else {
					mergedVLANs += len(p.Allowed) + len(vs)
					if mergedVLANs > domain.MaxVLANWork {
						return state, fmt.Errorf("累计 VLAN 集合处理超过 1048576 项解析上限")
					}
					p.Allowed = union(p.Allowed, vs)
				}
			case strings.HasPrefix(v, "undo port trunk permit vlan "):
				vs, e := parseVLANs(strings.TrimPrefix(v, "undo port trunk permit vlan "), &expandedVLANs)
				if errors.Is(e, errVLANBudget) {
					return state, e
				}
				if e != nil {
					p.Unknown = append(p.Unknown, v)
				} else {
					mergedVLANs += len(p.Allowed) + len(vs)
					if mergedVLANs > domain.MaxVLANWork {
						return state, fmt.Errorf("累计 VLAN 集合处理超过 1048576 项解析上限")
					}
					p.Allowed = subtract(p.Allowed, vs)
				}
			case strings.HasPrefix(v, "ip address "):
				f := strings.Fields(v)
				if len(f) == 4 && p.IPv4 == "" {
					value, e := prefix(f[2], f[3])
					if e == nil {
						p.IPv4 = value
						p.Mode = "route"
					} else {
						p.Unknown = append(p.Unknown, v)
					}
				} else {
					p.Unknown = append(p.Unknown, v)
				}
			default:
				p.Unknown = append(p.Unknown, v)
				if strings.Contains(v, "aggregation") || strings.Contains(v, "irf") || strings.Contains(v, "vpn-instance") {
					p.Protected = true
				}
			}
			state.Interfaces[name] = p
		case "user": // Secrets and detailed AAA settings stay in the encrypted original.
			if !strings.HasPrefix(v, "password ") && !strings.HasPrefix(v, "service-type ") && !strings.HasPrefix(v, "authorization-attribute ") {
				state.Unknown = append(state.Unknown, "local-user: "+v)
			}
		default:
			state.Unknown = append(state.Unknown, v)
		}
	}
	sort.Strings(state.SSHUsers)
	return state, nil
}
func prefix(ip, mask string) (string, error) {
	a, err := netip.ParseAddr(ip)
	if err != nil || !a.Is4() {
		return "", fmt.Errorf("无效 IPv4")
	}
	// Both reviewed Comware families accept dotted masks and prefix lengths.
	if bits, err := strconv.Atoi(mask); err == nil && bits >= 0 && bits <= 32 && strconv.Itoa(bits) == mask {
		return netip.PrefixFrom(a, bits).String(), nil
	}
	m := net.ParseIP(mask).To4()
	if m == nil {
		return "", fmt.Errorf("无效掩码")
	}
	ones, bits := net.IPMask(m).Size()
	if bits != 32 {
		return "", fmt.Errorf("非连续掩码")
	}
	return netip.PrefixFrom(a, ones).String(), nil
}
func IPMask(p string) (string, string) {
	n, _ := netip.ParsePrefix(p)
	return n.Addr().String(), net.IP(net.CIDRMask(n.Bits(), 32)).String()
}
