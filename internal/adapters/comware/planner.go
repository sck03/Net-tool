package comware

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"networkworkbench/internal/domain"
)

func (d Driver) Plan(s domain.SnapshotView, intent domain.Intent) (domain.Plan, error) {
	if err := domain.ValidateIntent(intent); err != nil {
		return domain.Plan{}, err
	}
	intent = normalizeDescriptions(intent)
	p := domain.Plan{Kind: "change", Intent: intent, Steps: []domain.Step{}, Diff: []domain.Diff{}, Warnings: []string{"配置验证仅验证受支持字段，不证明业务流量全部可达。"}, Required: []string{"config.apply"}}
	if !s.Complete {
		return p, fmt.Errorf("采集不完整，请先解决读取问题")
	}
	// Reserve from the bounded intent, including fragmented trunk command batches.
	capacity := 2 + len(intent.VLANs)*5 + len(intent.Routes)
	for _, change := range intent.Interfaces {
		capacity += 2 + interfaceCommandCapacity(change)
	}
	p.Steps = make([]domain.Step, 0, capacity)
	p.Diff = make([]domain.Diff, 0, 1+len(intent.VLANs)*2+len(intent.Interfaces)*4+len(intent.Routes))
	add := func(cmd, purpose string) {
		p.Steps = append(p.Steps, domain.Step{Command: cmd, Purpose: purpose, Effect: "possible"})
	}
	diff := func(resource string, a, b any) {
		p.Diff = append(p.Diff, domain.Diff{Resource: resource, Before: diffValue(a), After: diffValue(b)})
	}
	require := func(cap string) {
		for _, c := range p.Required {
			if c == cap {
				return
			}
		}
		p.Required = append(p.Required, cap)
	}
	if s.RunningDiffersFromMain {
		p.Warnings = append(p.Warnings, "当前运行配置与主启动配置不同；保存会一并持久化所有其他未保存的改动。请审阅运行/启动配置。")
	}
	if intent.Sysname != nil && *intent.Sysname != s.State.Sysname {
		add("sysname "+*intent.Sysname, "设置系统名")
		diff("system.name", s.State.Sysname, *intent.Sysname)
		require("system.name")
	}
	// Keep only intended changes; the observed resource maps remain read-only.
	vlans := make(map[int]string, len(intent.VLANs))
	vlanName := func(id int) (string, bool) {
		if name, ok := vlans[id]; ok {
			return name, true
		}
		name, ok := s.State.VLANs[id]
		return name, ok
	}
	deleted := map[int]bool{}
	for _, v := range intent.VLANs {
		if v.Delete {
			deleted[v.ID] = true
		}
	}
	ensureVLAN := func(id int) error {
		if deleted[id] {
			return fmt.Errorf("VLAN %d 同时被引用和删除", id)
		}
		if _, ok := vlanName(id); !ok {
			add(fmt.Sprintf("vlan %d", id), "创建依赖 VLAN")
			add("quit", "返回系统视图")
			diff(fmt.Sprintf("vlan.%d", id), "absent", "present")
			vlans[id] = ""
			require("vlan.ensure")
		}
		return nil
	}
	for _, v := range intent.VLANs {
		if v.Delete {
			continue
		}
		if err := ensureVLAN(v.ID); err != nil {
			return p, err
		}
		currentName, _ := vlanName(v.ID)
		if v.Name != nil && *v.Name != currentName {
			add(fmt.Sprintf("vlan %d", v.ID), "进入 VLAN")
			command := "name " + *v.Name
			if *v.Name == "" {
				command = "undo name"
			}
			add(command, "设置 VLAN 名称")
			add("quit", "返回系统视图")
			diff(fmt.Sprintf("vlan.%d.name", v.ID), currentName, *v.Name)
			vlans[v.ID] = *v.Name
			require("vlan.ensure")
		}
	}
	interfaces := make(map[string]domain.Interface, len(intent.Interfaces))
	for _, change := range intent.Interfaces {
		old, ok := s.State.Interfaces[change.Name]
		if !ok || !interfaceName.MatchString(change.Name) {
			return p, fmt.Errorf("接口 %s 不在采集结果中", change.Name)
		}
		next := old
		cmds := make([]string, 0, interfaceCommandCapacity(change))
		localDiff := make([]domain.Diff, 0, min(interfaceCommandCapacity(change), 8))
		field := func(k string, a, b any, cmd string) {
			cmds = append(cmds, cmd)
			localDiff = append(localDiff, domain.Diff{Resource: "interface." + change.Name + "." + k, Before: diffValue(a), After: diffValue(b)})
		}
		if change.Description != nil && *change.Description != old.Description {
			cmd := "description " + *change.Description
			if *change.Description == "" {
				cmd = "undo description"
			}
			field("description", old.Description, *change.Description, cmd)
			next.Description = *change.Description
			require("interface.description")
		}
		if change.Enabled != nil && *change.Enabled != old.Enabled {
			cmd := "undo shutdown"
			if !*change.Enabled {
				cmd = "shutdown"
			}
			field("enabled", old.Enabled, *change.Enabled, cmd)
			next.Enabled = *change.Enabled
			require("interface.admin_state")
		}
		structural := change.Mode != nil || change.AccessVLAN != nil || change.PVID != nil || len(change.AddVLANs)+len(change.RemoveVLANs) > 0 || change.IPv4 != nil
		if reason := old.StructuralEditReason(); structural && reason != "" {
			return p, fmt.Errorf("接口 %s：%s", change.Name, reason)
		}
		if change.Mode != nil && *change.Mode != old.Mode {
			var err error
			next, err = SwitchportMode(next, *change.Mode)
			if err != nil {
				return p, err
			}
			if *change.Mode == "access" && len(subtract(old.Allowed, []int{1})) > 0 {
				return p, fmt.Errorf("Trunk 存在业务 VLAN；先单独审阅移除，再改变模式")
			}
			field("mode", old.Mode, *change.Mode, "port link-type "+*change.Mode)
			require("switchport." + *change.Mode)
		}
		if change.AccessVLAN != nil {
			if next.Mode != "access" {
				return p, fmt.Errorf("Access VLAN 只适用于 Access 端口")
			}
			if err := ensureVLAN(*change.AccessVLAN); err != nil {
				return p, err
			}
			if *change.AccessVLAN != next.AccessVLAN {
				cmd := fmt.Sprintf("port access vlan %d", *change.AccessVLAN)
				if *change.AccessVLAN == 1 {
					cmd = "undo port access vlan"
				}
				field("accessVlan", next.AccessVLAN, *change.AccessVLAN, cmd)
				next.AccessVLAN = *change.AccessVLAN
				require("switchport.access")
			}
		}
		if change.PVID != nil || len(change.AddVLANs)+len(change.RemoveVLANs) > 0 {
			base := next
			if next.Mode != "trunk" {
				return p, fmt.Errorf("Trunk VLAN 意图只适用于 Trunk 端口")
			}
			for _, v := range change.AddVLANs {
				if err := ensureVLAN(v); err != nil {
					return p, err
				}
			}
			if change.PVID != nil {
				next.PVID = *change.PVID
			}
			added := subtract(change.AddVLANs, base.Allowed)
			removed := intersect(change.RemoveVLANs, base.Allowed)
			next.Allowed = subtract(union(base.Allowed, change.AddVLANs), change.RemoveVLANs)
			if !contains(next.Allowed, next.PVID) {
				return p, fmt.Errorf("Trunk PVID 必须在允许 VLAN 中")
			}
			if err := ensureVLAN(next.PVID); err != nil {
				return p, err
			}
			if len(added) > 0 {
				cmds = append(cmds, trunkVLANCommands("port trunk permit vlan ", added)...)
				localDiff = append(localDiff, domain.Diff{Resource: "interface." + change.Name + ".trunk.add", After: diffValue(added)})
			}
			if next.PVID != base.PVID {
				field("pvid", base.PVID, next.PVID, fmt.Sprintf("port trunk pvid vlan %d", next.PVID))
			}
			if len(removed) > 0 {
				cmds = append(cmds, trunkVLANCommands("undo port trunk permit vlan ", removed)...)
				localDiff = append(localDiff, domain.Diff{Resource: "interface." + change.Name + ".trunk.remove", Before: diffValue(removed)})
			}
			require("switchport.trunk")
		}
		if change.IPv4 != nil && *change.IPv4 != old.IPv4 {
			if err := ValidateInterfaceIPv4(d.Platform, old, *change.IPv4); err != nil {
				return p, err
			}
			if old.IPv4 != "" {
				ip, mask := IPMask(old.IPv4)
				cmds = append(cmds, "undo ip address "+ip+" "+mask)
			}
			if *change.IPv4 != "" {
				ip, mask := IPMask(*change.IPv4)
				cmds = append(cmds, "ip address "+ip+" "+mask)
			}
			localDiff = append(localDiff, domain.Diff{Resource: "interface." + change.Name + ".ipv4", Before: old.IPv4, After: *change.IPv4})
			next.IPv4 = *change.IPv4
			require("interface.ipv4")
			p.Warnings = append(p.Warnings, "接口地址改变可能中断管理连接；保持现场 Console 可用。")
		}
		if len(cmds) > 0 {
			if old.Protected {
				return p, fmt.Errorf("接口 %s 为受保护/聚合/管理接口，不能执行普通变更", change.Name)
			}
			add("interface "+change.Name, "进入接口")
			for _, cmd := range cmds {
				add(cmd, "修改接口资源")
			}
			add("quit", "返回系统视图")
			p.Diff = append(p.Diff, localDiff...)
		}
		interfaces[change.Name] = next
	}
	if err := checkFinalInterfaces(s.State, interfaces); err != nil {
		return p, err
	}
	if err := checkVLANDeletions(s.State, interfaces, deleted); err != nil {
		return p, err
	}
	for _, v := range intent.VLANs {
		if !v.Delete {
			continue
		}
		if _, exists := vlanName(v.ID); !exists {
			continue
		}
		add(fmt.Sprintf("undo vlan %d", v.ID), "删除无引用 VLAN")
		diff(fmt.Sprintf("vlan.%d", v.ID), "present", "absent")
		require("vlan.delete")
	}
	if len(intent.Routes) > 0 {
		for _, raw := range s.State.Unknown {
			fields := strings.Fields(raw)
			if len(fields) >= 2 && fields[0] == "ip" && fields[1] == "route-static" {
				return p, fmt.Errorf("存在未建模的静态路由属性或缺省策略，无法安全规划路由；请先人工核对")
			}
		}
	}
	// A sorted copy bounds scratch memory and leaves the observed state intact.
	var routes []domain.Route
	if len(intent.Routes) > 0 {
		routes = slices.Clone(s.State.Routes)
		slices.SortFunc(routes, compareRoute)
	}
	finalRoutes := len(s.State.Routes)
	for _, r := range intent.Routes {
		_, exists := slices.BinarySearchFunc(routes, r.Route, compareRoute)
		if r.Delete && exists {
			finalRoutes--
		} else if !r.Delete && !exists {
			finalRoutes++
		}
	}
	if finalRoutes > domain.MaxRoutes {
		return p, fmt.Errorf("变更后静态路由超过 %d 条读取上限", domain.MaxRoutes)
	}
	// Delete before adding so a replacement at the limit never exceeds the budget.
	for _, deleting := range []bool{true, false} {
		for _, r := range intent.Routes {
			if r.Delete != deleting {
				continue
			}
			_, exists := slices.BinarySearchFunc(routes, r.Route, compareRoute)
			if exists == !r.Delete {
				continue
			}
			ip, mask := IPMask(r.Prefix)
			cmd := "ip route-static " + ip + " " + mask + " " + r.NextHop
			if r.Delete {
				cmd = "undo " + cmd
			}
			add(cmd, "变更静态路由")
			diff("route."+r.Prefix+"."+r.NextHop, exists, !r.Delete)
			require("route.static.ipv4")
		}
	}
	if intent.SSH != nil {
		i := intent.SSH
		exists := false
		for _, u := range s.State.SSHUsers {
			if u == i.Username {
				exists = true
			}
		}
		if !exists {
			if len(s.State.SSHUsers) >= domain.MaxSSHUsers {
				return p, fmt.Errorf("变更后用户超过 %d 个读取上限", domain.MaxSSHUsers)
			}
			p.Warnings = append(p.Warnings, "开局将创建管理账户并设置 VTY 为 SSH/scheme；需要新 SSH 会话核对身份后才可保存。")
			add("ssh server enable", "启用 SSH 服务")
			cmd := "local-user " + i.Username
			if s.Identity.OS == "comware7" {
				cmd += " class manage"
			}
			add(cmd, "创建本地管理账户")
			p.Steps = append(p.Steps, domain.Step{Command: "password simple ${secret}", SecretRef: i.SecretRef, Purpose: "设置新账户密码（隐藏）", Effect: "possible"})
			add("service-type ssh", "允许 SSH 登录")
			if s.Identity.OS == "comware7" {
				add("authorization-attribute user-role network-admin", "设置管理角色")
			} else {
				add("authorization-attribute level 3", "设置管理级别")
			}
			add("quit", "返回系统视图")
			add("user-interface vty 0 4", "配置 VTY")
			add("authentication-mode scheme", "使用账户认证")
			add("protocol inbound ssh", "仅允许 SSH")
			add("quit", "返回系统视图")
			add("ssh user "+i.Username+" service-type stelnet authentication-type password", "配置 SSH 用户")
			diff("bootstrap.ssh", "absent", i.Username)
			require("bootstrap.ssh")
		} else if !s.State.SSHEnabled {
			return p, fmt.Errorf("已有同名账户但 SSH 状态不满足，需人工核对 AAA 配置")
		}
	}
	if len(p.Steps) > 0 {
		p.Steps = append(p.Steps, domain.Step{})
		copy(p.Steps[1:], p.Steps[:len(p.Steps)-1])
		p.Steps[0] = domain.Step{Command: "system-view", Purpose: "进入系统视图", Effect: "none"}
		p.Steps = append(p.Steps, domain.Step{Command: "return", Purpose: "返回用户视图", Effect: "none"})
	}
	sort.Strings(p.Required)
	return p, nil
}

func interfaceCommandCapacity(c domain.InterfaceChange) int {
	n := (len(c.AddVLANs)+9)/10 + (len(c.RemoveVLANs)+9)/10
	for _, present := range []bool{c.Description != nil, c.Enabled != nil, c.Mode != nil, c.AccessVLAN != nil, c.PVID != nil} {
		if present {
			n++
		}
	}
	if c.IPv4 != nil {
		n += 2
	}
	return n
}

func diffValue(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case int:
		return strconv.Itoa(v)
	case []int:
		out := make([]byte, 0, len(v)*5+2)
		out = append(out, '[')
		for i, n := range v {
			if i > 0 {
				out = append(out, ' ')
			}
			out = strconv.AppendInt(out, int64(n), 10)
		}
		return string(append(out, ']'))
	default:
		return fmt.Sprint(value)
	}
}

// Readback trims trailing whitespace from configuration lines. Canonicalize only
// explicitly supplied descriptions, after validation, and own any changed values
// so the caller's intent and the observed snapshot remain untouched.
func normalizeDescriptions(intent domain.Intent) domain.Intent {
	cloned := false
	for i, change := range intent.Interfaces {
		if change.Description == nil {
			continue
		}
		text := strings.TrimRightFunc(*change.Description, unicode.IsSpace)
		if text == *change.Description {
			continue
		}
		if !cloned {
			intent.Interfaces = slices.Clone(intent.Interfaces)
			cloned = true
		}
		intent.Interfaces[i].Description = &text
	}
	return intent
}
