package commands

// VRP recipes are explicit candidates until exact product/release manuals are available.
// Do not share Comware templates: VLANIF, allow-pass and AAA differ.
func huaweiReference(platform string, add addReference) {
	scope := "华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对"
	if platform == "vrp8" {
		scope = "华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对"
	}
	session := func(title, command, view, effect, notes string) {
		add("视图与保存", title, command, view, scope, effect, notes,
			"https://github.com/ktbyers/netmiko/blob/v4.6.0/netmiko/huawei/huawei.py", "开源驱动行为参考；官方版本正文待核对，未实机认证")
	}
	session("进入系统视图", "system-view", "用户视图", "interactive", "具体产品可能采用即时或候选配置模式。")
	session("返回用户视图", "return", "配置视图", "interactive", "不等同于提交或保存；关注未提交变更提示。")
	session("临时取消分页", "screen-length 0 temporary", "用户视图", "interactive", "只改变当前会话；不同产品的分页命令需核对。")
	session("保存配置", "save", "用户视图", "interactive", "按设备提示核对文件名并作答；只保存已生效配置。")
	if platform == "vrp8" {
		session("提交候选配置", "commit", "支持候选配置模式的系统视图", "write", "仅适用于支持两阶段配置的产品/模式。commit 使候选配置生效，仍须独立保存启动配置；不能只凭 VRP 8 主版本认定需要 commit。")
	}
	addCandidate := func(category, title, command, view, effect, notes string) {
		add(category, title, command, view, scope, effect, notes,
			"https://support.huawei.com/enterprise/zh/index.html", "语法候选；官方型号/版本正文待核对，未实机认证")
	}
	addCandidate("视图与保存", "退回上一级", "quit", "当前视图", "interactive", "用户视图下可能退出登录。")
	addCandidate("视图与保存", "查看当前视图配置", "display this", "配置视图", "read", "仅当前视图；不能替代整机备份。")
	addCandidate("视图与保存", "查看当前会话命令历史", "display history-command", "用户视图", "read", "当前用户历史缓冲区的候选查询；先核对该产品权限与保存范围，不等同于工作台历史或设备配置保存状态。")
	addCandidate("用户与权限", "查看在线用户", "display users", "用户视图", "read", "核对当前登录线路；不主动断开用户，不由该输出推断 SSH 服务完整配置。VRP 5/8 产品及版本正文仍待核对。")
	addCandidate("设备管理", "修改设备名称", "sysname <设备名称>", "系统视图", "write", "提示符随名称改变；按设备配置模式决定何时生效。")
	addCandidate("接口", "进入已有接口", "interface <接口类型及编号>", "系统视图", "interactive", "从 display interface 核对槽位、速率与编号。")
	addCandidate("接口", "设置接口描述", "description <接口描述>", "接口视图", "write", "使用单行文本。")
	addCandidate("接口", "清除接口描述", "undo description", "接口视图", "write", "仅清除当前接口描述；产品缺省显示内容、接口类型及候选提交模式按精确版本核对。")
	addCandidate("接口", "关闭接口", "shutdown", "接口视图", "write", "先核对上联及管理路径，可能中断当前连接。")
	addCandidate("接口", "开启接口", "undo shutdown", "接口视图", "write", "行政开启不代表链路正常。")
	addCandidate("VLAN 与交换", "建立或进入 VLAN", "vlan <VLAN_ID>", "系统视图", "write", "仅支持该 VLAN 功能的交换产品/接口；检查保留 VLAN。")
	addCandidate("VLAN 与交换", "VLAN 名称", "name <VLAN名称>", "VLAN 视图", "write", "VRP 5/8 产品语法候选；名称长度、字符范围及动态 VLAN 约束需核对精确型号/版本。名称与 description 字段不同，不能互相替代。")
	addCandidate("VLAN 与交换", "恢复 VLAN 缺省名称", "undo name", "VLAN 视图", "write", "只恢复名称；产品缺省名称规则及提交模式待官方正文核对，不能由 H3C/RGOS 的补零规则推定华为行为。")
	addCandidate("VLAN 与交换", "删除指定 VLAN", "undo vlan <VLAN_ID>", "系统视图", "write", "候选命令；先核对保留 VLAN、VLANIF、端口、业务引用与管理路径。删除 VLAN 不等于已清理所有 PVID/允许列表；默认 VLAN 的限制和候选提交模式按产品核对，不使用 all 扩大范围。")
	addCandidate("VLAN 与交换", "查看指定 VLAN", "display vlan <VLAN_ID>", "用户视图", "read", "按产品核对名称、成员及端口标签信息；不由 VLAN 存在推定 VLANIF 或业务可达。VRP 5/8 正文待分别核对。")
	addCandidate("VLAN 与交换", "查看端口 VLAN 信息", "display port vlan", "用户视图", "read", "候选查询用于核对二层端口类型、PVID 与允许列表；输出字段、权限和型号支持需按精确版本确认，不套用 H3C display port trunk。")
	addCandidate("VLAN 与交换", "Access 端口", "port link-type access\nport default vlan <VLAN_ID>", "二层以太网接口视图", "write", "先创建 VLAN；华为使用 default vlan，不能套用 Comware 的 port access vlan。")
	addCandidate("VLAN 与交换", "恢复端口缺省链路类型", "undo port link-type", "支持链路类型切换的二层接口视图", "write", "VRP 5/8 产品语法候选；不同产品缺省可能为 Hybrid 或其他类型，不能从 H3C/RGOS 推定恢复为 Access。切换前核对当前 VLAN、恢复前置条件及管理路径，VRP 8 另核对提交模式；该命令不等于清空全部接口配置。")
	addCandidate("VLAN 与交换", "恢复 Access 缺省 VLAN", "undo port default vlan", "Access 接口视图", "write", "VRP 5/8 产品语法候选；核对精确型号的缺省 VLAN、管理路径和提交模式。不能套用 H3C undo port access vlan；不删除 VLAN。")
	addCandidate("VLAN 与交换", "Trunk 增加允许 VLAN", "port link-type trunk\nport trunk allow-pass vlan <VLAN列表>", "二层以太网接口视图", "write", "列表为空格或 to 范围；核对增量行为、缺省允许列表与单条范围数量，不能套用 permit vlan 或直接继承 H3C 的 10 组上限。")
	addCandidate("VLAN 与交换", "Trunk 移除指定 VLAN", "undo port trunk allow-pass vlan <VLAN列表>", "Trunk 接口视图", "write", "核对管理 VLAN、PVID 和对端允许列表。")
	addCandidate("VLAN 与交换", "Trunk PVID", "port trunk pvid vlan <VLAN_ID>", "Trunk 接口视图", "write", "PVID 和允许列表需一起核对；两端配置应匹配。")
	addCandidate("VLAN 与交换", "恢复 Trunk 缺省 PVID", "undo port trunk pvid vlan", "Trunk 接口视图", "write", "候选撤销形式保留 vlan 关键字、不附编号；不能照搬 H3C undo port trunk pvid。缺省值及提交模式按产品版本核对，不等于恢复 allow-pass 列表。")
	addCandidate("VLAN 与交换", "Hybrid 增加带标签 VLAN", "port link-type hybrid\nport hybrid tagged vlan <VLAN列表>", "支持 Hybrid 的二层以太网接口视图", "write", "华为候选语法中 tagged 在 vlan 和列表之前，与 Comware 不同；先核对该产品是否支持 Hybrid、已有成员和管理路径。")
	addCandidate("VLAN 与交换", "Hybrid 增加无标签 VLAN", "port hybrid untagged vlan <VLAN列表>", "支持 Hybrid 的接口视图", "write", "出方向去标签，不等同于设置入方向 PVID；列表为空格或 to 范围，按精确型号/版本核对。")
	addCandidate("VLAN 与交换", "Hybrid 移除带标签 VLAN", "undo port hybrid tagged vlan <VLAN列表>", "支持 Hybrid 的接口视图", "write", "仅针对已核对的 tagged 成员；不自动修改 untagged 成员或 PVID。")
	addCandidate("VLAN 与交换", "Hybrid 移除无标签 VLAN", "undo port hybrid untagged vlan <VLAN列表>", "支持 Hybrid 的接口视图", "write", "核对无标签业务、管理 VLAN 和对端，避免与 tagged 的撤销命令混用。")
	addCandidate("VLAN 与交换", "Hybrid PVID", "port hybrid pvid vlan <VLAN_ID>", "支持 Hybrid 的接口视图", "write", "PVID、tagged 与 untagged 成员表分别核对；不因 VRP 主版本相同就推断产品默认值。")
	addCandidate("VLAN 与交换", "恢复 Hybrid 缺省 PVID", "undo port hybrid pvid vlan", "支持 Hybrid 的接口视图", "write", "候选语法保留 vlan 关键字；缺省值、接口能力与配置提交按确切型号核对。恢复 PVID 不替代 tagged/untagged 成员配置，不能继承 Comware 7 的 Access 转换规则。")
	addCandidate("IP 地址", "进入 VLAN 三层接口", "interface Vlanif <VLAN_ID>", "系统视图", "write", "仅支持 VLANIF 的产品；对应 VLAN 和成员状态影响协议状态。")
	addCandidate("IP 地址", "接口 IPv4 地址", "ip address <IPv4地址> <子网掩码>", "三层接口视图", "write", "先核对原地址、接口能力和管理路径；不自动执行 undo portswitch。")
	addCandidate("IP 地址", "删除指定主 IPv4 地址", "undo ip address <IPv4地址> <子网掩码>", "三层接口视图", "write", "VRP 5/8 候选；先核对主从关系、精确版本的删除顺序及管理通道。不要省略地址/掩码扩大删除范围，VRP 8 另核对提交模式。")
	addCandidate("IP 地址", "添加从 IPv4 地址", "ip address <IPv4地址> <子网掩码> sub", "支持主从地址的三层接口视图", "write", "产品/版本候选，使用 sub；主从网段关系、数量、掩码及接口限制待正文核对，不继承 H3C 同网段规则。")
	addCandidate("IP 地址", "删除指定从 IPv4 地址", "undo ip address <IPv4地址> <子网掩码> sub", "支持主从地址的三层接口视图", "write", "候选形式显式保留 sub；主地址、动态获取和提交模式按精确产品核对，工作台不自动执行。")
	addCandidate("IP 地址", "查看指定接口 IP 状态", "display ip interface <接口类型> <接口编号>", "用户视图", "read", "核对实际接口、主从地址和协议状态；VRP 5/8 字段及产品支持待正文核对，不以链路 UP 推定业务可达。")
	addCandidate("DHCP", "接口通过 DHCP 获取地址", "ip address dhcp-alloc", "支持 DHCP 客户端的三层接口视图", "write", "VRP 5/8 产品语法候选，官方正文待核对；接口类型、与静态地址的互斥及提交模式不能从 H3C 推定。配置客户端，不是 dhcp select global/interface 服务器模式，也不代表租约已取得。")
	addCandidate("DHCP", "取消接口 DHCP 地址获取", "undo ip address dhcp-alloc", "支持 DHCP 客户端的三层接口视图", "write", "候选撤销形式；核对精确产品、租约释放和地址恢复行为，不能推定恢复原静态地址。VRP 8 另核对候选提交模式，管理地址可能中断。")
	addCandidate("静态路由", "添加静态路由", "ip route-static <目的网段> <子网掩码> <下一跳IPv4>", "系统视图", "write", "仅普通 IPv4 单下一跳；VPN、Track、Preference 另行核对。")
	addCandidate("静态路由", "删除指定静态路由", "undo ip route-static <目的网段> <子网掩码> <下一跳IPv4>", "系统视图", "write", "指定完整目标，保留其他路由。")
	addCandidate("静态路由", "设置单条静态路由优先级", "ip route-static <目的网段> <子网掩码> <下一跳IPv4> preference <优先级>", "系统视图", "write", "VRP 5/8 的产品/版本语法候选；数值越小越优先，但值域、缺省策略、递归与提交模式须按确切型号核对。不能由 Comware 的 1–255/60 推定华为取值。")
	addCandidate("静态路由", "删除指定优先级静态路由", "undo ip route-static <目的网段> <子网掩码> <下一跳IPv4> preference <优先级>", "系统视图", "write", "候选语法，先核对完整运行配置、目标前缀、下一跳及设备是否接受 preference 匹配；VPN/Track/BFD 不在本模板范围内。VRP 8 另核对提交模式。")
	addCandidate("链路聚合", "进入聚合接口", "interface Eth-Trunk <聚合编号>", "系统视图", "write", "仅支持 Eth-Trunk 的产品；LACP 模式命令随产品不同，需单独核对。")
	addCandidate("链路聚合", "加入聚合接口", "eth-trunk <聚合编号>", "成员以太网接口视图", "write", "先建立聚合，核对成员速率、二三层模式和对端配置。")
	addCandidate("链路聚合", "查看指定聚合接口", "display eth-trunk <聚合编号>", "用户视图", "read", "核对成员选中状态、聚合模式及对端信息；字段与产品能力需按精确版本确认。")
	addCandidate("链路聚合", "移出当前聚合接口", "undo eth-trunk", "成员以太网接口视图", "write", "候选语法不附加编号；移出后核对端口独立配置与管理路径，可能中断转发。VRP 5/8 正文待分别核对。")
	addCandidate("链路聚合", "配置静态 LACP 模式", "mode lacp-static", "支持该模式的 Eth-Trunk 接口视图", "write", "仅为产品专属候选；华为“静态 LACP”仍运行 LACP，与 H3C 缺省静态聚合及 RGOS 无 mode 的 port-group 不同。不得仅按 VRP 主版本判定可用，先核对成员移除要求和提交模式。")
	addCandidate("链路聚合", "配置手工负载分担模式", "mode manual load-balance", "支持该模式的 Eth-Trunk 接口视图", "write", "此候选不使用 LACP 协商；可能改变成员选择和转发，需核对对端及精确型号的模式切换条件，不套用 H3C undo link-aggregation mode。")
	addCandidate("SSH", "开启 STelnet 服务", "stelnet server enable", "系统视图", "write", "仅服务开关；密钥、AAA、SSH 用户及 VTY 仍需配置，不能当作完整安全开局。")
	addCandidate("SSH", "进入指定 VTY 范围", "user-interface vty <起始编号> <结束编号>", "系统视图", "interactive", "先核对设备 VTY 数量、现有认证和管理路径；不假定所有产品均为 0–4。")
	addCandidate("SSH", "VTY 使用 AAA 认证", "authentication-mode aaa", "VTY 用户界面视图", "write", "仅认证方式；必须先核对可用 AAA 方案、本地/远端账号、权限和备用管理通道。不能套用 Comware 的 scheme。")
	addCandidate("SSH", "VTY 仅允许 SSH", "protocol inbound ssh", "VTY 用户界面视图", "write", "限制所选 VTY 的入站协议，可能切断 Telnet 管理；先从独立连接验证 SSH。VRP 8 产品需核对候选提交模式。")
	addCandidate("用户与权限", "进入 AAA 视图", "aaa", "系统视图", "interactive", "本地用户在 AAA 视图管理，不采用 Comware local-user class manage 模板。")
	addCandidate("用户与权限", "允许本地用户使用 SSH", "local-user <用户名> service-type ssh", "AAA 视图", "write", "密码格式与权限级别随型号/版本变化，需另行核对，不提供通用密码模板。")
}
