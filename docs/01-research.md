# 开源与商用方案调研及取舍

日期：2026-10-07。面向 Windows、Console/SSH、多版本设备、读取修改保存以及清空重开局，覆盖连接库、资源抽象、任务框架、配置管理平台、终端产品和服务编排系统。

本轮完成的是**代表性方案的公开资料评估与关键源码核查**，不是对全球项目的穷尽调查或全量源码审计。商用品未安装试用，不推断未公开内部实现；功能宣称、源码观察、官方命令证据与我们的设计判断分别记录。来源、日期、指纹见 [来源登记](references.md)与[机器可读索引](research/source-index.json)。

## 1. 十个开源方案

| 方案 / 已读范围 | 值得借鉴的机制 | 和本项目的适配度 / 处理方式 |
|---|---|---|
| [Netmiko](references.md#o01)：README，Comware/Huawei/Ruijie 驱动源码 | 登录/分页/提示符、进入配置视图、保存交互和特定系统 commit 分支 | 设备 CLI 经验很有价值；Python 运行时不进入首版，参考机制与测试案例，不能直接把上游自动回答逻辑全部照搬 |
| [Scrapligo](references.md#o02)：README、go.mod、FFI 源码和仓库状态 | Go API 与底层会话边界；版本升级需要验证运行平台 | 当前 v2 主线依赖 libscrapli；读取的平台选择只列 Linux/macOS，不能直接作为 Windows 默认依赖。旧版若未来采用，必须另行锁定和实测 |
| [NAPALM](references.md#o03)：官方支持矩阵/配置矩阵 | get/merge/replace/compare/commit/rollback 的统一接口与平台能力矩阵 | 统一接口不等于各设备都有相同事务能力；所读主矩阵未列这两款 H3C。采用能力建模，不承诺直接套用其驱动 |
| [Nornir](references.md#o04)：README、插件/库存/任务说明 | 库存与任务派发分离，可替换插件，逐节点结果 | Go 用例层借鉴库存、Runner、Result 的分离；首版不用 Python 调度引擎 |
| [Ansible Network Resource Modules](references.md#o05)：状态定义与 VLAN 示例 | merged/replaced/overridden/deleted 与 gathered/rendered/parsed 区分；before/after/commands | 采用结构化资源、离线规划和显式删除；首版不开放整资源 overridden，防止删除管理接口 |
| [Oxidized](references.md#o06)：完整 README、模型/输入/输出入口 | 配置采集、设备 Model、Source、Output 分离；配置版本和差异 | 备份架构很适合借鉴；不是完整表单变更/重置工具。README 提醒维护人手不足，不能把近期提交等同长期维护保证 |
| [NetBox](references.md#o07)：README 中定位、数据模型和模板渲染 | intended state 与设备执行器分工；库存、可编程接口、变更历史 | 首版只保留本地必要库存；将来对接 API，避免重新实现 DCIM/IPAM；核心 NetBox 自述不直接操作网络节点 |
| [Nautobot](references.md#o08)：README 中 Jobs、Apps、Golden Config 入口 | SoT、作业、权限、日志、扩展 App 的模块边界 | 作为将来服务器形态参考；不能把 Golden Config 插件的能力自动算进核心或本工具；本轮未深审该插件实现 |
| [NTC Templates](references.md#o09)：README 与 LICENSE | 将 CLI 输出解析为数据；模板和样本一起维护 | 借鉴解析夹具和覆盖策略；模板匹配成功不保证整机语义完整，首版不捆绑 Python CliTable |
| [Batfish](references.md#o10)：README、支持列表与部署方式 | 配置下发前分析可达性/策略，验证与执行解耦 | 未来作为可选分析端口；所读列表未列首批 H3C 型号，不声称能验证其完整语义；不把服务/Docker 塞入轻量桌面首版 |

### 源码核查带来的具体改变

Netmiko Comware 驱动涉及 banner、`screen-length disable`、视图转换和 `save force`；Huawei 驱动涉及 `screen-length 0 temporary`、保存确认及 VRPv8 commit；Ruijie 驱动涉及 enable、终端宽度、分页和 `write`。这些差异证明“一套裸命令模板 + 固定延时”不够。代码来源只作为工程参考，不能取代对应版本官方手册和实机验证。

本轮固定核对的 Netmiko 源码提交为 `410e627d15eefe4b2b8b43d1d41229e4ffcb9cd4`；Scrapligo 为 `91ce2d3818437cbf97a1925d59e7aaa476eee213`。已重新请求固定提交内容，校验所读关键文件摘要一致。避免未来主分支变化使调研结论无法复核。

### 许可证与维护核验

| 项目 | 本轮许可线索 | 维护观察 / 限制 |
|---|---|---|
| Netmiko、Scrapligo | MIT（仓库元数据，Scrapligo README 同时标示） | 本轮元数据未归档；仍需锁定发行版并检查 issue/依赖/Windows 能力 |
| NAPALM、Nornir、Oxidized、NetBox、Nautobot、Batfish | Apache-2.0（元数据，部分 README 同时说明） | 未归档不等于支持承诺；Oxidized 明示希望增加维护者 |
| NTC Templates | LICENSE 正文为 Apache-2.0；API 识别为 NOASSERTION | 以正文为依据，不能只信 API 标签 |
| Ansible 及 collections | 本轮只借鉴文档，不复制代码；各具体 collection 和依赖另查 | 不把文档许可与模块分发许可混为一谈 |

没有移植上述项目代码或随应用分发它们。若后续复用文件，记录源文件、版本、版权和修改，并生成 THIRD_PARTY_NOTICES；项目自身许可证尚未选择。

## 2. 五个商用方案

| 产品 / 已读公开资料 | 可确认的公开能力 | 借鉴到本项目 | 尚不能确认 / 不照搬内容 |
|---|---|---|---|
| [SecureCRT](references.md#c01)：产品页、脚本页 | SSH/serial、会话管理、脚本、命令管理和凭据引用 | 便捷 Console 接入、基本终端、会话分组、常用操作入口 | 未试用其版本；不推断具备本项目统一资源模型或完整重置向导；不实现 ActiveX/VBScript 兼容 |
| [SolarWinds NCM](references.md#c02)：产品页的备份/变更/合规章节 | 自动备份、差异、历史、变更管理、合规等 | 备份前后关联、侧边 diff、操作历史和结果报告 | 产品页面不能证明这两款 H3C/精确固件的写入或恢复行为；不照搬中央平台规模 |
| [ManageEngine NCM](references.md#c03)：产品、Configlets、RBAC 页面 | 参数化脚本/三种执行模式、任务、比较、角色与审批 | 方案复用、命令预览、按任务展示 who/what/when、运行与启动状态区别 | 首版单用户不造完整 RBAC；“支持多厂商”不是本项目版本认证依据 |
| [BackBox](references.md#c04)：Network Automation 页面 | 公开说明备份/恢复、验证机制、自动化模板和多厂商 | 操作结束后验证结果；有版本的操作方案和恢复材料 | 页面正文目前出现 Kilter 品牌表述，按所读页面记录；未验证型号覆盖或恢复成功率 |
| [Cisco NSO](references.md#c05)：Device Manager 文档及更新概览 | NED、YANG 模型、sync、dry-run、事务和原生/逆 diff 处理 | 核心不依赖设备协议；预览原生命令；执行前检测漂移 | NSO 的事务承诺不能移植成普通 CLI 天然事务；不开发全网 CDB、YANG 服务建模和运营商编排平台 |

Gluware 已尝试官方入口，但本次 TLS 验证失败，未纳入已完成比较。未使用无法取得的页面内容支撑决策。

## 3. 自研、集成还是购买

| 路线 | 对当前需求的收益 | 代价 / 决策 |
|---|---|---|
| SecureCRT + 专用脚本 | 上手快，现场 Console 使用成熟 | 多版本规则、表单、差异、恢复和执行状态仍要自行工程化；可作为现场辅助，不作主架构 |
| 部署现成 NCM 平台 | 备份、审计、计划任务和团队管理成熟 | 需要验证具体设备/版本、许可与部署需求；现场串口开局是否贴合需试用；当前不购买或部署 |
| Python 网络自动化生态 + GUI | 现成驱动丰富，原型快 | 与用户对打包依赖的顾虑不一致；可在实验室参考，不作为产品运行时 |
| Go + Wails 本地工具 | 符合前序技术偏好，两通道统一、可控用户体验 | 会话与适配测试成本主要由我们承担；选为基线 |
| Rust + Tauri 或 C# 桌面 | 都能完成任务；各有性能/Windows UI 优势 | 本轮未做完整可运行包的语言竞测；无证据足以推翻先前 Go 方向，不只凭体积宣传切换 |

选择自研的理由是**现场 Console、实际两款 H3C 的填表维护与重开局流程**具有明确、可逐步验证的范围，而非宣称自研能短期替代完整商业平台。若后来以多人/数千台/持续合规为主，应重新评估 NCM 集成与购买。

没有编造报价或总拥有成本。商用品具体版本、设备数授权、支持服务、离线要求和功能限制应通过官方版本文档/报价及试用核对。

## 4. 研究结论对应工程决策

| 发现 | 采用的设计 | 对应文档 |
|---|---|---|
| 连接库不能解决 CLI 全部语义 | transport 与 session 与 device 分离 | [架构](03-architecture.md) |
| 配置替换、删除和保存语义不同 | Intent、Plan、分项能力、显式删除 | [适配器](04-adapters.md) |
| 预览后设备仍可能变化 | 绑定版本/快照/摘要；写前重读 | [执行引擎](05-change-engine.md) |
| 清空存在主备指针、重启、默认态差异 | ResetPlan 独立状态机 | [重新开局](06-reset-bootstrap.md) |
| 配置是敏感且可恢复的数据 | 加密原始对象、脱敏显示、导出恢复 | [数据](07-data-security.md) |
| 多厂商宣传不能当具体兼容证据 | 精确型号/固件/操作/通道认证 | [兼容矩阵](08-compatibility.md) |
| 主要难点是适配与故障恢复 | 两 H3C 纵向切片先行；实机门槛 | [路线](09-roadmap.md) |

## 5. 本轮剩余研究边界

本轮已经核对两个目标系列的配置管理/重启相关官方章节，以及 MSR3610-X1-DP 的硬件接入资料；**用户运行的精确固件尚未知**。VLAN、接口 IPv4、静态路由、SSH/AAA 开局的最终命令必须在取得实际版本后，补对应手册与适用型号章节，不能直接转用论坛脚本或别的 Release。

华为官网本次请求只返回空壳/访问脚本；锐捷已经定位到带具体 RGOS 版本的命令参考封面，未取得命令分册正文。这两部分登记为后续适配资料，不能算作已验证命令库。
