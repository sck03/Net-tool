package commands

import (
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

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

var auditInterface = regexp.MustCompile(`^[A-Za-z][A-Za-z-]*[0-9]+(?:/[0-9]+)*(?:\.[0-9]+)?$`)
var auditSecret = regexp.MustCompile(`(?i)\b(password|community|pre-shared-key|authentication-key)\b`)
var auditV7 = regexp.MustCompile(`(?i)^(line\s+(vty|aux|console)\b|authorization-attribute\s+user-role\b|user-role\s+network-|local-user\s+\S+\s+class\s+manage\b|dhcp\s+snooping\s+(enable|trust)\b)`)

func auditPrefix(ip, mask string) (netip.Prefix, bool) {
	a, err := netip.ParseAddr(ip)
	if err != nil || !a.Is4() {
		return netip.Prefix{}, false
	}
	bits, err := strconv.Atoi(mask)
	if err != nil {
		m, e := netip.ParseAddr(mask)
		if e != nil || !m.Is4() {
			return netip.Prefix{}, false
		}
		bits = 0
		zero := false
		for _, b := range m.As4() {
			for shift := 7; shift >= 0; shift-- {
				if b&(1<<shift) != 0 {
					if zero {
						return netip.Prefix{}, false
					}
					bits++
				} else {
					zero = true
				}
			}
		}
	}
	if bits < 0 || bits > 32 {
		return netip.Prefix{}, false
	}
	return netip.PrefixFrom(a, bits), true
}
func auditSpan(low, high string) (auditRange, bool) {
	a, e1 := netip.ParseAddr(low)
	b, e2 := netip.ParseAddr(high)
	return auditRange{a, b}, e1 == nil && e2 == nil && a.Is4() && b.Is4() && a.Compare(b) <= 0
}

func ReviewConfigs(input AuditInput) (AuditReport, error) {
	r := AuditReport{Findings: []AuditFinding{}, Addresses: []AuditAddress{}, Limitations: []string{
		"离线规则检查，仅解析部分 Comware IPv4 配置；未识别的功能没有通过验证的含义。",
		"未采集接线、运行状态、DHCP 租约、VRF、IRF 或虚拟网关；跨设备相同地址/网段可能合法，须核对实际广播域。",
		"分支由导入者选择，不能证明型号、Release 或命令支持；检查结果不能自动下发或认证真实设备。",
		"输入仅用于本次检查；报告不包含配置原文和凭据。拟新增静态地址仍须核对资产、ARP 与 DHCP 租约。",
		"NAT Server 仅识别接口下的单个 inside IPv4；不模拟会话、策略路由、反向代理、DDNS 或公网可达性。",
	}}
	if len(input.Devices) == 0 || len(input.Devices) > 16 {
		return r, fmt.Errorf("请导入 1–16 台设备")
	}
	if len(input.Reserved) > 256 {
		return r, fmt.Errorf("拟新增静态地址最多 256 个")
	}
	reserved := []netip.Addr{}
	for _, s := range input.Reserved {
		a, e := netip.ParseAddr(strings.TrimSpace(s))
		if e != nil || !a.Is4() || a.IsUnspecified() || a.IsMulticast() || a == netip.MustParseAddr("255.255.255.255") {
			return r, fmt.Errorf("拟新增静态地址必须为有效 IPv4 单播地址")
		}
		if !slices.Contains(reserved, a) {
			reserved = append(reserved, a)
		}
	}
	seen := map[string]bool{}
	add := func(code, severity, device, message string) {
		if len(r.Findings) >= 512 {
			return
		}
		key := code + "\x00" + device + "\x00" + message
		if !seen[key] {
			r.Findings = append(r.Findings, AuditFinding{code, severity, device, message})
			seen[key] = true
		}
	}
	parsed := make([]auditParsed, len(input.Devices))
	names := map[string]bool{}
	for i, d := range input.Devices {
		if strings.TrimSpace(d.Name) == "" || len(d.Name) > 100 || strings.ContainsAny(d.Name, "\r\n\x00") || names[d.Name] {
			return r, fmt.Errorf("设备名称须唯一、非空且不超过 100 字节")
		}
		names[d.Name] = true
		if d.Platform != "comware5" && d.Platform != "comware7" {
			return r, fmt.Errorf("离线检查目前支持 Comware 5/7；其他平台请使用原文与手工命令参考")
		}
		if strings.TrimSpace(d.Config) == "" || len(d.Config) > 512*1024 {
			return r, fmt.Errorf("每台设备配置须非空且不超过 512 KiB")
		}
		if len(d.Model) > 100 {
			return r, fmt.Errorf("型号字段过长")
		}
		p := &parsed[i]
		iface := ""
		var pool *auditPool
		defaults := 0
		natUnbound, aclPresent := false, false
		for raw := range strings.SplitSeq(d.Config, "\n") {
			if len(p.ips) > 256 || len(p.pools) > 128 || len(p.routes) > 512 || len(p.servers) > 256 {
				return r, fmt.Errorf("已解析资源超过离线检查上限，请缩小配置范围")
			}
			line := strings.TrimSpace(raw)
			if line == "#" || line == "quit" || line == "return" {
				iface = ""
				pool = nil
				continue
			}
			if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "```") {
				continue
			}
			line, _, _ = strings.Cut(line, " #")
			f := strings.Fields(line)
			if len(f) == 0 {
				continue
			}
			lower := strings.ToLower(strings.Join(f, " "))
			if auditSecret.MatchString(lower) && (strings.Contains(lower, " simple ") || strings.HasPrefix(lower, "snmp-agent community ")) {
				add("plaintext-secret", "warning", d.Name, "发现可能的明文凭据；避免共享配置原文，已公开使用的口令应更换。报告不会回显凭据。")
			}
			if d.Platform == "comware5" && auditV7.MatchString(lower) {
				add("version-syntax", "warning", d.Name, "发现 V7 风格的用户线、角色或 DHCP Snooping 命令。Comware 5 应按准确型号和 Release 核查，不能直接复用 V7 模板。")
			}
			if lower == "undo info-center enable" {
				add("logging-disabled", "warning", d.Name, "日志中心被关闭，会影响定位掉线、聚合和认证故障；建议核实后恢复日志记录。")
			}
			if strings.HasPrefix(lower, "broadcast-suppression ") && len(f) == 2 {
				if n, e := strconv.Atoi(f[1]); e == nil && n >= 1 && n <= 100 {
					add("broadcast-percent", "info", d.Name, fmt.Sprintf("broadcast-suppression %d 表示端口带宽百分比，不是 pps；阈值应按实测广播量制定。", n))
				}
			}
			if d.Platform == "comware5" && strings.EqualFold(d.Model, "S5120-28C-EI") && strings.HasPrefix(lower, "link-aggregation global load-sharing mode ") && (strings.Contains(lower, "source-ip") || strings.Contains(lower, "destination-ip")) && (strings.Contains(lower, "source-mac") || strings.Contains(lower, "destination-mac")) {
				add("lag-hash-combination", "warning", d.Name, "全局聚合哈希混用了 IP 与 MAC 字段；S5120-EI R2220 手册未列此组合，须按实际 Release 核实。")
			}
			if strings.HasPrefix(lower, "interface ") {
				iface = ""
				pool = nil
				candidate := strings.Join(f[1:], "")
				if len(candidate) < 100 && auditInterface.MatchString(candidate) {
					iface = candidate
				}
				continue
			}
			if strings.HasPrefix(lower, "dhcp server ip-pool ") {
				iface = ""
				pool = &auditPool{}
				p.pools = append(p.pools, pool)
				continue
			}
			if strings.HasPrefix(lower, "dhcp option-group ") || strings.HasPrefix(lower, "local-user ") || strings.HasPrefix(lower, "acl ") || strings.HasPrefix(lower, "vlan ") || strings.HasPrefix(lower, "dhcp class ") {
				iface = ""
				pool = nil
			}
			if strings.HasPrefix(lower, "acl ") {
				aclPresent = true
			}
			if lower == "nat outbound" {
				natUnbound = true
			}
			if strings.HasPrefix(lower, "nat server ") {
				fields := strings.Fields(lower)
				inside := slices.Index(fields, "inside")
				global := slices.Index(fields, "global")
				if iface != "" && inside >= 0 && inside+1 < len(fields) {
					if target, err := netip.ParseAddr(fields[inside+1]); err == nil && target.Is4() {
						p.servers = append(p.servers, auditNATServer{iface, target})
					} else {
						add("nat-server-unparsed", "info", d.Name, "存在不能解析目标地址的 NAT Server（如服务器组）；回程检查未覆盖这部分规则。")
					}
				} else {
					add("nat-server-unparsed", "info", d.Name, "存在视图或语法未识别的 NAT Server；回程检查未覆盖这部分规则。")
				}
				if global >= 0 && global+1 < len(fields) {
					if fields[global+1] == "current-interface" {
						add("nat-interface-address", "info", d.Name, "NAT Server 使用当前接口地址；动态公网重拨后还须更新 DNS，并从外网复测。此配置不证明具备公网地址或故障切换。")
					} else if a, e := netip.ParseAddr(fields[global+1]); e == nil && a.Is4() && strings.HasPrefix(strings.ToLower(iface), "dialer") {
						add("nat-dialer-fixed-address", "warning", d.Name, "Dialer 上的 NAT Server 使用固定外网地址；若拨号地址会变化，映射可能失效。核对是否使用接口地址映射及独立 DDNS 更新。")
					}
				}
			}
			if strings.HasPrefix(lower, "class ") && strings.Contains(lower, " option-group ") {
				add("class-gateway", "info", d.Name, "DHCP 用户类绑定了独立选项组，可能覆盖默认网关或 DNS。统一网段不等于必须取消旁路由；应按业务需求决定。")
			}
			if iface != "" && strings.HasPrefix(lower, "ip address ") && len(f) >= 4 {
				if prefix, ok := auditPrefix(f[2], f[3]); ok {
					p.ips = append(p.ips, auditIP{d.Name, iface, prefix})
					r.Addresses = append(r.Addresses, AuditAddress{d.Name, iface, prefix.String(), prefix.Masked().String()})
				} else if _, e := netip.ParseAddr(f[2]); e == nil {
					add("invalid-mask", "warning", d.Name, "接口存在不能解析的 IPv4 掩码；检查输入是否完整、掩码是否连续。")
				}
			}
			if pool != nil {
				if strings.HasPrefix(lower, "network ") && len(f) >= 3 {
					mask := f[2]
					if mask == "mask" && len(f) >= 4 {
						mask = f[3]
					}
					if prefix, ok := auditPrefix(f[1], mask); ok {
						pool.prefix = prefix.Masked()
					}
				}
				if strings.HasPrefix(lower, "address range ") && len(f) == 4 {
					if span, ok := auditSpan(f[2], f[3]); ok {
						pool.ranges = append(pool.ranges, span)
						pool.explicitRange = true
					}
				}
				if len(f) == 5 && f[0] == "class" && f[2] == "range" {
					if span, ok := auditSpan(f[3], f[4]); ok {
						pool.ranges = append(pool.ranges, span)
					}
				}
				if strings.HasPrefix(lower, "forbidden-ip ") {
					for _, s := range f[1:] {
						if span, ok := auditSpan(s, s); ok {
							pool.excluded = append(pool.excluded, span)
						}
					}
				}
				if strings.HasPrefix(lower, "forbidden-ip-range ") && len(f) >= 2 {
					end := f[1]
					if len(f) > 2 {
						end = f[2]
					}
					if span, ok := auditSpan(f[1], end); ok {
						pool.excluded = append(pool.excluded, span)
					}
				}
			}
			if strings.HasPrefix(lower, "dhcp server forbidden-ip ") && len(f) >= 4 {
				end := f[3]
				if len(f) > 4 {
					end = f[4]
				}
				if span, ok := auditSpan(f[3], end); ok {
					p.excluded = append(p.excluded, span)
				}
			}
			if strings.HasPrefix(lower, "ip route-static ") && len(f) >= 5 {
				if prefix, ok := auditPrefix(f[2], f[3]); ok {
					if prefix.Bits() == 0 {
						defaults++
					}
					if next, e := netip.ParseAddr(f[4]); e == nil && next.Is4() {
						p.routes = append(p.routes, auditRoute{prefix.Masked(), next})
					}
				}
			}
		}
		if len(p.ips) == 0 {
			add("no-addresses", "warning", d.Name, "未识别到接口 IPv4 地址；配置可能不完整，不能据此判定地址无冲突。")
		}
		if natUnbound && aclPresent {
			add("nat-acl-unbound", "info", d.Name, "存在未指定 ACL 的 nat outbound；仅创建 ACL 不会让它自动约束该 NAT 规则。先确认业务再考虑绑定。")
		}
		if defaults > 1 {
			add("multiple-defaults", "info", d.Name, "存在多条默认静态路由；需核对活动路由、优先级和出口。等价路由不等于带宽叠加，也不证明具备上游故障检测。")
		}
		if len(p.servers) > 0 {
			add("nat-return-path", "info", d.Name, "已识别 NAT Server：核对内网目标的默认网关及回程是否经过创建会话的设备和出口。端口映射本身不证明回程正确；须外网实测。")
		}
		for j, a := range p.servers {
			if slices.ContainsFunc(p.servers[j+1:], func(b auditNATServer) bool { return a.inside == b.inside && a.iface != b.iface }) {
				add("nat-multiple-interfaces", "warning", d.Name, fmt.Sprintf("内网目标 %s 在多个接口发布；核对会话回程保持及各出口重拨行为，不能仅依赖等价默认路由。", a.inside))
			}
		}
		for _, route := range p.routes {
			for _, ip := range p.ips {
				if route.prefix.Bits() > ip.prefix.Bits() && ip.prefix.Contains(route.prefix.Addr()) && ip.prefix.Contains(route.next) {
					add("onlink-specific-route", "warning", d.Name, fmt.Sprintf("静态路由 %s 的下一跳 %s 位于直连网段 %s；它比直连路由更具体，可能把本地目标绕经旁路由。先核实设计意图。", route.prefix, route.next, ip.prefix.Masked()))
				}
			}
		}
	}
	for i, p := range parsed {
		for j := i + 1; j < len(parsed); j++ {
			for _, a := range p.servers {
				if slices.ContainsFunc(parsed[j].servers, func(b auditNATServer) bool { return a.inside == b.inside }) {
					add("nat-multiple-devices", "warning", input.Devices[i].Name+" / "+input.Devices[j].Name, fmt.Sprintf("内网目标 %s 在多台设备发布；若属于同一实际主机，其单一默认网关可能造成非对称回程。核查代理/策略路由/SNAT 设计；独立网络或 VRF 同址需人工排除。", a.inside))
				}
			}
		}
	}
	all := []auditIP{}
	for _, p := range parsed {
		all = append(all, p.ips...)
	}
	for i, a := range all {
		for _, b := range all[i+1:] {
			if a.prefix.Addr() == b.prefix.Addr() {
				add("duplicate-address", "warning", a.device+" / "+b.device, fmt.Sprintf("接口地址 %s 重复出现；须排除独立网络、VRF、虚拟网关或重复导入后再处理。", a.prefix.Addr()))
			} else if a.prefix.Overlaps(b.prefix) && a.prefix.Bits() != b.prefix.Bits() {
				add("overlapping-masks", "warning", a.device+" / "+b.device, fmt.Sprintf("接口网段 %s 与 %s 重叠且掩码不同；核对广播域与终端掩码。", a.prefix.Masked(), b.prefix.Masked()))
			}
		}
	}
	for i, p := range parsed {
		for _, pool := range p.pools {
			if !pool.prefix.IsValid() {
				add("unparsed-pool", "warning", input.Devices[i].Name, "DHCP 池没有可识别的 network；未评估其地址分配范围。")
				continue
			}
			candidates := append([]netip.Addr{}, reserved...)
			for _, ip := range all {
				if !slices.Contains(candidates, ip.prefix.Addr()) {
					candidates = append(candidates, ip.prefix.Addr())
				}
			}
			for _, a := range candidates {
				if !pool.prefix.Contains(a) || slices.ContainsFunc(pool.excluded, func(s auditRange) bool { return s.contains(a) }) || slices.ContainsFunc(p.excluded, func(s auditRange) bool { return s.contains(a) }) {
					continue
				}
				if !pool.explicitRange || slices.ContainsFunc(pool.ranges, func(s auditRange) bool { return s.contains(a) }) {
					add("dhcp-static-overlap", "warning", input.Devices[i].Name, fmt.Sprintf("静态/拟新增地址 %s 落入 DHCP 池 %s 的候选分配范围且未识别到排除项。核查静态绑定与租约，并保留地址；冲突检测不能替代规划。", a, pool.prefix))
				}
			}
		}
	}
	for _, a := range reserved {
		if slices.ContainsFunc(all, func(ip auditIP) bool { return ip.prefix.Addr() == a }) {
			add("reserved-in-use", "warning", "拟新增静态地址", fmt.Sprintf("地址 %s 已出现在接口配置中，请核实归属。", a))
		}
		if !slices.ContainsFunc(all, func(ip auditIP) bool { return ip.prefix.Contains(a) }) {
			add("reserved-unmapped", "info", "拟新增静态地址", fmt.Sprintf("地址 %s 未落入已识别接口网段；请核对网关、路由与掩码。", a))
		}
	}
	if len(r.Findings) == 512 {
		r.Findings = append(r.Findings, AuditFinding{"findings-truncated", "warning", "检查范围", "结果达到 512 项上限，后续发现未列出；请拆分配置后重新检查。"})
	}
	r.Findings = append(r.Findings, AuditFinding{"coverage", "info", "检查范围", "检查完成不代表可直接部署；这里只分析输入中的已识别规则，在线能力和最终生效配置需另行读取确认。"})
	return r, nil
}
