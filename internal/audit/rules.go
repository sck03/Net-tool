package audit

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
)

func crossDeviceRules(ctx context.Context, input AuditInput, parsed []auditParsed, reserved []netip.Addr, add func(string, string, string, string)) error {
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

	candidates := make([]netip.Addr, 0, len(reserved)+len(all))
	candidateSet := make(map[netip.Addr]struct{}, len(reserved)+len(all))
	addCandidate := func(a netip.Addr) {
		if _, ok := candidateSet[a]; !ok {
			candidateSet[a] = struct{}{}
			candidates = append(candidates, a)
		}
	}
	for _, a := range reserved {
		addCandidate(a)
	}
	for _, ip := range all {
		addCandidate(ip.prefix.Addr())
	}

	for i, a := range all {
		if err := ctx.Err(); err != nil {
			return err
		}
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
			if err := ctx.Err(); err != nil {
				return err
			}
			if !pool.prefix.IsValid() {
				add("unparsed-pool", "warning", input.Devices[i].Name, "DHCP 池没有可识别的 network；未评估其地址分配范围。")
				continue
			}
			for index, a := range candidates {
				if index%128 == 0 {
					if err := ctx.Err(); err != nil {
						return err
					}
				}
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

	return ctx.Err()
}
