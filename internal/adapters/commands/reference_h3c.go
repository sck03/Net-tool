package commands

func h3cReference(platform string, add addReference) {
	v7 := platform == "comware7"
	scope := "S5120-EI / Comware 5 / Release 2220-6W100"
	urls := map[string]string{"system": "201910/1235510", "cli": "201910/1235504", "port": "201910/1235516", "vlan": "201910/1235524", "lag": "201910/1235520", "ip": "201910/1235533", "route": "201910/1235545", "ssh": "201910/1235572", "aaa": "201910/1235561", "config": "201910/1235508"}
	if v7 {
		scope = "MSR810/830/2600/3600 / Comware 7 / R0821-6W504"
		urls = map[string]string{"system": "202401/2015619", "cli": "202401/2015610", "port": "202401/2015631", "vlan": "202401/2015642", "lag": "202401/2015640", "ip": "202401/2015667", "route": "202401/2015692", "ssh": "202401/2015757", "aaa": "202401/2015745", "config": "202401/2015615", "ospf": "202401/2015694", "nat": "202401/2015670", "dhcp": "202401/2015668"}
	} else {
		urls["dhcp"] = "201910/1235534"
	}
	h3c := func(section, title, command, view, effect, notes string) {
		category := map[string]string{"system": "设备管理", "cli": "视图与会话", "port": "接口", "vlan": "VLAN 与交换", "lag": "链路聚合", "ip": "IP 地址", "route": "静态路由", "ssh": "SSH", "aaa": "用户与权限", "config": "配置与保存", "ospf": "OSPF", "nat": "NAT", "dhcp": "DHCP"}[section]
		add(category, title, command, view, scope, effect, notes, "https://www.h3c.com/cn/d_"+urls[section]+"_30005_0.htm", "对应手册语法/示例核对；未实机认证")
	}
	h3c("system", "修改设备名称", "sysname <设备名称>", "系统视图", "write", "修改后提示符随设备改变；不会自动保存。")
	if v7 {
		add("PPPoE", "查看拨号会话", "display pppoe-client session summary", "任意视图", scope, "read", "只查询会话，不重拨；SESSION 不能证明运营商上游业务可达。", "https://www.h3c.com/cn/d_202401/2015651_30005_0.htm", "R0821 命令参考核对；未实机认证")
		h3c("dhcp", "DHCP 用户类关联选项组", "class <用户类> option-group <选项组编号>", "DHCP 地址池视图", "write", "用户类匹配可覆盖网关和 DNS。多个类存在相同选项时按关联配置顺序匹配；避免分类重叠。修改不立即更新已有租约。")
		h3c("dhcp", "移除用户类选项组关联", "undo class <用户类> option-group", "DHCP 地址池视图", "write", "仅撤销该类的选项关联；不清空地址池、其他用户类或所有租约。客户端需续租后核对默认网关。")
	} else {
		h3c("dhcp", "查询 DHCP Snooping 信任口", "display dhcp-snooping trust", "任意视图", "read", "S5120-EI R2220 / Comware 5 的带连字符语法。")
		h3c("dhcp", "信任合法 DHCP 服务器方向", "dhcp-snooping trust", "二层以太网端口 / 二层聚合接口视图", "write", "V5 手册明确支持二层聚合接口；只信任合法 DHCP 服务器方向，不应信任普通终端或另一个不提供 DHCP 的路由器。")
	}
	h3c("cli", "进入系统视图", "system-view", "用户视图", "interactive", "不会自动进入配置模式。")
	h3c("cli", "退回上一级", "quit", "当前视图", "interactive", "在用户视图执行可能退出登录。")
	h3c("cli", "返回用户视图", "return", "配置视图", "interactive", "也可使用 Ctrl+Z；不会自动保存。")
	h3c("cli", "查看当前视图配置", "display this", "配置视图", "read", "用于核对刚修改的接口/VLAN；不是整机备份。")
	h3c("cli", "临时取消分页", "screen-length disable", "用户视图", "interactive", "仅本会话；完整手工终端也可按空格翻页。")
	h3c("cli", "恢复当前会话分页", "undo screen-length disable", "用户视图", "interactive", "恢复用户界面/用户线定义的分页设置。")
	h3c("cli", "查看当前会话命令历史", "display history-command", "任意视图", "read", "只显示设备当前用户的历史命令缓冲区，不是工作台作业历史，也不能证明配置已保存。输出可能包含之前输入的参数。")
	h3c("cli", "查看设备快捷键", "display hotkey", "任意视图", "read", "显示设备 CLI 快捷键分配；不修改键位，工作台或操作系统可能截获部分组合键。")
	if v7 {
		h3c("cli", "查看共享命令历史", "display history-command all", "任意视图", "read", "本 MSR V7 手册的共享历史包含已退出用户记录，权限要求与当前用户历史不同；不外推到 S5120-EI Comware 5，也不等同于持久审计日志。")
	}
	h3c("config", "查看当前运行配置", "display current-configuration", "任意视图", "read", "包含尚未保存的修改，手工屏幕显示原文。")
	h3c("config", "查看下次启动配置", "display startup", "任意视图", "read", "分别核对 main/backup；不能仅凭文件存在认定已保存。")
	h3c("config", "交互保存当前配置", "save", "用户视图", "interactive", "保存整个运行配置；按现场文件名/确认提示作答。")
	h3c("port", "进入已有以太网接口", "interface <接口类型及编号>", "系统视图", "interactive", "用 display interface 核对接口名称；不要照搬其他设备的槽位编号。")
	h3c("port", "设置接口描述", "description <接口描述>", "以太网接口视图", "write", "使用单行描述。")
	h3c("port", "清除接口描述", "undo description", "以太网接口视图", "write", "恢复该接口描述的缺省值，不清除其他配置。")
	h3c("port", "查看指定接口状态与计数", "display interface <接口类型> <接口编号>", "任意视图", "read", "核对实际接口类型、槽位与编号；输出用于诊断，不清零计数。")
	rateCommand := "display counters rate inbound interface <接口类型>"
	rateNotes := "本 S5120-EI 手册只提供接口类型筛选，显示该类型 up 端口的最近采样间隔速率；不能添加单端口编号。"
	if v7 {
		rateCommand = "display counters rate inbound interface <接口类型> <接口编号>"
		rateNotes = "本 MSR V7 手册允许进一步指定接口/子接口编号；采样速率不是累计报文数，核对接口支持。"
	}
	h3c("port", "查看入方向接口速率", rateCommand, "任意视图", "read", rateNotes)
	h3c("port", "关闭接口", "shutdown", "以太网接口视图", "write", "可能切断上联或当前管理路径，先核对接口用途。")
	h3c("port", "开启接口", "undo shutdown", "以太网接口视图", "write", "行政启用不代表物理链路已正常。")
	h3c("vlan", "建立或进入 VLAN", "vlan <VLAN_ID>", "系统视图", "write", "VLAN 范围和保留项按设备核对。")
	h3c("vlan", "VLAN 名称", "name <VLAN名称>", "VLAN 视图", "write", "不改变成员端口。")
	h3c("vlan", "恢复 VLAN 缺省名称", "undo name", "VLAN 视图", "write", "仅恢复 VLAN 名称，不删除 VLAN 或成员；这两份手册的缺省名称由 VLAN ID 生成。")
	h3c("vlan", "删除指定 VLAN", "undo vlan <VLAN_ID>", "系统视图", "write", "不能删除 VLAN 1、保留 VLAN、动态学习或被业务锁定的 VLAN；先核对 SVI、端口与业务依赖。两份手册明确指出删除 Trunk/Hybrid 的 PVID 所指 VLAN 不会自动重置端口 PVID，不能把删除成功当作依赖已清理。")
	h3c("vlan", "查看指定 VLAN", "display vlan <VLAN_ID>", "任意视图", "read", "查看指定 VLAN 的名称、类型与端口成员；接口的 PVID 和实际转发状态仍需分别核对。")
	h3c("vlan", "Access 端口", "port link-type access\nport access vlan <VLAN_ID>", "二层以太网接口视图", "write", "先创建 VLAN；模式切换需核对已有配置与管理路径。")
	modeNotes := "两份手册均恢复为 Access；Trunk 与 Hybrid 不能直接互转，需要先经过 Access。恢复模式不等于清空接口全部配置，先核对业务 VLAN、管理路径并读回。"
	if !v7 {
		modeNotes += " S5120-EI R2220 另注明改变链路类型会将 loopback-detection action 恢复缺省。"
	}
	h3c("vlan", "恢复端口缺省链路类型", "undo port link-type", "二层以太网接口视图", "write", modeNotes)
	h3c("vlan", "查看 Trunk 端口 VLAN", "display port trunk", "任意视图", "read", "核对端口、PVID 和 VLAN Passing；MSR V7 的 VLAN Passing 表示已创建且允许通过的 VLAN，不等同于完整 permit 配置列表，应结合 display this 核对。")
	h3c("vlan", "查看 Hybrid 端口 VLAN", "display port hybrid", "任意视图", "read", "核对端口、PVID 和实际通过的 VLAN；标签属性仍需结合接口配置核对。不能把汇总输出当作完整配置备份。")
	h3c("vlan", "恢复 Access VLAN 1", "undo port access vlan", "Access 接口视图", "write", "两份手册均恢复到 VLAN 1；MSR V7 R0821 明确要求从其他 VLAN 回到 VLAN 1 时使用此命令，不能生成 port access vlan 1。仅改变当前端口所属 VLAN，不删除 VLAN，可能中断管理路径。")
	h3c("vlan", "Trunk 增加允许 VLAN", "port link-type trunk\nport trunk permit vlan <VLAN列表>", "二层以太网接口视图", "write", "S5120-EI R2220/MSR V7 R0821 每条最多 10 个单值或 to 范围，超出需分条；多次 permit 取并集，不替换原列表。两份手册的缺省允许列表仅 VLAN 1；切换模式后仍须读回核对。")
	h3c("vlan", "Trunk 移除指定 VLAN", "undo port trunk permit vlan <VLAN列表>", "Trunk 接口视图", "write", "每条最多 10 个单值或 to 范围；仅移除指定成员。先核对 PVID、上联与管理 VLAN，不默认移除 VLAN 1，也不用 all 代替明确范围。")
	h3c("vlan", "Trunk PVID", "port trunk pvid vlan <VLAN_ID>", "Trunk 接口视图", "write", "PVID 与允许列表共同核对；两端行为需一致。")
	h3c("vlan", "恢复 Trunk 缺省 PVID", "undo port trunk pvid", "Trunk 接口视图", "write", "两份手册均恢复 PVID 为 VLAN 1，撤销命令不带 vlan 或编号；不改变 permit 允许列表，必须同时核对 VLAN 1 是否允许通过及对端 PVID。")
	h3c("vlan", "Hybrid 增加带标签 VLAN", "port link-type hybrid\nport hybrid vlan <VLAN列表> tagged", "二层以太网接口视图", "write", "列表使用空格或 to 范围；tagged 位于列表后。多次配置取合集；先核对模式切换、已有成员和管理路径。")
	h3c("vlan", "Hybrid 增加无标签 VLAN", "port hybrid vlan <VLAN列表> untagged", "Hybrid 接口视图", "write", "这些 VLAN 的出方向报文不带标签；不等于设置入方向 PVID。核对对端，避免混淆多个无标签业务。")
	h3c("vlan", "Hybrid 移除指定 VLAN", "undo port hybrid vlan <VLAN列表>", "Hybrid 接口视图", "write", "只移除指定成员；不自动调整 PVID，也不保证管理路径仍然连通。")
	hybridDefault := "本手册 Comware 5 缺省 PVID 为 VLAN 1。"
	if v7 {
		hybridDefault = "本手册 Comware 7 缺省 PVID 继承该端口作为 Access 时的所属 VLAN，不应一律假定为 1。"
	}
	h3c("vlan", "Hybrid PVID", "port hybrid pvid vlan <VLAN_ID>", "Hybrid 接口视图", "write", hybridDefault+" 此命令与 tagged/untagged 成员表分别配置；用 display port hybrid 核对。")
	h3c("vlan", "将 Hybrid PVID 重置为 1", "undo port hybrid pvid", "Hybrid 接口视图", "write", "撤销命令不带 vlan 或编号。S5120 手册恢复缺省 VLAN 1；MSR V7 手册明确把此撤销操作定义为设置 VLAN 1，与刚从 Access 转为 Hybrid 时继承所属 VLAN 的规则不同。成员标签表不由此重置。")
	h3c("vlan", "进入 VLAN 三层接口", "interface Vlan-interface <VLAN_ID>", "系统视图", "write", "仅支持三层 VLAN 接口的设备；先创建对应 VLAN。")
	h3c("ip", "接口 IPv4 地址", "ip address <IPv4地址> <子网掩码>", "三层接口视图", "write", "先核对接口二三层能力和原地址；修改管理地址可能断线。")
	maskNotes := "S5120-EI R2220 手册列出掩码长度 0–32；不是全部地址/掩码组合均可用于业务。工作台接口规划另拒绝 /0。删除主地址前须先删除所有从地址。"
	if v7 {
		maskNotes = "MSR V7 R0821 手册规定普通接口掩码长度 1–31，LoopBack 为 1–32；工作台按此限制规划，不能把静态路由 /0 或 /32 的规则套到接口。"
	}
	h3c("ip", "接口 IPv4 数字掩码", "ip address <IPv4地址> <掩码长度>", "三层接口视图", "write", maskNotes)
	h3c("ip", "删除指定主 IPv4 地址", "undo ip address <IPv4地址> <子网掩码>", "三层接口视图", "write", "先核对完整主从地址及管理路径；不带参数的 undo ip address 会删除该接口全部 IP 地址，不能用来替代此明确目标。"+maskNotes)
	h3c("ip", "添加从 IPv4 地址", "ip address <IPv4地址> <子网掩码> sub", "三层接口视图", "write", "sub 表示从地址；两份手册允许同接口主从地址在同一网段。动态获取/借用地址的限制依产品核对；从地址仅供手工参考，自动规划保留为未知并拒绝结构变更。")
	h3c("ip", "删除指定从 IPv4 地址", "undo ip address <IPv4地址> <子网掩码> sub", "三层接口视图", "write", "带 sub 精确指定从地址；先核对主从关系和业务，不省略地址、掩码或 sub。")
	h3c("ip", "查看指定接口 IP 状态", "display ip interface <接口类型> <接口编号>", "任意视图", "read", "核对主从地址、接口与协议状态；物理 UP 不等于三层业务已通。")
	dhcpNotes := "S5120-EI R2220：无参数时客户端 ID 由接口 MAC 和接口名组成；空配置与出厂缺省配置的 DHCP 行为不同，不能一律推定关闭。"
	if v7 {
		dhcpNotes = "MSR V7 R0821：接口缺省不通过 DHCP 获取地址；取消时发送 DHCP-RELEASE，但接口 down 时不保证送达，关闭主接口不等于释放子接口租约。"
		h3c("ip", "借用其他接口的 IPv4 地址", "ip address unnumbered interface <接口类型> <接口编号>", "支持地址借用的接口视图", "write", "仅 MSR V7 本分册：LoopBack 可被借用但不能借用其他接口；多地址接口仅主地址可被借用。借用方不能启用动态路由协议，需核对静态路由。工作台不将借用解析为独立静态地址。")
		h3c("ip", "取消接口地址借用", "undo ip address unnumbered", "支持地址借用的接口视图", "write", "恢复本接口未借用地址的状态；不附加 interface 参数，不删除被借用接口的主地址。可能中断管理或转发，不能外推到 S5120-EI。")
	}
	h3c("dhcp", "接口通过 DHCP 获取地址", "ip address dhcp-alloc", "支持 DHCP 客户端的三层接口视图", "write", dhcpNotes+" 此命令配置客户端，不建立 DHCP 地址池；核对现有地址及管理通道，动态地址不进入静态地址自动规划。")
	h3c("dhcp", "取消接口 DHCP 地址获取", "undo ip address dhcp-alloc", "支持 DHCP 客户端的三层接口视图", "write", dhcpNotes+" 取消后不自动恢复旧静态地址，不等同于关闭整机 DHCP 服务。")
	h3c("route", "添加静态路由", "ip route-static <目的网段> <子网掩码> <下一跳IPv4>", "系统视图", "write", "普通 IPv4 单下一跳；VRF、Track、VPN 等需独立语法。")
	h3c("route", "删除指定静态路由", "undo ip route-static <目的网段> <子网掩码> <下一跳IPv4>", "系统视图", "write", "指定完整目标，避免删除其他等价路由。")
	h3c("route", "设置单条静态路由优先级", "ip route-static <目的网段> <子网掩码> <下一跳IPv4> preference <优先级>", "系统视图", "write", "两份手册范围 1–255，出厂缺省 60；设备可能已修改缺省策略。数值越小越优先；核对主备路径和下一跳可达性，不把 preference 当作 metric。带可选属性的路由仅供手工核对，自动规划会拒绝。")
	h3c("route", "删除指定优先级静态路由", "undo ip route-static <目的网段> <子网掩码> <下一跳IPv4> preference <优先级>", "系统视图", "write", "显式匹配已核对的前缀、下一跳和优先级；不使用 delete static-routes all。删除后核对实际选路及备用路径。")
	h3c("route", "设置后续静态路由缺省优先级", "ip route-static default-preference <优先级>", "系统视图", "write", "两份手册范围 1–255，缺省 60；重新配置只影响之后新增且未指定 preference 的静态路由，不追溯修改既有路由。不是单条路由设置。")
	h3c("route", "恢复静态路由缺省优先级", "undo ip route-static default-preference", "系统视图", "write", "将后续未显式指定 preference 的新静态路由缺省值恢复为 60，不删除路由、不重设已存在条目的优先级。")
	if v7 {
		h3c("route", "查看静态路由管理表", "display route-static routing-table", "任意视图", "read", "本 MSR V7 手册的静态路由管理表；需结合 display ip routing-table 核对实际活动路由与转发，不外推 S5120-EI Comware 5。")
	}
	lagModeNotes := "本 S5120-EI 手册要求先移除全部成员才能改变聚合模式；操作会影响转发，需维护窗口和独立管理通道。"
	if v7 {
		lagModeNotes = "本 MSR V7 手册允许有成员时修改模式，但选中端口可能变为非选中并中断转发；不能套用 S5120 的先移除全部成员规则。"
	}
	h3c("lag", "创建动态二层聚合", "interface Bridge-Aggregation <聚合编号>\nlink-aggregation mode dynamic", "系统视图起始", "write", "核对是否已有同编号聚合、对端模式及成员速率/VLAN。"+lagModeNotes)
	h3c("lag", "加入二层聚合组", "port link-aggregation group <聚合编号>", "二层以太网接口视图", "write", "先创建聚合接口；不可随意将管理口或不兼容端口加入。")
	h3c("lag", "移出当前聚合组", "undo port link-aggregation group", "成员以太网接口视图", "write", "不附加聚合编号；仅移出当前成员。先核对独立端口恢复后的 VLAN、STP 及管理路径。")
	h3c("lag", "恢复静态聚合模式", "undo link-aggregation mode", "二层聚合接口视图", "write", "缺省为静态聚合，不是删除聚合接口。"+lagModeNotes)
	h3c("lag", "查看指定二层聚合状态", "display link-aggregation verbose bridge-aggregation <聚合编号>", "任意视图", "read", "核对 Selected/Unselected、操作 Key 及 LACP 对端；创建接口不等于成员已选中。")
	h3c("lag", "查看指定聚合成员", "display link-aggregation member-port <接口类型> <接口编号>", "任意视图", "read", "静态聚合没有 LACP 对端信息；不能据此判定链路故障。")
	if v7 {
		h3c("lag", "查看指定三层聚合状态", "display link-aggregation verbose route-aggregation <聚合编号>", "任意视图", "read", "本 MSR V7 分册支持三层聚合；不外推到 S5120-EI Comware 5。")
	}
	h3c("ssh", "开启 SSH 服务", "ssh server enable", "系统视图", "write", "仅服务开关；仍需主机密钥、AAA、本地用户、VTY 和来源限制，不能视为完整开局。")
	h3c("ssh", "设置 STelnet 密码认证用户", "ssh user <用户名> service-type stelnet authentication-type password", "系统视图", "write", "只指定 SSH 服务及认证方式；本地或远端 AAA 账号、密码和 VTY 认证仍需单独配置。")
	h3c("ssh", "查看 SSH 服务状态", "display ssh server status", "任意视图", "read", "还需从独立 SSH 连接验证身份与访问。")
	if v7 {
		h3c("aaa", "进入管理类本地用户", "local-user <用户名> class manage", "系统视图", "write", "Comware 7 区分 manage/network；不要套用 Comware 5 用户级别模板。")
		h3c("aaa", "管理用户角色与服务", "authorization-attribute user-role network-admin\nservice-type ssh", "管理类本地用户视图", "write", "network-admin 为高权限；根据实际职责设置角色。密码和 VTY 认证另配。")
		h3c("port", "将支持的接口切换为三层", "port link-mode route", "支持切换的以太网接口视图", "write", "仅对应 MSR 支持的接口；切换可能清除原二层配置，不能在 S5120-EI 上照搬。")
		h3c("ospf", "建立 OSPF 进程与区域", "ospf <进程号> router-id <Router_ID>\narea <区域ID>\nnetwork <网段地址> <反掩码>", "系统视图起始", "write", "反掩码不是子网掩码；先核对路由授权、区域和邻居设计。不能外推 S5120 支持 OSPF。")
		h3c("nat", "接口地址出方向 NAT", "nat outbound <已审核的基本ACL编号>", "公网出口三层接口视图", "write", "ACL 必须已限定内网源；使用出口接口地址做转换，还需正确路由，不能套用到交换机。")
		h3c("dhcp", "建立 DHCP 地址池", "dhcp enable\ndhcp server ip-pool <地址池名>\nnetwork <网段地址> mask <子网掩码>\ngateway-list <网关IPv4>\ndns-list <DNS_IPv4>", "系统视图起始", "write", "地址池范围、排除地址、租期和既有 DHCP 服务需核对，避免地址冲突。")
		h3c("dhcp", "在接口绑定 DHCP 地址池", "dhcp select server\ndhcp server apply ip-pool <地址池名>", "已配置网关地址的三层接口视图", "write", "仅在指定用户网段启用；先建立池并确认设备支持。")
	} else {
		h3c("aaa", "建立本地用户", "local-user <用户名>", "系统视图", "write", "Comware 5 使用用户级别；密码需按该固件支持方式单独设置。")
		h3c("aaa", "本地用户权限与 SSH", "authorization-attribute level 3\nservice-type ssh", "本地用户视图", "write", "level 3 为管理级别；与 Comware 7 user-role 不同。主机密钥和 VTY 另配。")
	}
}
