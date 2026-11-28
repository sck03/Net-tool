package audit

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
)

func crossDeviceRules(ctx context.Context, input AuditInput, parsed []auditParsed, reserved []netip.Addr, add func(string, string, string, string), full func() bool) error {
	if full() {
		return ctx.Err()
	}
	for i, p := range parsed {
		for j := i + 1; j < len(parsed); j++ {
			reported := map[netip.Addr]bool{}
			for _, a := range p.servers {
				if full() {
					return ctx.Err()
				}
				if reported[a.inside] {
					continue
				}
				reported[a.inside] = true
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

	if err := addressConflictRules(ctx, all, add, full); err != nil {
		return err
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
				if full() {
					return ctx.Err()
				}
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
		if full() {
			return ctx.Err()
		}
		if slices.ContainsFunc(all, func(ip auditIP) bool { return ip.prefix.Addr() == a }) {
			add("reserved-in-use", "warning", "拟新增静态地址", fmt.Sprintf("地址 %s 已出现在接口配置中，请核实归属。", a))
		}
		if !slices.ContainsFunc(all, func(ip auditIP) bool { return ip.prefix.Contains(a) }) {
			add("reserved-unmapped", "info", "拟新增静态地址", fmt.Sprintf("地址 %s 未落入已识别接口网段；请核对网关、路由与掩码。", a))
		}
	}

	return ctx.Err()
}

// Collapse repeated interfaces before comparing, and deduplicate by structured
// conflict identity before formatting. The report cap also bounds this work.
func addressConflictRules(ctx context.Context, all []auditIP, add func(string, string, string, string), full func() bool) error {
	type addressKey struct {
		device string
		prefix netip.Prefix
	}
	type entry struct {
		addressKey
		count int
	}
	positions := make(map[addressKey]int, len(all))
	entries := make([]entry, 0, len(all))
	for _, ip := range all {
		key := addressKey{ip.device, ip.prefix}
		if at, ok := positions[key]; ok {
			entries[at].count++
		} else {
			positions[key] = len(entries)
			entries = append(entries, entry{key, 1})
		}
	}
	type conflict struct {
		first, second string
		address       netip.Addr
		a, b          netip.Prefix
	}
	seen := make(map[conflict]struct{})
	for i, a := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		for j := i; j < len(entries); j++ {
			if full() {
				return ctx.Err()
			}
			if j == i && a.count < 2 {
				continue
			}
			b := entries[j]
			key := conflict{first: a.device, second: b.device}
			duplicate := a.prefix.Addr() == b.prefix.Addr()
			if duplicate {
				key.address = a.prefix.Addr()
			} else {
				if a.prefix.Bits() == b.prefix.Bits() || !a.prefix.Overlaps(b.prefix) {
					continue
				}
				key.a, key.b = a.prefix.Masked(), b.prefix.Masked()
			}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			device := a.device + " / " + b.device
			if duplicate {
				add("duplicate-address", "warning", device, fmt.Sprintf("接口地址 %s 重复出现；须排除独立网络、VRF、虚拟网关或重复导入后再处理。", key.address))
			} else {
				add("overlapping-masks", "warning", device, fmt.Sprintf("接口网段 %s 与 %s 重叠且掩码不同；核对广播域与终端掩码。", key.a, key.b))
			}
		}
	}
	return ctx.Err()
}
