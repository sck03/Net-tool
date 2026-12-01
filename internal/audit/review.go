package audit

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"networkworkbench/internal/domain"
)

func ReviewConfigs(ctx context.Context, input AuditInput) (AuditReport, error) {
	if err := ctx.Err(); err != nil {
		return AuditReport{}, err
	}
	r := AuditReport{Findings: []AuditFinding{}, Addresses: []AuditAddress{}, DHCP: []AuditDHCPRange{}, Limitations: []string{
		"离线规则检查，仅解析部分 Comware IPv4 配置；未识别的功能没有通过验证的含义。",
		"未采集接线、运行状态、DHCP 租约、VRF、IRF 或虚拟网关；跨设备相同地址/网段可能合法，须核对实际广播域。",
		"分支由导入者选择，不能证明型号、Release 或命令支持；检查结果不能自动下发或认证真实设备。",
		"输入仅用于本次检查；报告不包含配置原文和凭据。拟新增静态地址仍须核对资产、ARP 与 DHCP 租约。",
		"NAT Server 仅识别接口下的单个 inside IPv4；不模拟会话、策略路由、反向代理、DDNS 或公网可达性。",
		"DHCP 摘要列出配置范围，尚未扣除排除项、接口地址和租约；不模拟用户类匹配或验证客户端标识。静态绑定只提取 IPv4，不输出 MAC 或客户端 ID。",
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
		if e != nil || !domain.ValidIPv4Unicast(a) {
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

		if err := parseDevice(ctx, d, &parsed[i], add); err != nil {
			return r, err
		}
	}
	addressCount, rangeCount := 0, 0
	for _, p := range parsed {
		addressCount += len(p.ips)
		rangeCount += len(p.pools) + p.spans
	}
	r.Addresses = make([]AuditAddress, 0, addressCount)
	r.DHCP = make([]AuditDHCPRange, 0, rangeCount)
	for i, d := range input.Devices {
		for _, ip := range parsed[i].ips {
			r.Addresses = append(r.Addresses, AuditAddress{ip.device, ip.iface, ip.prefix.String(), ip.prefix.Masked().String()})
		}
		collectDHCP(d, &parsed[i], &r, add)
	}
	if err := crossDeviceRules(ctx, input, parsed, reserved, add, func() bool { return len(r.Findings) >= 512 }); err != nil {
		return r, err
	}
	if len(r.Findings) == 512 {
		r.Findings = append(r.Findings, AuditFinding{"findings-truncated", "warning", "检查范围", "结果达到 512 项上限，后续发现未列出；请拆分配置后重新检查。"})
	}
	r.Findings = append(r.Findings, AuditFinding{"coverage", "info", "检查范围", "检查完成不代表可直接部署；这里只分析输入中的已识别规则，在线能力和最终生效配置需另行读取确认。"})
	return r, nil
}
