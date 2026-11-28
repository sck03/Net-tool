package simulator

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/domain"
)

func vlanID(text string) (int, error) {
	id, err := strconv.Atoi(text)
	if err != nil || id < 1 || id > domain.MaxVLANID {
		return 0, fmt.Errorf("VLAN 须为 1–4094 的整数")
	}
	return id, nil
}

// Validate each supported command before touching machine data or the view.
// Unsupported syntax is an error, not a successful vendor-shell emulation.
func (s *session) configure(cmd string) (string, error) {
	m := &s.m.data
	switch {
	case strings.HasPrefix(cmd, "sysname "):
		name := strings.TrimPrefix(cmd, "sysname ")
		if err := domain.ValidateIntent(domain.Intent{Sysname: &name}); err != nil {
			return "", err
		}
		changed := m.State.Sysname != name
		m.State.Sysname = name
		return s.persistIf(changed)
	case strings.HasPrefix(cmd, "vlan "):
		id, err := vlanID(strings.TrimPrefix(cmd, "vlan "))
		if err != nil {
			return "", err
		}
		_, exists := m.State.VLANs[id]
		if !exists {
			m.State.VLANs[id] = ""
		}
		s.scope, s.object = "vlan", strconv.Itoa(id)
		return s.persistIf(!exists)
	case strings.HasPrefix(cmd, "undo vlan "):
		id, err := vlanID(strings.TrimPrefix(cmd, "undo vlan "))
		if err != nil {
			return "", err
		}
		if err := domain.ValidateIntent(domain.Intent{VLANs: []domain.VLANChange{{ID: id, Delete: true}}}); err != nil {
			return "", err
		}
		for _, p := range m.State.Interfaces {
			if p.Mode == "access" && p.AccessVLAN == id || p.Mode == "trunk" && (p.PVID == id || slices.Contains(p.Allowed, id)) || p.Name == "Vlan-interface"+strconv.Itoa(id) {
				return "", fmt.Errorf("VLAN 仍被接口引用，请先调整接口")
			}
		}
		_, exists := m.State.VLANs[id]
		delete(m.State.VLANs, id)
		return s.persistIf(exists)
	case s.scope == "vlan" && (strings.HasPrefix(cmd, "name ") || cmd == "undo name"):
		id, _ := strconv.Atoi(s.object)
		name := strings.TrimPrefix(cmd, "name ")
		if cmd == "undo name" {
			name = ""
		}
		if _, exists := m.State.VLANs[id]; !exists {
			return "", fmt.Errorf("VLAN 已不存在")
		}
		if err := domain.ValidateIntent(domain.Intent{VLANs: []domain.VLANChange{{ID: id, Name: &name}}}); err != nil {
			return "", err
		}
		changed := m.State.VLANs[id] != name
		m.State.VLANs[id] = name
		return s.persistIf(changed)
	case strings.HasPrefix(cmd, "interface "):
		name := strings.TrimPrefix(cmd, "interface ")
		if _, ok := m.State.Interfaces[name]; !ok {
			return "", fmt.Errorf("接口不存在")
		}
		s.scope, s.object = "interface", name
		return "", nil
	case s.scope == "interface":
		return s.configureInterface(cmd)
	case strings.HasPrefix(cmd, "ip route-static ") || strings.HasPrefix(cmd, "undo ip route-static "):
		deleting := strings.HasPrefix(cmd, "undo ")
		parsed, err := comware.ParseConfig(strings.TrimPrefix(cmd, "undo ") + "\n#\nreturn")
		if err != nil || len(parsed.Routes) != 1 || len(parsed.Unknown) != 0 {
			return "", fmt.Errorf("路由命令无效")
		}
		r := parsed.Routes[0]
		if err := domain.ValidateIntent(domain.Intent{Routes: []domain.RouteChange{{Route: r, Delete: deleting}}}); err != nil {
			return "", err
		}
		exists := slices.Contains(m.State.Routes, r)
		if exists == !deleting {
			return s.persistIf(false)
		}
		if !deleting && len(m.State.Routes) >= domain.MaxRoutes {
			return "", fmt.Errorf("静态路由超过 %d 条读取上限", domain.MaxRoutes)
		}
		if deleting {
			m.State.Routes = slices.DeleteFunc(m.State.Routes, func(value domain.Route) bool { return value == r })
		} else {
			m.State.Routes = append(m.State.Routes, r)
		}
		return s.persistIf(true)
	case cmd == "ssh server enable":
		changed := !m.State.SSHEnabled
		m.State.SSHEnabled = true
		return s.persistIf(changed)
	case strings.HasPrefix(cmd, "local-user "):
		fields := strings.Fields(cmd)
		if len(fields) != 2 && !(len(fields) == 4 && fields[2] == "class" && fields[3] == "manage" && m.Identity.OS == "comware7") {
			return "", fmt.Errorf("本地用户命令无效")
		}
		name := fields[1]
		if !domain.NamePattern.MatchString(name) {
			return "", fmt.Errorf("本地用户名无效")
		}
		exists := slices.Contains(m.State.SSHUsers, name)
		if !exists && len(m.State.SSHUsers) >= domain.MaxSSHUsers {
			return "", fmt.Errorf("用户超过 %d 个读取上限", domain.MaxSSHUsers)
		}
		if !exists {
			m.State.SSHUsers = append(m.State.SSHUsers, name)
		}
		s.scope, s.object = "user", name
		return s.persistIf(!exists)
	case s.scope == "user" && strings.HasPrefix(cmd, "password simple "):
		password := strings.TrimPrefix(cmd, "password simple ")
		if password == "" || !domain.ValidText(password, 1024) {
			return "", fmt.Errorf("密码为空、过长或包含不支持的字符")
		}
		if m.Users == nil {
			m.Users = map[string]string{}
		}
		changed := m.Users[s.object] != password
		m.Users[s.object] = password
		return s.persistIf(changed)
	case cmd == "user-interface vty 0 4":
		s.scope = "vty"
		return "", nil
	case s.scope == "user" && (cmd == "service-type ssh" || cmd == "authorization-attribute user-role network-admin" && m.Identity.OS == "comware7" || cmd == "authorization-attribute level 3" && m.Identity.OS == "comware5"):
		return "", nil
	case s.scope == "vty" && (cmd == "authentication-mode scheme" || cmd == "protocol inbound ssh"):
		return "", nil
	case strings.HasPrefix(cmd, "ssh user "):
		fields := strings.Fields(cmd)
		if len(fields) == 7 && slices.Contains(m.State.SSHUsers, fields[2]) && strings.Join(fields[3:], " ") == "service-type stelnet authentication-type password" {
			return "", nil
		}
	}
	return "", fmt.Errorf("模拟器未实现此命令")
}

func (s *session) configureInterface(cmd string) (string, error) {
	m := &s.m.data
	before, exists := m.State.Interfaces[s.object]
	if !exists {
		return "", fmt.Errorf("接口不存在")
	}
	p := before
	change := domain.InterfaceChange{Name: p.Name}
	var err error
	switch {
	case cmd == "undo description":
		p.Description = ""
	case strings.HasPrefix(cmd, "description "):
		p.Description = strings.TrimPrefix(cmd, "description ")
		change.Description = &p.Description
	case cmd == "shutdown":
		p.Enabled = false
	case cmd == "undo shutdown":
		p.Enabled = true
	case strings.HasPrefix(cmd, "port link-type "):
		p, err = comware.SwitchportMode(p, strings.TrimPrefix(cmd, "port link-type "))
		change.Mode = &p.Mode
	case strings.HasPrefix(cmd, "port access vlan ") || cmd == "undo port access vlan":
		if p.Mode != "access" {
			return "", fmt.Errorf("此命令需要 Access 接口")
		}
		p.AccessVLAN = 1
		if cmd != "undo port access vlan" {
			p.AccessVLAN, err = vlanID(strings.TrimPrefix(cmd, "port access vlan "))
		}
	case strings.HasPrefix(cmd, "port trunk pvid vlan "):
		if p.Mode != "trunk" {
			return "", fmt.Errorf("此命令需要 Trunk 接口")
		}
		p.PVID, err = vlanID(strings.TrimPrefix(cmd, "port trunk pvid vlan "))
	case strings.HasPrefix(cmd, "port trunk permit vlan ") || strings.HasPrefix(cmd, "undo port trunk permit vlan "):
		if p.Mode != "trunk" {
			return "", fmt.Errorf("此命令需要 Trunk 接口")
		}
		values, parseErr := comware.ParseVLANs(strings.TrimPrefix(strings.TrimPrefix(cmd, "undo "), "port trunk permit vlan "))
		if parseErr != nil {
			return "", parseErr
		}
		p.Allowed = combine(p.Allowed, values, strings.HasPrefix(cmd, "undo "))
		if len(p.Allowed) > len(before.Allowed) {
			total := len(p.Allowed) - len(before.Allowed)
			for _, item := range m.State.Interfaces {
				total += len(item.Allowed)
			}
			if total > domain.MaxVLANExpansion {
				return "", fmt.Errorf("累计 Trunk VLAN 超过 %d 项读取上限", domain.MaxVLANExpansion)
			}
		}
	case cmd == "undo ip address":
		p.IPv4 = ""
		change.IPv4 = &p.IPv4
	case strings.HasPrefix(cmd, "ip address ") || strings.HasPrefix(cmd, "undo ip address "):
		deleting := strings.HasPrefix(cmd, "undo ")
		parsed, parseErr := comware.ParseConfig("interface " + p.Name + "\n " + strings.TrimPrefix(cmd, "undo ") + "\n#\nreturn")
		if parseErr != nil || parsed.Interfaces[p.Name].IPv4 == "" || len(parsed.Interfaces[p.Name].Unknown) != 0 {
			return "", fmt.Errorf("接口 IPv4 地址无效")
		}
		p.IPv4 = parsed.Interfaces[p.Name].IPv4
		if deleting {
			if before.IPv4 != p.IPv4 {
				return "", fmt.Errorf("待删除的接口地址不匹配")
			}
			p.IPv4 = ""
		}
		change.IPv4 = &p.IPv4
	default:
		return "", fmt.Errorf("模拟器未实现此接口命令")
	}
	if err != nil {
		return "", err
	}
	if err := domain.ValidateIntent(domain.Intent{Interfaces: []domain.InterfaceChange{change}}); err != nil {
		return "", err
	}
	if change.IPv4 != nil {
		if err := comware.ValidateInterfaceIPv4(m.Identity.OS, before, p.IPv4); err != nil {
			return "", err
		}
	}
	changed := p.Description != before.Description || p.Enabled != before.Enabled || p.Mode != before.Mode || p.AccessVLAN != before.AccessVLAN || p.PVID != before.PVID || p.IPv4 != before.IPv4 || !slices.Equal(p.Allowed, before.Allowed)
	m.State.Interfaces[s.object] = p
	return s.persistIf(changed)
}

func (s *session) persistIf(changed bool) (string, error) {
	if !changed && !s.m.dirty {
		return "", nil
	}
	return s.persist("")
}
