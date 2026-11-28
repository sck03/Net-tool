// Package simulator is an isolated, persistent device emulator. It never opens a socket.
package simulator

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"networkworkbench/internal/adapters/commands"
	"networkworkbench/internal/adapters/comware"
	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

// StartupConfig keeps authentication alongside the configuration it belongs to.
// Secrets stay inside the encrypted simulator record and never enter CLI output.
type StartupConfig struct {
	Text  string            `json:"text"`
	Users map[string]string `json:"users"`
}

type stateRepository interface {
	Get(kind, id string, value any) error
	Put(kind, id string, value any) error
}

type Machine struct {
	Identity domain.Identity          `json:"identity"`
	State    domain.State             `json:"state"`
	Main     string                   `json:"main"`
	Backup   string                   `json:"backup"`
	Files    map[string]StartupConfig `json:"files"`
	Users    map[string]string        `json:"users"`
}
type Connector struct {
	repo     stateRepository
	mu       sync.Mutex
	machines map[string]*machine
}
type machine struct {
	mu    sync.Mutex
	data  Machine
	fault string
	refs  int // Guarded by Connector.mu; data and dirty use machine.mu.
	dirty bool
}

func New(repo stateRepository) *Connector {
	return &Connector{repo: repo, machines: map[string]*machine{}}
}
func (c *Connector) Forget(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.machines, id)
}
func (c *Connector) Open(ctx context.Context, d domain.Device, e domain.Endpoint, credentials domain.Credentials) (ports.Session, error) {
	if e.Kind != "sim" {
		return nil, fmt.Errorf("模拟器只接受模拟端点")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if f, ok := commands.Lookup(d.Platform); ok && f.ReadOnly {
		return &readonlySession{platform: d.Platform}, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	m := c.machines[d.ID]
	if m == nil {
		var value Machine
		err := c.repo.Get("sim", d.ID, &value)
		if errors.Is(err, ports.ErrNotFound) {
			value = Initial(d)
		} else if err != nil {
			return nil, err
		}
		m = &machine{data: value}
		c.machines[d.ID] = m
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	password, known := m.data.Users[credentials.Username]
	if credentials.Username != "" && (!known || credentials.Password != password || !m.data.State.SSHEnabled || !slices.Contains(m.data.State.SSHUsers, credentials.Username)) {
		if m.refs == 0 && !m.dirty {
			delete(c.machines, d.ID)
		}
		return nil, fmt.Errorf("模拟 SSH 认证失败")
	}
	m.refs++
	return &session{owner: c, id: d.ID, m: m}, nil
}
func (c *Connector) Fault(id, value string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	m := c.machines[id]
	if m == nil {
		return fmt.Errorf("请先连接模拟设备")
	}
	allowed := map[string]bool{"": true, "command": true, "save": true, "verify": true, "reboot": true}
	if !allowed[value] {
		return fmt.Errorf("故障类型无效")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fault = value
	return nil
}
func Initial(d domain.Device) Machine {
	model := "S5120-28C-EI"
	version := "SIM H3C Comware Software, Version 5.20, Release 2220P99"
	if d.Platform == "comware7" {
		model = "MSR3610-X1-DP"
		version = "SIM H3C Comware Software, Version 7.1.070, Release 0821P99"
	}
	raw := "version 5.20\n#\nsysname LAB-SW01\n#\nvlan 10\n name OFFICE\n#\ninterface GigabitEthernet1/0/1\n description Office-01\n port access vlan 10\n#\ninterface GigabitEthernet1/0/2\n#\ninterface GigabitEthernet1/0/24\n description Uplink\n port link-type trunk\n port trunk permit vlan 10\n#\ninterface Vlan-interface1\n ip address 192.0.2.10 255.255.255.0\n#\nreturn"
	if d.Platform == "comware7" {
		raw = "version 7.1.070\n#\nsysname LAB-R01\n#\ninterface GigabitEthernet0/0\n port link-mode route\n ip address 192.0.2.1 255.255.255.0\n#\ninterface GigabitEthernet0/1\n port link-mode route\n#\nip route-static 0.0.0.0 0.0.0.0 192.0.2.254\n#\nreturn"
	}
	state, _ := comware.ParseConfig(raw)
	return Machine{Identity: domain.Identity{Vendor: "h3c", Model: model, OS: d.Platform, Software: version, Serial: "SIM-" + d.ID, Mode: "standalone"}, State: state, Main: "flash:/startup.cfg", Backup: "flash:/startup.cfg", Files: map[string]StartupConfig{"flash:/startup.cfg": {Text: raw, Users: map[string]string{}}}, Users: map[string]string{}}
}

type session struct {
	owner  *Connector
	id     string
	m      *machine
	scope  string
	object string
	closed bool
}

func (s *session) Close() error {
	s.owner.mu.Lock()
	defer s.owner.mu.Unlock()
	s.m.mu.Lock()
	defer s.m.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	s.m.refs--
	if s.m.refs != 0 {
		return nil
	}
	// Do not evict the sole copy of a mutation whose durable write failed.
	if s.m.dirty {
		if _, err := s.persist(""); err != nil {
			return err
		}
	}
	if s.owner.machines[s.id] == s.m {
		delete(s.owner.machines, s.id)
	}
	return nil
}
func (s *session) Closed() bool { s.m.mu.Lock(); defer s.m.mu.Unlock(); return s.closed }
func (s *session) Execute(ctx context.Context, step domain.Step) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	s.m.mu.Lock()
	defer s.m.mu.Unlock()
	if s.closed {
		return "", fmt.Errorf("模拟会话已关闭")
	}
	m := &s.m.data
	cmd := step.Command
	switch cmd {
	case "display version":
		return m.Identity.Software + "\nH3C " + m.Identity.Model + " uptime is 1 day", nil
	case "display device manuinfo":
		return "DEVICE_SERIAL_NUMBER: " + m.Identity.Serial + "\nDEVICE_NAME: " + m.Identity.Model, nil
	case "display irf":
		return "Mode: " + m.Identity.Mode, nil
	case "display current-configuration":
		if s.m.fault == "verify" && s.scope == "changed" {
			s.m.fault = ""
			m.State.Sysname = "EXTERNAL-CHANGE"
			s.m.dirty = true
		}
		return Render(m.State), nil
	case "display startup":
		main, backup := m.Main, m.Backup
		if main == "" {
			main = "NULL"
		}
		if backup == "" {
			backup = "NULL"
		}
		return "Next main startup saved-configuration file: " + main + "\nNext backup startup saved-configuration file: " + backup, nil
	case "display interface brief":
		return Render(m.State), nil
	case "display vlan":
		return fmt.Sprint(m.State.VLANs), nil
	case "display ip routing-table":
		return fmt.Sprint(m.State.Routes), nil
	case "display saved-configuration":
		return m.Files[m.Main].Text, nil
	}
	for _, q := range commands.Queries(m.Identity.OS) {
		if cmd == q {
			return "SIM query fixture: no operational data for " + q, nil
		}
	}
	if strings.HasPrefix(cmd, "more ") {
		v, ok := m.Files[strings.TrimPrefix(cmd, "more ")]
		if !ok {
			return "", fmt.Errorf("启动文件不存在")
		}
		return v.Text, nil
	}
	if s.m.fault == "command" && step.Effect == "possible" {
		s.m.fault = ""
		return "", fmt.Errorf("模拟：命令被设备拒绝")
	}
	if cmd == "system-view" {
		s.scope = "system"
		return "", nil
	}
	if cmd == "quit" {
		s.scope = "system"
		return "", nil
	}
	if cmd == "return" {
		s.scope = "changed"
		return "", nil
	}
	if strings.HasPrefix(cmd, "reset saved-configuration ") {
		if len(step.Replies) != 1 || step.Replies[0].Answer != "y" {
			return "", fmt.Errorf("重置确认规则不匹配")
		}
		kind := strings.TrimPrefix(cmd, "reset saved-configuration ")
		old := ""
		if kind == "main" {
			old = m.Main
			m.Main = ""
		} else if kind == "backup" {
			old = m.Backup
			m.Backup = ""
		} else {
			return "", fmt.Errorf("未知启动指针")
		}
		if old != m.Main && old != m.Backup {
			delete(m.Files, old)
		}
		return s.persist("Configuration cleared successfully")
	}
	if cmd == "reboot" {
		if len(step.Replies) != 2 || step.Replies[0].Answer != "n" || step.Replies[1].Answer != "y" {
			return "", fmt.Errorf("重启必须拒绝保存旧配置")
		}
		if s.m.fault == "reboot" {
			s.m.fault = ""
			return "", fmt.Errorf("模拟：重启观察超时")
		}
		if m.Main != "" || m.Backup != "" {
			startup, ok := m.Files[m.Main]
			if !ok {
				startup, ok = m.Files[m.Backup]
			}
			if !ok {
				return "", fmt.Errorf("启动文件不存在")
			}
			state, err := comware.ParseConfig(startup.Text)
			if err != nil {
				return "", err
			}
			m.State = state
			m.Users = maps.Clone(startup.Users)
		} else {
			names := []string{}
			for name := range m.State.Interfaces {
				names = append(names, name)
			}
			raw := "version 7.1\n#\nsysname H3C\n#\n"
			sort.Strings(names)
			for _, name := range names {
				raw += "interface " + name + "\n"
				if m.Identity.OS == "comware7" && strings.HasPrefix(name, "GigabitEthernet") {
					raw += " port link-mode route\n"
				}
				raw += "#\n"
			}
			raw += "return"
			m.State, _ = comware.ParseConfig(raw)
			m.Users = map[string]string{}
		}
		s.scope = ""
		return s.persist("Reboot complete")
	}
	if cmd == "save force" {
		if s.m.fault == "save" {
			s.m.fault = ""
			return "", fmt.Errorf("模拟：保存失败（存储不可写）")
		}
		m.Main = "flash:/startup.cfg"
		m.Files[m.Main] = StartupConfig{Text: Render(m.State), Users: maps.Clone(m.Users)}
		return s.persist("Configuration saved successfully")
	}
	if strings.HasPrefix(cmd, "sysname ") {
		m.State.Sysname = strings.TrimPrefix(cmd, "sysname ")
		return s.persist("")
	}
	if strings.HasPrefix(cmd, "vlan ") {
		id, _ := strconv.Atoi(strings.TrimPrefix(cmd, "vlan "))
		if _, ok := m.State.VLANs[id]; !ok {
			m.State.VLANs[id] = ""
		}
		s.scope = "vlan"
		s.object = strconv.Itoa(id)
		return s.persist("")
	}
	if strings.HasPrefix(cmd, "undo vlan ") {
		id, _ := strconv.Atoi(strings.TrimPrefix(cmd, "undo vlan "))
		delete(m.State.VLANs, id)
		return s.persist("")
	}
	if s.scope == "vlan" && (strings.HasPrefix(cmd, "name ") || cmd == "undo name") {
		id, _ := strconv.Atoi(s.object)
		name := strings.TrimPrefix(cmd, "name ")
		if cmd == "undo name" {
			name = ""
		}
		m.State.VLANs[id] = name
		return s.persist("")
	}
	if strings.HasPrefix(cmd, "interface ") {
		s.scope = "interface"
		s.object = strings.TrimPrefix(cmd, "interface ")
		if _, ok := m.State.Interfaces[s.object]; !ok {
			return "", fmt.Errorf("接口不存在")
		}
		return "", nil
	}
	if s.scope == "interface" {
		p := m.State.Interfaces[s.object]
		switch {
		case cmd == "undo description":
			p.Description = ""
		case strings.HasPrefix(cmd, "description "):
			p.Description = strings.TrimPrefix(cmd, "description ")
		case cmd == "shutdown":
			p.Enabled = false
		case cmd == "undo shutdown":
			p.Enabled = true
		case strings.HasPrefix(cmd, "port link-type "):
			p.Mode = strings.TrimPrefix(cmd, "port link-type ")
		case strings.HasPrefix(cmd, "port access vlan "):
			p.AccessVLAN, _ = strconv.Atoi(strings.TrimPrefix(cmd, "port access vlan "))
		case cmd == "undo port access vlan":
			p.AccessVLAN = 1
		case strings.HasPrefix(cmd, "port trunk pvid vlan "):
			p.PVID, _ = strconv.Atoi(strings.TrimPrefix(cmd, "port trunk pvid vlan "))
		case strings.HasPrefix(cmd, "port trunk permit vlan "):
			v, e := comware.ParseVLANs(strings.TrimPrefix(cmd, "port trunk permit vlan "))
			if e != nil {
				return "", e
			}
			p.Allowed = combine(p.Allowed, v, false)
		case strings.HasPrefix(cmd, "undo port trunk permit vlan "):
			v, e := comware.ParseVLANs(strings.TrimPrefix(cmd, "undo port trunk permit vlan "))
			if e != nil {
				return "", e
			}
			p.Allowed = combine(p.Allowed, v, true)
		case strings.HasPrefix(cmd, "undo ip address "):
			p.IPv4 = ""
		case strings.HasPrefix(cmd, "ip address "):
			parsed, e := comware.ParseConfig("interface " + p.Name + "\n " + cmd + "\n#\nreturn")
			if e != nil {
				return "", e
			}
			address := parsed.Interfaces[p.Name].IPv4
			if address == "" || domain.ValidateIntent(domain.Intent{Interfaces: []domain.InterfaceChange{{Name: p.Name, IPv4: &address}}}) != nil {
				return "", fmt.Errorf("接口 IPv4 地址无效")
			}
			p.IPv4 = address
		default:
			return "", fmt.Errorf("模拟器未实现此接口命令")
		}
		m.State.Interfaces[s.object] = p
		return s.persist("")
	}
	if strings.HasPrefix(cmd, "ip route-static ") || strings.HasPrefix(cmd, "undo ip route-static ") {
		del := strings.HasPrefix(cmd, "undo ")
		v := strings.TrimPrefix(cmd, "undo ")
		parsed, e := comware.ParseConfig(v + "\n#\nreturn")
		if e != nil || len(parsed.Routes) != 1 {
			return "", fmt.Errorf("路由命令无效")
		}
		r := parsed.Routes[0]
		if !del && domain.ValidateIntent(domain.Intent{Routes: []domain.RouteChange{{Route: r}}}) != nil {
			return "", fmt.Errorf("路由下一跳无效")
		}
		routes := []domain.Route{}
		for _, cur := range m.State.Routes {
			if cur != r {
				routes = append(routes, cur)
			}
		}
		if !del {
			routes = append(routes, r)
		}
		m.State.Routes = routes
		return s.persist("")
	}
	if cmd == "ssh server enable" {
		m.State.SSHEnabled = true
		return s.persist("")
	}
	if strings.HasPrefix(cmd, "local-user ") {
		s.scope = "user"
		s.object = strings.Fields(cmd)[1]
		if !slices.Contains(m.State.SSHUsers, s.object) {
			m.State.SSHUsers = append(m.State.SSHUsers, s.object)
		}
		return s.persist("")
	}
	if s.scope == "user" && strings.HasPrefix(cmd, "password simple ") {
		if m.Users == nil {
			m.Users = map[string]string{}
		}
		m.Users[s.object] = strings.TrimPrefix(cmd, "password simple ")
		return s.persist("")
	}
	if strings.HasPrefix(cmd, "user-interface ") {
		s.scope = "vty"
		return "", nil
	}
	if strings.HasPrefix(cmd, "service-type ") || strings.HasPrefix(cmd, "authorization-attribute ") || strings.HasPrefix(cmd, "authentication-mode ") || strings.HasPrefix(cmd, "protocol inbound ") || strings.HasPrefix(cmd, "ssh user ") {
		return "", nil
	}
	return "", fmt.Errorf("模拟器未实现此命令")
}
func (s *session) persist(output string) (string, error) {
	s.m.dirty = true
	if err := s.owner.repo.Put("sim", s.id, s.m.data); err != nil {
		return "", err
	}
	s.m.dirty = false
	return output, nil
}
func combine(a, b []int, remove bool) []int {
	set := map[int]bool{}
	for _, v := range a {
		set[v] = true
	}
	for _, v := range b {
		if remove {
			delete(set, v)
		} else {
			set[v] = true
		}
	}
	out := []int{}
	for v := range set {
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}
func Render(s domain.State) string {
	lines := []string{"version 7.1", "#", "sysname " + s.Sysname, "#"}
	vlans := []int{}
	for id := range s.VLANs {
		if id != 1 || s.VLANs[id] != "" {
			vlans = append(vlans, id)
		}
	}
	sort.Ints(vlans)
	for _, id := range vlans {
		lines = append(lines, fmt.Sprintf("vlan %d", id))
		if s.VLANs[id] != "" {
			lines = append(lines, " name "+s.VLANs[id])
		}
		lines = append(lines, "#")
	}
	names := []string{}
	for n := range s.Interfaces {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		p := s.Interfaces[name]
		lines = append(lines, "interface "+name)
		if p.Description != "" {
			lines = append(lines, " description "+p.Description)
		}
		if !p.Enabled {
			lines = append(lines, " shutdown")
		}
		if p.Mode == "route" && !strings.HasPrefix(name, "Vlan-interface") {
			lines = append(lines, " port link-mode route")
		}
		if p.Mode == "trunk" {
			lines = append(lines, " port link-type trunk")
			if !has(p.Allowed, 1) {
				lines = append(lines, " undo port trunk permit vlan 1")
			}
			extras := []string{}
			for _, v := range p.Allowed {
				if v != 1 {
					extras = append(extras, strconv.Itoa(v))
				}
			}
			if len(extras) > 0 {
				lines = append(lines, " port trunk permit vlan "+strings.Join(extras, " "))
			}
			if p.PVID != 1 {
				lines = append(lines, fmt.Sprintf(" port trunk pvid vlan %d", p.PVID))
			}
		}
		if p.Mode == "access" && p.AccessVLAN != 1 {
			lines = append(lines, fmt.Sprintf(" port access vlan %d", p.AccessVLAN))
		}
		if p.IPv4 != "" {
			ip, mask := comware.IPMask(p.IPv4)
			lines = append(lines, " ip address "+ip+" "+mask)
		}
		for _, u := range p.Unknown {
			lines = append(lines, " "+u)
		}
		lines = append(lines, "#")
	}
	for _, r := range s.Routes {
		ip, mask := comware.IPMask(r.Prefix)
		lines = append(lines, "ip route-static "+ip+" "+mask+" "+r.NextHop)
	}
	if s.SSHEnabled {
		lines = append(lines, "ssh server enable")
	}
	for _, u := range s.SSHUsers {
		lines = append(lines, "#", "local-user "+u, " service-type ssh", "#")
	}
	lines = append(lines, s.Unknown...)
	lines = append(lines, "#", "return")
	return strings.Join(lines, "\n")
}
func has(vs []int, v int) bool {
	for _, x := range vs {
		if x == v {
			return true
		}
	}
	return false
}
