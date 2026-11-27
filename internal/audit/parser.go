package audit

import (
	"context"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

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

func parseDevice(ctx context.Context, d AuditDevice, p *auditParsed, add func(string, string, string, string)) error {
	iface := ""
	var pool *auditPool
	defaults := 0
	spans := 0
	natUnbound, aclPresent := false, false
	for raw := range strings.SplitSeq(d.Config, "\n") {
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(p.ips) > 256 || len(p.pools) > 128 || len(p.routes) > 512 || len(p.servers) > 256 || spans > 1024 {
			return fmt.Errorf("已解析资源超过离线检查上限，请缩小配置范围")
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
					spans++
					pool.explicitRange = true
				}
			}
			if len(f) == 5 && f[0] == "class" && f[2] == "range" {
				if span, ok := auditSpan(f[3], f[4]); ok {
					pool.ranges = append(pool.ranges, span)
					spans++
				}
			}
			if strings.HasPrefix(lower, "forbidden-ip ") {
				for _, s := range f[1:] {
					if span, ok := auditSpan(s, s); ok {
						pool.excluded = append(pool.excluded, span)
						spans++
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
					spans++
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
				spans++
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

	if len(p.ips) > 256 || len(p.pools) > 128 || len(p.routes) > 512 || len(p.servers) > 256 || spans > 1024 {
		return fmt.Errorf("已解析资源超过离线检查上限，请缩小配置范围")
	}
	return nil
}
