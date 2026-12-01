package audit

import (
	"encoding/binary"
	"fmt"
	"net/netip"
	"slices"
	"sort"
	"strings"

	"networkworkbench/internal/domain"
)

// DHCP has its own view parser so expanding offline review does not add device
// commands or persistence to the application/bridge layers.
func parseDHCP(d AuditDevice, parsed *auditParsed, pool *auditPool, f []string, line string, add func(string, string, string, string)) error {
	warn := func() {
		name := "全局"
		if pool != nil {
			name = pool.name
			pool.incomplete = true
		}
		add("dhcp-unparsed", "warning", d.Name, fmt.Sprintf("DHCP %s 含无效或未覆盖的地址语法；未解析部分不能视为可用地址，也不能据此判断无冲突。", name))
	}
	reserve := func(n int) error {
		parsed.spans += n
		if parsed.spans > 1024 {
			return fmt.Errorf("DHCP 地址项超过 1024 项检查上限，请缩小配置范围")
		}
		return nil
	}
	excluded := func(args []string, target *[]auditRange) error {
		if err := reserve(1); err != nil {
			return err
		}
		if len(args) < 1 || len(args) > 2 {
			warn()
			return nil
		}
		end := args[len(args)-1]
		if span, ok := auditSpan(args[0], end); ok {
			*target = append(*target, span)
		} else {
			warn()
		}
		return nil
	}
	if strings.HasPrefix(line, "dhcp server forbidden-ip ") {
		return excluded(f[3:], &parsed.excluded)
	}
	if pool == nil {
		return nil
	}
	switch {
	case line == "network" || strings.HasPrefix(line, "network "):
		args := f[1:]
		if len(args) == 3 && strings.EqualFold(args[1], "mask") {
			args = []string{args[0], args[2]}
		}
		if len(args) != 2 {
			warn()
			return nil
		}
		if prefix, ok := auditPrefix(args[0], args[1]); ok {
			pool.prefix = prefix.Masked()
		} else {
			warn()
		}
	case line == "address range" || strings.HasPrefix(line, "address range "), len(f) >= 3 && strings.EqualFold(f[0], "class") && strings.EqualFold(f[2], "range"):
		if err := reserve(1); err != nil {
			return err
		}
		pool.rangeConfigured = true
		args, class := f[2:], ""
		if strings.EqualFold(f[0], "class") {
			args, class = f[3:], f[1]
		}
		if len(args) != 2 || len(class) > 63 {
			warn()
			return nil
		}
		span, ok := auditSpan(args[0], args[1])
		if !ok {
			warn()
			return nil
		}
		// Public ranges and each class use their last configured value.
		next := auditClassRange{span, class}
		at := slices.IndexFunc(pool.ranges, func(r auditClassRange) bool { return strings.EqualFold(r.class, class) })
		if at >= 0 {
			pool.ranges[at] = next
		} else {
			pool.ranges = append(pool.ranges, next)
		}
	case strings.HasPrefix(line, "forbidden-ip "):
		if err := reserve(len(f) - 1); err != nil {
			return err
		}
		for _, value := range f[1:] {
			if span, ok := auditSpan(value, value); ok {
				pool.excluded = append(pool.excluded, span)
			} else {
				warn()
			}
		}
	case strings.HasPrefix(line, "forbidden-ip-range "):
		return excluded(f[1:], &pool.excluded)
	case strings.HasPrefix(line, "static-bind ip-address "):
		if err := reserve(1); err != nil {
			return err
		}
		address, err := netip.ParseAddr(f[2])
		if err != nil || !domain.ValidIPv4Unicast(address) {
			warn()
			return nil
		}
		// V5 splits client identity into another command; V7 puts it on this line.
		// Record the address only, without claiming to validate the binding itself.
		if !slices.Contains(pool.bindings, address) {
			pool.bindings = append(pool.bindings, address)
		}
	}
	return nil
}

func prefixRange(prefix netip.Prefix) auditRange {
	start := prefix.Masked().Addr()
	raw := start.As4()
	end := binary.BigEndian.Uint32(raw[:]) | uint32((uint64(1)<<(32-prefix.Bits()))-1)
	binary.BigEndian.PutUint32(raw[:], end)
	return auditRange{start, netip.AddrFrom4(raw)}
}

// Sort and merge a private slice once. Candidate lookups then cost O(log n),
// including a /0 pool, without allocating an entry for every possible address.
func mergeRanges(ranges []auditRange) []auditRange {
	slices.SortFunc(ranges, func(a, b auditRange) int { return a.start.Compare(b.start) })
	result := ranges[:0]
	for _, span := range ranges {
		if n := len(result); n > 0 && span.start.Compare(result[n-1].end) <= 0 {
			if span.end.Compare(result[n-1].end) > 0 {
				result[n-1].end = span.end
			}
		} else {
			result = append(result, span)
		}
	}
	return result
}

func containsAddress(ranges []auditRange, a netip.Addr) bool {
	at := sort.Search(len(ranges), func(i int) bool { return ranges[i].start.Compare(a) > 0 })
	return at > 0 && ranges[at-1].contains(a)
}

func collectDHCP(d AuditDevice, parsed *auditParsed, report *AuditReport, add func(string, string, string, string)) {
	row := func(pool, kind, class, network string, span auditRange) {
		start, end := "", ""
		if span.start.IsValid() {
			start, end = span.start.String(), span.end.String()
		}
		report.DHCP = append(report.DHCP, AuditDHCPRange{d.Name, pool, kind, class, network, start, end})
	}
	for _, span := range parsed.excluded {
		row("", "excluded", "", "", span)
	}
	parsed.excluded = mergeRanges(parsed.excluded)
	for _, pool := range parsed.pools {
		network := ""
		if pool.prefix.IsValid() {
			network = pool.prefix.String()
		}
		for _, span := range pool.excluded {
			row(pool.name, "excluded", "", network, span)
		}
		pool.excluded = mergeRanges(pool.excluded)
		for _, address := range pool.bindings {
			row(pool.name, "static", "", network, auditRange{address, address})
		}
		for _, span := range pool.ranges {
			kind := "public"
			if span.class != "" {
				kind = "class"
			}
			row(pool.name, kind, span.class, network, span.auditRange)
			if pool.prefix.IsValid() && (!pool.prefix.Contains(span.start) || !pool.prefix.Contains(span.end)) {
				pool.incomplete = true
				add("dhcp-range-outside-network", "warning", d.Name, fmt.Sprintf("DHCP 池 %s 的地址段 %s–%s 超出网段 %s；请核对配置。", pool.name, span.start, span.end, network))
			}
		}
		if pool.rangeConfigured && !slices.ContainsFunc(pool.ranges, func(r auditClassRange) bool { return r.class == "" }) {
			add("dhcp-no-public-range", "warning", d.Name, fmt.Sprintf("DHCP 池 %s 配置了用户类或显式范围，但未识别到公共 address range；不匹配用户类的普通终端可能无法获取地址。", pool.name))
		}
		if !pool.prefix.IsValid() && (len(pool.bindings) == 0 || pool.rangeConfigured) {
			pool.incomplete = true
			add("unparsed-pool", "warning", d.Name, fmt.Sprintf("DHCP 池 %s 没有可识别的 network；未评估其动态地址分配范围。", pool.name))
		}
		if pool.incomplete {
			row(pool.name, "unparsed", "", network, auditRange{})
			continue
		}
		if !pool.prefix.IsValid() {
			continue
		} // A V5 static-only pool needs no network.
		if !pool.rangeConfigured {
			span := prefixRange(pool.prefix)
			row(pool.name, "network", "", network, span)
			pool.dynamic = []auditRange{span}
		} else {
			for _, span := range pool.ranges {
				pool.dynamic = append(pool.dynamic, span.auditRange)
			}
			pool.dynamic = mergeRanges(pool.dynamic)
		}
	}
}
