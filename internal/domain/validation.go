package domain

import (
	"fmt"
	"net/netip"
	"regexp"
	"strings"
	"unicode"
)

func ValidText(s string, max int) bool {
	return len(s) <= max && !strings.ContainsAny(s, ";?\"'\\") && !strings.Contains(s, "${") && !strings.ContainsFunc(s, unicode.IsControl)
}

var NamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,31}$`)
var serialPortPattern = regexp.MustCompile(`^(COM[1-9][0-9]*|/dev/[A-Za-z0-9_./-]+)$`)

func ValidateDevice(d Device) error {
	if strings.TrimSpace(d.Name) == "" || !ValidText(d.Name, 80) || !ValidText(d.Group, 80) {
		return fmt.Errorf("设备名称或分组无效")
	}
	if !NamePattern.MatchString(d.Platform) {
		return fmt.Errorf("系统标识无效")
	}
	if len(d.Endpoints) == 0 || len(d.Endpoints) > 8 {
		return fmt.Errorf("需要 1–8 个接入端点")
	}
	ids, addresses := map[string]bool{}, map[string]bool{}
	sim := d.Endpoints[0].Kind == "sim"
	if sim && d.Platform == AutoPlatform {
		return fmt.Errorf("模拟设备需要选择用于生成场景的系统分支")
	}
	for _, e := range d.Endpoints {
		if e.ID == "" || strings.TrimSpace(e.ID) != e.ID || !ValidText(e.ID, 128) || ids[e.ID] {
			return fmt.Errorf("端点标识为空、无效或重复")
		}
		ids[e.ID] = true
		if (e.Kind == "sim") != sim {
			return fmt.Errorf("模拟和真实设备不能共用档案")
		}
		key := EndpointKey(e)
		if addresses[key] {
			return fmt.Errorf("接入端点重复")
		}
		addresses[key] = true
		switch e.Kind {
		case "sim":
		case "ssh":
			if strings.TrimSpace(e.Host) == "" || len(e.Host) > 253 || strings.ContainsAny(e.Host, " /\\\t\r\n") || e.Port < 1 || e.Port > 65535 {
				return fmt.Errorf("SSH 地址或端口无效")
			}
		case "serial":
			if !serialPortPattern.MatchString(e.SerialPort) || e.Baud < 300 || e.Baud > 921600 || e.DataBits < 5 || e.DataBits > 8 || (e.StopBits != 1 && e.StopBits != 2) {
				return fmt.Errorf("串口参数无效")
			}
			if e.Parity != "none" && e.Parity != "odd" && e.Parity != "even" {
				return fmt.Errorf("不支持该校验方式")
			}
			if e.FlowControl != "none" {
				return fmt.Errorf("当前串口实现仅支持无流控")
			}
		default:
			return fmt.Errorf("未知接入类型")
		}
	}
	return nil
}

// IP literals are compared by address, including IPv4-mapped IPv6. DNS names
// are case-insensitive and their optional absolute-name suffix is immaterial.
func NormalizeHost(host string) string {
	if ip, err := netip.ParseAddr(host); err == nil {
		return ip.Unmap().String()
	}
	return strings.TrimSuffix(strings.ToLower(host), ".")
}

func EndpointKey(e Endpoint) string {
	switch e.Kind {
	case "ssh":
		return fmt.Sprintf("ssh/%s/%d", NormalizeHost(e.Host), e.Port)
	case "serial":
		return "serial/" + strings.ToLower(e.SerialPort)
	default:
		return e.Kind
	}
}

func ValidateIntent(i Intent) error {
	if len(i.VLANs) > MaxVLANID || len(i.Interfaces) > MaxInterfaces || len(i.Routes) > MaxRoutes {
		return fmt.Errorf("单次意图超过资源数量上限")
	}
	if i.Sysname != nil && !NamePattern.MatchString(*i.Sysname) {
		return fmt.Errorf("系统名须为 1–32 位字母、数字、点、下划线或连字符，并以字母开头")
	}
	vlan := func(v int) bool { return v >= 1 && v <= MaxVLANID }
	seen := map[string]bool{}
	for _, v := range i.VLANs {
		k := fmt.Sprint("vlan", v.ID)
		if !vlan(v.ID) || seen[k] {
			return fmt.Errorf("VLAN 无效或重复")
		}
		seen[k] = true
		if v.Name != nil && *v.Name != "" && !NamePattern.MatchString(*v.Name) {
			return fmt.Errorf("VLAN 名称无效")
		}
		if v.Delete && v.ID == 1 {
			return fmt.Errorf("不能删除缺省 VLAN 1")
		}
		if v.Delete && v.Name != nil {
			return fmt.Errorf("删除 VLAN 不能同时指定名称")
		}
	}
	expanded := 0
	for _, p := range i.Interfaces {
		if seen["if"+p.Name] {
			return fmt.Errorf("接口意图重复")
		}
		seen["if"+p.Name] = true
		if p.Description != nil && !ValidText(*p.Description, 80) {
			return fmt.Errorf("描述含控制字符或超出 80 字节")
		}
		if p.Mode != nil && *p.Mode != "access" && *p.Mode != "trunk" {
			return fmt.Errorf("端口模式无效")
		}
		for _, v := range []*int{p.AccessVLAN, p.PVID} {
			if v != nil && !vlan(*v) {
				return fmt.Errorf("VLAN 须为 1–4094")
			}
		}
		if len(p.AddVLANs) > MaxVLANID || len(p.RemoveVLANs) > MaxVLANID {
			return fmt.Errorf("Trunk VLAN 列表超过 4094 项")
		}
		expanded += len(p.AddVLANs) + len(p.RemoveVLANs)
		if expanded > MaxVLANExpansion {
			return fmt.Errorf("单次意图累计 VLAN 操作超过 %d 项", MaxVLANExpansion)
		}
		// Bounded membership validates both lists without concatenating them or
		// repeatedly scanning the opposite list in each vendor's planner.
		var memberships [4095]bool
		for _, values := range [][]int{p.AddVLANs, p.RemoveVLANs} {
			for _, v := range values {
				if !vlan(v) || memberships[v] {
					return fmt.Errorf("Trunk VLAN 无效、重复或同时添加和移除")
				}
				memberships[v] = true
			}
		}
		if p.IPv4 != nil && *p.IPv4 != "" {
			a, err := netip.ParsePrefix(*p.IPv4)
			if err != nil || !ValidIPv4Interface(a) {
				return fmt.Errorf("IPv4 接口须使用有效地址/前缀，如 192.0.2.1/24")
			}
		}
	}
	routes := make(map[Route]struct{}, len(i.Routes))
	for _, r := range i.Routes {
		p, err := netip.ParsePrefix(r.Prefix)
		if err != nil || !p.Addr().Is4() || p != p.Masked() {
			return fmt.Errorf("路由目的须为规范 IPv4 网络前缀")
		}
		n, err := netip.ParseAddr(r.NextHop)
		if err != nil || !n.Is4() || !r.Delete && !ValidIPv4Unicast(n) {
			return fmt.Errorf("路由下一跳无效")
		}
		if _, duplicate := routes[r.Route]; duplicate {
			return fmt.Errorf("路由意图重复")
		}
		routes[r.Route] = struct{}{}
	}
	if i.SSH != nil {
		if !NamePattern.MatchString(i.SSH.Username) || i.SSH.SecretRef == "" {
			return fmt.Errorf("SSH 账户和秘密引用必填")
		}
		if i.SSH.Verification.Port < 1 || i.SSH.Verification.Port > 65535 {
			return fmt.Errorf("SSH 验证端口须在 1–65535 之间")
		}
		ip, err := netip.ParseAddr(i.SSH.Verification.Host)
		if err != nil || !ValidIPv4Unicast(ip) || i.SSH.Verification.Fingerprint == "" {
			return fmt.Errorf("开局必须提供管理 IPv4 地址及核对后的 SSH 指纹")
		}
	}
	return nil
}
