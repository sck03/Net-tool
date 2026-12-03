package audit

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"sort"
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
	addressCount := 0
	for _, p := range parsed {
		addressCount += len(p.ips)
	}
	all := make([]auditIP, 0, addressCount)
	for _, p := range parsed {
		all = append(all, p.ips...)
	}

	candidates := make([]netip.Addr, 0, len(reserved)+len(all))
	const (
		candidateReserved  = 1
		candidateInterface = 2
		candidateBinding   = 4
	)
	candidateSet := make(map[netip.Addr]uint8, len(reserved)+len(all))
	addCandidate := func(a netip.Addr, source uint8) {
		if candidateSet[a] == 0 {
			candidates = append(candidates, a)
		}
		candidateSet[a] |= source
	}
	for _, a := range reserved {
		addCandidate(a, candidateReserved)
	}
	for _, ip := range all {
		addCandidate(ip.prefix.Addr(), candidateInterface)
	}
	for _, p := range parsed {
		for _, pool := range p.pools {
			for _, address := range pool.bindings {
				addCandidate(address, candidateBinding)
			}
		}
	}

	slices.SortFunc(candidates, func(a, b netip.Addr) int { return a.Compare(b) })
	if err := addressConflictRules(ctx, all, add, full); err != nil {
		return err
	}

	type bindingOwner struct{ device, pool string }
	bindings := make(map[netip.Addr]bindingOwner)
	for i, p := range parsed {
		bound := make(map[netip.Addr]bool)
		for _, pool := range p.pools {
			for _, a := range pool.bindings {
				if full() {
					return ctx.Err()
				}
				if err := ctx.Err(); err != nil {
					return err
				}
				if bound[a] {
					add("dhcp-binding-duplicate", "warning", input.Devices[i].Name, fmt.Sprintf("静态绑定地址 %s 出现在多个 DHCP 池中，请核实客户端归属。", a))
				}
				if owner, exists := bindings[a]; exists && owner.device != input.Devices[i].Name {
					add("dhcp-binding-cross-device", "warning", owner.device+" / "+input.Devices[i].Name, fmt.Sprintf("静态绑定地址 %s 同时出现在设备 %s 的 DHCP 池 %s 与设备 %s 的 DHCP 池 %s；若属于同一广播域可能冲突，请核实客户端归属、冗余配置及 VRF。", a, owner.device, owner.pool, input.Devices[i].Name, pool.name))
				} else if !exists {
					bindings[a] = bindingOwner{input.Devices[i].Name, pool.name}
				}
				bound[a] = true
				if candidateSet[a]&candidateReserved != 0 {
					add("reserved-bound", "warning", input.Devices[i].Name, fmt.Sprintf("拟新增地址 %s 已在 DHCP 静态绑定中使用，请核实归属。", a))
				}
				if candidateSet[a]&candidateInterface != 0 {
					add("dhcp-binding-interface", "warning", input.Devices[i].Name, fmt.Sprintf("静态绑定地址 %s 同时出现在接口配置中，请核实是否冲突。", a))
				}
			}
		}
		for _, pool := range p.pools {
			if err := ctx.Err(); err != nil {
				return err
			}
			if len(pool.dynamic) == 0 {
				continue
			}
			for _, span := range pool.dynamic {
				first := sort.Search(len(candidates), func(i int) bool { return candidates[i].Compare(span.start) >= 0 })
				for index := first; index < len(candidates) && candidates[index].Compare(span.end) <= 0; index++ {
					if full() {
						return ctx.Err()
					}
					if index%128 == 0 {
						if err := ctx.Err(); err != nil {
							return err
						}
					}
					a := candidates[index]
					if bound[a] || containsAddress(pool.excluded, a) || containsAddress(p.excluded, a) {
						continue
					}
					add("dhcp-static-overlap", "warning", input.Devices[i].Name, fmt.Sprintf("静态/拟新增地址 %s 落入 DHCP 池 %s（%s）的候选分配范围且未识别到排除项。核查静态绑定与租约，并保留地址；冲突检测不能替代规划。", a, pool.name, pool.prefix))
				}
			}
		}
	}
	for _, a := range reserved {
		if full() {
			return ctx.Err()
		}
		if candidateSet[a]&candidateInterface != 0 {
			add("reserved-in-use", "warning", "拟新增静态地址", fmt.Sprintf("地址 %s 已出现在接口配置中，请核实归属。", a))
		}
		if !slices.ContainsFunc(all, func(ip auditIP) bool { return ip.prefix.Contains(a) }) {
			add("reserved-unmapped", "info", "拟新增静态地址", fmt.Sprintf("地址 %s 未落入已识别接口网段；请核对网关、路由与掩码。", a))
		}
	}

	return ctx.Err()
}

// Aggregate by address for duplicates, and by device/subnet for mask overlaps.
// Equal-length subnets cannot overlap without being identical, so never compare
// them pairwise. Each distinct subnet conflict is formatted just once.
func addressConflictRules(ctx context.Context, all []auditIP, add func(string, string, string, string), full func() bool) error {
	type subnet struct {
		device string
		prefix netip.Prefix
	}
	type network struct {
		subnet
		first    netip.Addr
		multiple bool
	}
	type owner struct {
		device string
		count  int
	}
	addresses := make(map[netip.Addr][]owner, len(all))
	addressOrder := make([]netip.Addr, 0, len(all))
	deviceOrder := map[string]int{}
	networks := make(map[subnet]int, len(all))
	groups := [33][]network{}
	counts := [33]int{}
	for _, ip := range all {
		counts[ip.prefix.Bits()]++
	}
	for bits, count := range counts {
		groups[bits] = make([]network, 0, count)
	}
	for _, ip := range all {
		if _, ok := deviceOrder[ip.device]; !ok {
			deviceOrder[ip.device] = len(deviceOrder)
		}
		a := ip.prefix.Addr()
		owners := addresses[a]
		if owners == nil {
			addressOrder = append(addressOrder, a)
		}
		at := slices.IndexFunc(owners, func(o owner) bool { return o.device == ip.device })
		if at < 0 {
			addresses[a] = append(owners, owner{ip.device, 1})
		} else {
			owners[at].count++
		}
		key := subnet{ip.device, ip.prefix.Masked()}
		bits := ip.prefix.Bits()
		if at, ok := networks[key]; ok {
			groups[bits][at].multiple = groups[bits][at].multiple || groups[bits][at].first != a
		} else {
			networks[key] = len(groups[bits])
			groups[bits] = append(groups[bits], network{key, a, false})
		}
	}
	orderedPair := func(a, b string) string {
		if deviceOrder[a] > deviceOrder[b] {
			a, b = b, a
		}
		return a + " / " + b
	}
	for _, address := range addressOrder {
		if err := ctx.Err(); err != nil {
			return err
		}
		owners := addresses[address]
		for i, a := range owners {
			for j := i; j < len(owners); j++ {
				if full() {
					return ctx.Err()
				}
				if i == j && a.count < 2 {
					continue
				}
				add("duplicate-address", "warning", orderedPair(a.device, owners[j].device), fmt.Sprintf("接口地址 %s 重复出现；须排除独立网络、VRF、虚拟网关或重复导入后再处理。", address))
			}
		}
	}
	for bits, group := range groups {
		for _, a := range group {
			if err := ctx.Err(); err != nil {
				return err
			}
			for longer := bits + 1; longer < len(groups); longer++ {
				for _, b := range groups[longer] {
					if full() {
						return ctx.Err()
					}
					if !a.prefix.Contains(b.prefix.Addr()) || (!a.multiple && !b.multiple && a.first == b.first) {
						continue
					}
					first, second := a, b
					if deviceOrder[first.device] > deviceOrder[second.device] {
						first, second = second, first
					}
					add("overlapping-masks", "warning", orderedPair(first.device, second.device), fmt.Sprintf("接口网段 %s 与 %s 重叠且掩码不同；核对广播域与终端掩码。", first.prefix, second.prefix))
				}
			}
		}
	}
	return ctx.Err()
}
