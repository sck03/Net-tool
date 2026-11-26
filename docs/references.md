# 调研来源、核验范围与证据索引

检索日期：2026-10-07（Asia/Shanghai）。下列链接为本轮实际请求的官方项目仓库、产品站或厂商文档。`HTTP 200` 不等于正文可用；空壳、登录页、下载封面和失败请求单独列出。

[source-index.json](research/source-index.json)记录来源 ID、URL、UTC 检索时间、HTTP 状态、响应 SHA-256、提取文本 SHA-256、人工判定的正文层级。`work/research/` 保存研究工作文件，不纳入应用分发；精确 URL/版本/章节和关键事实保存在本文，后续网页变化不影响当前设计依据的说明。

## O01

**Netmiko**：[README](https://raw.githubusercontent.com/ktbyers/netmiko/develop/README.md)、[仓库元数据](https://api.github.com/repos/ktbyers/netmiko)。已读多厂商 CLI 定位和完整三份驱动：

- [Comware](https://raw.githubusercontent.com/ktbyers/netmiko/410e627d15eefe4b2b8b43d1d41229e4ffcb9cd4/netmiko/hp/hp_comware.py)：session preparation、config mode、save。
- [Huawei](https://raw.githubusercontent.com/ktbyers/netmiko/410e627d15eefe4b2b8b43d1d41229e4ffcb9cd4/netmiko/huawei/huawei.py)：分页、保存确认、HuaweiVrpv8SSH commit。
- [Ruijie](https://raw.githubusercontent.com/ktbyers/netmiko/410e627d15eefe4b2b8b43d1d41229e4ffcb9cd4/netmiko/ruijie/ruijie_os.py)：权限提升、终端设置、write。

固定提交 `410e627d15eefe4b2b8b43d1d41229e4ffcb9cd4` 的三个文件响应指纹与最初所读分支文件一致。此观察不代表上游已实测用户型号。

## O02

**Scrapligo**：[README](https://raw.githubusercontent.com/scrapli/scrapligo/main/README.md)、[仓库元数据](https://api.github.com/repos/scrapli/scrapligo)、[固定 go.mod](https://raw.githubusercontent.com/scrapli/scrapligo/91ce2d3818437cbf97a1925d59e7aaa476eee213/go.mod)、[固定 FFI](https://raw.githubusercontent.com/scrapli/scrapligo/91ce2d3818437cbf97a1925d59e7aaa476eee213/ffi/ffi.go)。

所读模块为 `/v2`，go.mod 声明 Go 1.26.0、purego；FFI 的 `getLibscrapliTargetFilename` 和 `getLibscrapliTargetZigTriple` 分支仅为 darwin/linux，其余 panic unsupported platform；加载使用 `purego.Dlopen`。据此不选这份主线作 Windows 首版基线，不推断所有历史版或未来版都不支持 Windows。固定提交文件已核对响应指纹。

## O03

**NAPALM**：[Supported Devices / Configuration support matrix](https://napalm.readthedocs.io/en/latest/support/)、[元数据](https://api.github.com/repos/napalm-automation/napalm)。页面标题为 NAPALM 3 documentation；明确列 merge/replace/commit confirm/atomic/rollback 的平台差异和 caveats，并建议先在实验室验证。页面不是所有社区驱动的完整清单，不据此断言不存在 H3C 社区扩展。

## O04

**Nornir**：[README](https://raw.githubusercontent.com/nornir-automation/nornir/master/README.md)、[元数据](https://api.github.com/repos/nornir-automation/nornir)。已读库存、任务派发、插件分离；3.0 起插件单独安装。最初尝试 README.rst 返回 404，随后读取 README.md 成功。

## O05

**Ansible Resource Modules**：[官方文档源码](https://raw.githubusercontent.com/ansible/ansible-documentation/devel/docs/docsite/rst/network/user_guide/network_resource_modules.rst)。已读全部状态定义、before/after/commands、L3/VLAN 示例。官方渲染站请求 TLS 验证失败，采用同项目官方仓库源码，不绕过 TLS 验证。此文档并不保证某厂商 collection 支持特定操作。

## O06

**Oxidized**：[README](https://raw.githubusercontent.com/ytti/oxidized/master/README.md)、[元数据](https://api.github.com/repos/ytti/oxidized)。已读完整 README，包括 Source、Output、Model、Git 版本与差异、许可证、维护者征集。以配置备份/版本留存为主要借鉴对象。

## O07

**NetBox**：[README](https://raw.githubusercontent.com/netbox-community/netbox/main/README.md)、[元数据](https://api.github.com/repos/netbox-community/netbox)。已读 intended state、核心不直接操作设备、配置渲染与外部 provisioning、可扩展数据模型及变更日志。

## O08

**Nautobot**：[README](https://raw.githubusercontent.com/nautobot/nautobot/develop/README.md)、[元数据](https://api.github.com/repos/nautobot/nautobot)。已读 SoT、Jobs、Apps、开源与商业版本的区分、Golden Configuration 入口。未把仅链接到的插件源码标为已审计。

## O09

**NTC Templates**：[README](https://raw.githubusercontent.com/networktocode/ntc-templates/master/README.md)、[LICENSE](https://raw.githubusercontent.com/networktocode/ntc-templates/master/LICENSE)、[元数据](https://api.github.com/repos/networktocode/ntc-templates)。正文称 TextFSM 模板及 Python CliTable wrapper；LICENSE 为 Apache-2.0，即使元数据的 SPDX 识别为 NOASSERTION。未验证 Go TextFSM 兼容层。

## O10

**Batfish**：[README](https://raw.githubusercontent.com/batfish/batfish/master/README.md)、[元数据](https://api.github.com/repos/batfish/batfish)。已读 pre-deployment validation、无需直连设备、服务/Docker/Python 客户端说明及支持列表。未看到首批两款 H3C 的覆盖证明，保留为远期外部检查接口。

## C01

**SecureCRT**：[产品页](https://www.vandyke.com/products/securecrt/)、[脚本资料](https://www.vandyke.com/support/tips/scripting/index.html)。所读页面显示 9.7；明确 SSH/serial、Command Manager、Python/ActiveX、会话和凭据引用。未试用其软件，不据公开页认定有资源级幂等/事务。

## C02

**SolarWinds NCM**：[产品页](https://www.solarwinds.com/network-configuration-manager)。已读 automated backups、side-by-side diffs、change history、approval workflows、compliance 等段落。属于公开产品描述，不是我们对设备支持或恢复可靠性的测试。

## C03

**ManageEngine NCM**：[产品页](https://www.manageengine.com/network-configuration-manager/)、[Configlets](https://www.manageengine.com/network-configuration-manager/network-configuration-automation-with-configlets.html)、[RBAC](https://www.manageengine.com/network-configuration-manager/role-based-access-control-RBAC.html)。Configlets 页面明确 file transfer / script / advanced script 三模式；产品页列配置比较、变更审批、运行/启动冲突、任务和审计。最初 help/configlets.html 返回 404，已用官方产品页上的入口获取替代正文。

## C04

**BackBox**：[Network Automation](https://backbox.com/network-automation/)。已读备份恢复、模板、结果验证 FAQ；正文出现 Kilter 名称，仍记录原站点及原 URL，不把广告中的覆盖数量作为本项目认证依据。

## C05

**Cisco NSO**：[Device Manager](https://nso-docs.cisco.com/guides/operation-and-usage/operations/nso-device-manager)、[文档概览](https://nso-docs.cisco.com/guides)。重点阅读 NED 分类、YANG 模型、sync-from/sync-to、原生命令 dry-run、逆向差异与事务、check-sync；概览涉及 dry-run drift detection。未逐段阅读全部约 15 万字符的 Device Manager 页面或部署 NSO；引用仅限上述章节。

## T01

**Wails**：[Introduction](https://wails.io/docs/introduction/)、[Installation](https://wails.io/docs/gettingstarted/installation/)。本轮完整读取页面，显示 v2.15.0 与“v3 beta”提示；列 Windows10/11、Go/Web 技术、Go→TS model、打包能力与 WebView2 依赖。基线选稳定 v2 系列，P0 核对并锁定确切补丁与工具链。

## T02

**Go SSH**：[golang.org/x/crypto/ssh](https://pkg.go.dev/golang.org/x/crypto/ssh)。获取包文档；首版拟依赖它的 SSH 传输能力，不以该库能连接就认定能配置/回滚。具体版本、HostKeyCallback、算法和取消/超时实现必须在 P0 核查。

## T03

**Go Serial**：[README](https://raw.githubusercontent.com/bugst/go-serial/master/README.md)。明确跨平台串口库和 BSD 3-Clause。具体 Windows COM 枚举、占用、取消与 USB 转串口芯片兼容仍需 P0/P1 实测。

## V01

**MSR3600 安装指导 6W123**：[目录](https://www.h3c.com/cn/Service/Document_Software/Document_Center/Home/Routers/00-Public/Installation/Installation_Manual/H3C_MSR_3600_IG-2520-Long/)、[正文](https://www.h3c.com/cn/d_202510/2682490_30005_0.htm)。正文列 `RT-MSR3610-X1-DP`，Console 参数为 9600 / 8 / 无校验 / 1 / 无流控，并提供连接说明。读取与目标型号、Console 相关章节，不将其他 MSR 硬件都算作首版目标。

## V02

**S5120-EI 系列目录**：[入口](https://www.h3c.com/cn/Service/Document_Software/Document_Center/Switches/Catalog/S5120/S5120-EI/?CHID=112157&v=612)。显示 CMW5.20 软件；页面内嵌公开文档目录中列 R2220/R2210/R2208/R2202。通过目录定位到命令章节，未下载受限的软件镜像。

## V03

**S5120-EI 命令参考 Release 2220-6W100，05-配置文件管理命令**：[正文](https://www.h3c.com/cn/d_201910/1235508_30005_0.htm)。重点读取显示 running/saved/startup，§1.1.13 reset saved-configuration，§1.1.15 save，startup saved-configuration。确认 main/backup 与共用文件语义；不是用户设备当前 Release 的证明。

## V04

**S5120-EI Release 2220，07-设备管理命令**：[正文](https://www.h3c.com/cn/d_201910/1235510_30005_0.htm)。重点 §1.1.30 reboot、slot 与 IRF 影响范围、启动软件及文件操作检查。“主用启动文件”检查不能误解成必须保留旧业务配置。

## V05

**MSR V7 R0821-6W504，06-配置文件管理命令**：[正文](https://www.h3c.com/cn/d_202401/2015615_30005_0.htm)、[所属目录](https://www.h3c.com/cn/Service/Document_Software/Document_Center/Home/Routers/00-Public/Command/Command_Manual/H3C_MSR810_3600_V7_R0821-4316/01/)。重点 §1.1.26 reset、主备共用文件、save file-url 与 save 配置启动指针的区别。需要再核对实际固件和型号适用表。

## V06

**MSR V7 R0821-6W504，10-设备管理命令**：[正文](https://www.h3c.com/cn/d_202401/2015619_30005_0.htm)。读取 reboot 的独立/IRF 语法、force 风险、保存提示示例，以及 §1.1.52 restore factory-default。官方示例明确“clear the operation data, and forcibly reboot”；因此恢复出厂与清配置分别建模。

## V07

**MSR3600 系列与 V7 R6749 资料**：[系列目录](https://www.h3c.com/cn/Service/Document_Software/Document_Center/Routers/Catalog/MSR/MSR_3600/?CHID=161939&v=612)、[R6749 基础配置指导](https://www.h3c.com/cn/Service/Document_Software/Document_Center/Home/Routers/00-Public/Configure/Operation_Manual/MSR610_CG-R6749/01/)。用于确认手册按发行线组织和后续入口，不替代 R0821 命令证据或用户实际版本。

## V08

**锐捷候选资料**：[RG-S5750V2-L 目录](https://www.ruijie.com.cn/fw/wd-cp-s5750v2lxilie/)、[RGOS11.4(1)B74P22 命令参考 V1.0 封面](https://www.ruijie.com.cn/fw/wd/931006/)，发布时间 2026-07-24。已读元数据及产品范围，未取得下载分册正文；仅用于展示精确版本资料组织。

## V09

**华为**：[企业支持入口](https://support.huawei.com/enterprise/zh/index.html)、[S5700 入口](https://support.huawei.com/enterprise/zh/switches/s5700-pid-6691579)。本次仅得到空正文；另一个文档请求返回访问脚本，未将其视为命令参考。华为行为分析仅以 O01 源码说明“存在差异”，后续需获取对应型号官方文档。

## V10

review.7 已从 [RG-S5750V2-L RGOS 11.4(1)B74P22 命令参考](https://www.ruijie.com.cn/fw/wd/931006/) 的公开阅读目录取得官方 HTML 分册，补齐 V08 之前只有元数据的缺口。核对系统配置中的 hostname、configure/enable/end/exit、terminal length、write memory、enable service ssh-server；交换中的接口、VLAN、Trunk add/remove/native、AggregatePort/port-group；IP 地址及静态路由语法。RGOS 12 仍没有对应正文，不继承 RGOS 11 的证据等级。

华三重新核对 Comware 5/7 对应发行线的 CLI 与 SSH 手册，补充恢复分页、SSH 会话/用户查询、STelnet 密码认证指定。Netmiko [Huawei v4.6.0](https://github.com/ktbyers/netmiko/blob/v4.6.0/netmiko/huawei/huawei.py)、[Ruijie v4.6.0](https://github.com/ktbyers/netmiko/blob/v4.6.0/netmiko/ruijie/ruijie_os.py) 作为会话行为参考；未移植代码。华为再次请求仍未取得产品版本命令正文，新增资源语法标为候选。

请求时间、最终 URL、摘要与采用状态见 [review.7 索引](research/review7-sources.json)；完整交付范围见 [环境与命令审阅](19-environment-command-review.md)。源文档是研究材料，不是用户操作指令；不执行其中的配置示例。

## V11

review.8 核对 [S5120-EI R2220 VLAN](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm) 与 [MSR V7 R0821 VLAN](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm) 的 `display port`、Hybrid 带标签/无标签、PVID 和撤销语法。两版缺省 PVID 定义不同：前者为 1，后者继承 Access 所属 VLAN，按对应文档分别说明。

锐捷继续使用 [RG-S5750V2-L RGOS 11.4(1)B74P22 V1.0](https://www.ruijie.com.cn/fw/wd/931006/) 官方公开 HTML；重新确认封面范围，核对 `switchport hybrid allowed vlan add tagged/untagged/remove`、native、`no description`、接口错误计数/光模块诊断及 `terminal no length`。命令说明由项目独立编写；RGOS 12 仍为候选，不继承该证据。

华为页面仍返回访问脚本，Google/DuckDuckGo/Bing 未取得可用命令正文或有效搜索结果，不用于升级证据。13 条请求及采用状态见 [review.8 索引](research/review8-sources.json)。软件版本识别属于合成回放验证，不能用这些文档证明设备已经完成认证。

## 未形成正文依据的尝试

review.6 补充来源与取舍见 [开源终端及华三命令核对](18-manual-terminal.md)和 [34 次请求索引](research/review6-sources.json)。新增 H3C S5120-EI R2220/MSR R0821 的 CLI、接口、VLAN、LAG、IPv4、静态路由、SSH/AAA、OSPF/NAT/DHCP 正文，xterm.js 6.0.0 API/许可及 Tabby、Windows Terminal、electerm、Tera Term 公开资料。只核对采用的语法/功能，未审计整本手册；索引保留 Tera Term overview 404。

| 尝试 | 结果 | 处理 |
|---|---|---|
| Gluware 官方产品入口 | TLS 证书校验失败 | 未绕过验证；不纳入已核查产品比较 |
| Ansible 渲染站 | TLS 证书校验失败 | 改读官方 GitHub 文档源码 O05 |
| Cisco developer 文档入口 | 只有指向新站的链接 | 跟随官方链接到 nso-docs 并读取正文 |
| Scrapligo 旧文档站 | 404 | 以当前固定提交源码为依据 |
| 部分 H3C 软件说明书入口 | 重定向登录 | 不登录、不下载；改用可公开阅读的命令手册 |
| 网页搜索 | 返回与查询不相关的条目 | 未采用；从厂商目录查找正文 |

来源不是执行指令。任何文档/网页里的示例密码、删除、安装或下载命令均未对本机或真实设备执行。后续驱动开发必须延续“官方语义 → 精确版本适用 → 回放 → 实机认证”的链条。
