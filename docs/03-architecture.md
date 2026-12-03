# 系统架构与设计决策

状态：0.2.0-review.39 已实现审阅版。本文列出当前目录和契约；源码以 [ports.go](../internal/ports/ports.go) 为准。本轮维护边界见 [项目维护规范](35-project-maintenance.md)，需求映射见 [实现对照](11-implementation.md)。下方按 review 编号的段落保留演进背景，当前库存与计划契约见 [本轮设计](51-inventory-bootstrap-consistency.md)。

review.28 将状态同步与选择展示分离：作业终态在统一入口检测，采集完成无论当前页面均刷新运行状态；设备列表只在档案或身份变化后读取。终端 Attach 返回代次、已确认游标和输入序号，所有界面 I/O 校验代次；流结束释放设备租约，尾部最多保留 30 秒。SQLite v12 同事务更新不透明引用索引，清理不读取历史正文；压缩器只在单次事务或导出中复用。见 [生命周期与索引维护](40-lifecycle-index-maintenance.md)。

review.23 将 SSH 兼容展示收敛到 inventory 内组件，候选指纹生命周期仍由连接用例负责。通用产品与现场部署资料分开；源码收录、文档和发布规则共享单一清单，避免多个脚本各自递归打包整个工作区。未新增运行依赖或变更领域、端口、存储契约。

review.20 的 Comware 规划器把观测快照作为只读输入，只为本次变更保存 VLAN/接口结果；VLAN 查询先查变更再查观测，删除依赖检查按原接口逐项合并变更。临时资源表的大小随意图规模增长，不再随整机接口/VLAN 数增长；删除依赖检查仍需扫描所有接口。该策略限于适配器内部，不新增领域模型、缓存、兼容包装或基础设施依赖。CLI 接受锐捷接口类型与编号间的空格，主机名绑定和整行匹配保持独立。

review.19 保持现有端口边界，终端输出采用按需增长、最多 1 MiB 的环形缓冲；确认游标只移动读位置，不搬移积压输出。useTerminalTransport 独立保存唤醒代次，避免在途读取吞掉输入/显示事件。无 PTY 的串口尺寸请求也检查取消和关闭。Wails CLI 与 CI 工具链均读取 go.mod，去掉重复固定版本；更新 SDK 不要求业务核心改动。

review.18 将当前快照失效集中在 application/snapshots.go：每次内部采集开始即撤销旧基线；普通执行/清空开始前、重启前及保存前分别失效。历史记录不删除，只有成功归档的最新观测才能重新用于规划。取消、写失败与重启未知不能把 preflight/cleared 快照冒充操作后状态。

脱敏算法位于 session/cli/redaction.go，与 I/O 循环分开；Normalize 对普通 UTF-8 文本直接复用，只有控制字节才进入状态机。bridge 复制结构化资源的可变字段后脱敏；SnapshotSource 先完整脱敏，再按最多 64 KiB 文本返回一页，单来源缓存最多保留 8 MiB 脱敏文本，一分钟无访问、维护和导入后失效；到期回调校验代次，不能释放后续更新的内容。首次读取仍解密、解压整个来源，不宣称存储层流式读取。当前存储契约为 SQLite v13 / NWBK10。

## 1. 架构形态

采用模块化单体和端口/适配器架构。界面、业务、设备差异、外部资源相互分离；首版在一个桌面进程中组装，不引入微服务、消息队列或常驻服务器。

```mermaid
flowchart TB
    UI[Vue / TypeScript 界面] --> B[Wails 薄桥接层]
    B --> A[应用用例与作业协调]
    A --> D[领域模型 / 意图 / 计划 / 状态规则]
    A --> P[业务端口 interfaces]
    AD[设备适配器 / 解析器 / 能力包] -.实现.-> P
    ST[SQLite / 加密对象存储 / 凭据库] -.实现.-> P
    AD --> SP[ports.Session]
    S[CLI 会话引擎] -.实现.-> SP
    S --> T[io.ReadWriteCloser 字节流]
    SSH[SSH transport] -.实现.-> T
    COM[Serial transport] -.实现.-> T
    SSH --> DEV[企业路由器 / 交换机]
    COM --> DEV
    ROOT[Composition Root] -.组装.-> A
    ROOT -.组装.-> AD
    ROOT -.组装.-> ST
```

实线表示使用，虚线表示实现或组装。核心模块只 import 核心数据和它需要的端口；不向核心导入 Wails、Vue、SSH 库、SQLite 或具体厂商。事件用于呈现作业进度，不替代必须可靠完成的数据库写入。

## 2. 模块边界

| 模块 | 职责 / 输入输出 | 禁止承担的职责 |
|---|---|---|
| domain | DeviceIdentity、ObservedState、Intent、Plan、JobOutcome；校验纯数据 | 网络 I/O、SQL、UI、厂商命令字符串 |
| application/inventory.go | 档案、端点关联、凭据引用 | 根据 IP 直接认定同一设备 |
| application/service.go、sessions.go | 服务生命周期、租约、连接与互斥 | 解析 VRP/Comware 视图 |
| application/queries.go | 固定查询目录、白名单校验、查询执行前失效基线 | 任意命令入口或流式交互终端 |
| application/terminal.go | 手工接管、整会话设备租约、会话 ID 和关闭释放 | 提示符解析、自动保存、厂商配置编译 |
| application/snapshots.go | 调用适配器采集、身份核对、快照持久化和摘要 | 静默丢弃未知配置 |
| application/plans.go、driver_support.go | 计划封存、实现接口和设备认证门槛 | 凭空假设设备支持某命令 |
| application/jobs.go、changes.go | 调度、防重、检查点、普通变更、验证、保存与历史 | 自动重放结果未知的写命令 |
| application/reset.go | 主备清空、模拟重启、默认状态核对；实机重接待实现 | 借用普通变更的自动保存路径 |
| adapters/comware、readonly | 版本校验、资源解析/原文采集、已实现的规划/保存/重置策略 | 控制全局 UI、直接写任务数据库 |
| adapters/discovery | 实现 PlatformDetector，只读版本探测后返回已注册系统 ID | 解析资源、自动写配置、超时后猜测备用命令 |
| session/cli | 提示符/权限/分页/回显/交互、流缓冲、超时、归一化 | 判断 VLAN 应为多少、持有长期凭据 |
| session/terminal | 有界原始字节流、游标确认/背压、输入序号、超时和尺寸 | 修改控制字节、判断命令已成功或替用户应答 |
| transport | 连接、Read/Write/Close、超时取消 | 猜测命令是否成功、自动保存 |
| storage/store、schema、history、backup / vault | 记录事务、当前结构初始化、加密摘要/设备索引/游标、恢复包、OS 密钥保护 | 旧库兼容、推导设备配置行为 |
| bridge | DTO 验证、用例调用、进度事件、错误翻译 | 允许前端直接执行任意驱动方法 |
| frontend/features | 设备、配置、变更、重置、历史、终端功能切片 | 根据品牌拼 CLI、自行判断执行成功 |
| frontend/features/workspace/useWorkspace | 选择代次、会话与快照读模型、历史轮询、过期状态 | 编译变更、实现终端传输 |
| frontend/features/workspace/useEnvironment、EnvironmentHome | 环境筛选、最近选择、搜索与首页展示 | 修改端点类型、断开连接、保存配置 |
| frontend/features/inventory/demo | 查库存并复用/创建演示档案 | 控制导航、接管手工终端、覆盖已有配置 |
| adapters/commands | 明确分支的版本签名、固定查询组合、按厂商拆分的手工参考和来源 | 自动规划写命令、推断未知主版本、提升认证等级 |
| frontend/features/terminal/useDeviceQueries | 查询请求、按设备忙碌状态、切换响应隔离；TerminalPanel 只展示和发事件 | 接收自由输入、保存凭据或绕开后端锁 |
| frontend/features/terminal/useTerminalTransport | 输入队列、游标确认、空闲退避、尺寸串行合并、关闭与渲染完成协调 | 依赖 xterm、命令语义或配置规划 |
| application/job_results.go | 失败最终记录的有界重试、原始结果与存储错误分离 | 重放设备命令、静默丢弃唯一证据 |
| bridge/config_source.go | 脱敏配置单来源缓存、UTF-8 安全分页 | 修改原始证据、在截断后才脱敏 |
| frontend/features/inventory/useDeviceActions | 设备编辑、删除、演示入口及结果隔离 | 接管连接底层协议 |
| frontend/features/workspace/useWorkspaceAction | 并发请求计数、错误提示和失败刷新 | 用忙碌状态代替后端设备锁 |
| frontend/features/inventory/useInventory | 库存全量/局部读取合并、变更与删除标记 | 控制工作台选择、会话传输或编译命令 |
| frontend/features/settings/useStorageActions | 根级备份/整理状态、完成同步和统计读取 | 持有页面口令、自动重发结果未知的导入 |

端口定义在消费端附近，只抽象现有边界。不建立一个包含数百个方法的万能 DeviceManager。共享模型避免循环依赖；厂商之间以小的可组合策略复用，不构造多层继承树。

## 3. 实际目录

```text
main_windows.go             # Wails Windows 入口
cmd/review/                 # 仅模拟的回环浏览器入口
internal/bootstrap/         # 依赖组装根
internal/domain/             # identity, resources, intent, plan, outcome
internal/application/        # inventory, collect, planning, jobs, reset
internal/ports/              # 必须共享的最小接口
internal/adapters/comware/   # 识别、解析、规划、保存与重置
internal/adapters/commands/  # 查询组显式组合；reference_h3c/huawei/ruijie 分开维护
internal/adapters/discovery/ # 只读探测；由消费端 PlatformDetector 注入
internal/adapters/readonly/  # VRP/RGOS 版本确认和原文采集，拒绝写入
internal/adapters/simulator/ # 持久模拟设备，解释正式命令
internal/session/cli/        # 提示符与交互状态机
internal/session/terminal/   # 手工原始字节、背压与输入顺序
internal/transport/          # ssh, serial, replay
internal/storage/            # SQLite 内加密记录、事务、恢复包
internal/vault/              # windows, memory（测试）
internal/bridge/             # Wails DTO / endpoints / event mapping
frontend/src/features/      # workspace, inventory, config, plans, bootstrap, history, terminal, settings
frontend/src/shared/        # 无厂商逻辑的通用控件
profiles/                   # 研究/能力声明校验目录，不是运行时插件配置
internal/**/*_test.go        # 回放、规划、作业、存储、SSH、DPAPI 测试
frontend/tests/             # 浏览器完整操作验证
docs/                       # 规划、ADR、验证与发布记录
```

application 按上表拆为职责文件，仍在同一 Go 包内，共用设备租约和服务关闭边界；文件拆分不等于独立服务。service.go 仅保存共享状态和生命周期。Comware5/7 共用家族包的明确版本分支。VRP/RGOS 共用只读证据采集骨架，不共用 Comware 资源解析器。命令注册表由前端和文档生成器共同消费；型号目录仅登记候选研究与空实机认证，运行时不加载外部代码。

当前明确保留的耦合：模拟器复用 Comware 解析/计划代码；bridge 使用命令目录、脱敏及应用备份用例。对话框、枚举和探测由可注入 NativeHost 隔离，默认桌面实现仍在 bridge/native.go。依赖规则显式登记这些外围实现；新增生产厂商不能反向依赖应用或其他厂商。

关闭契约：设备操作取得 gate 时在同一互斥区登记活动数，作业接管同一租约；租约表只保存当前占用的 ID，释放时移除，不为每个曾访问的 ID 保留互斥锁。Close 禁止新租约，取消服务上下文，等待连接/采集/终端及作业退出，再关闭会话，最后由 bootstrap 关闭存储。Close 可重复调用。Connector.Open 与 Session.Execute 必须响应传入的取消上下文。档案保存和删除按 inventory → device 的一致顺序获取租约。能力由厂商声明，应用层以一个判断函数执行门槛；传输和存储不判断认证。

便携目录策略位于 bootstrap/portable.go，入口将目录传给存储和 WebView2；领域和适配器不感知包装方式。前端异步快照/计划以设备 ID 和选择代次核对响应，防止切换工作台后显示旧请求结果。

review.13 的发行职责也分开：便携 ZIP 只包含运行所需程序、独立用户指南及许可证/SBOM，源码审阅 ZIP 保留全部架构、研究、测试与历史证据。独立指南由用户手册派生并去掉未打包的本地链接；不删除审阅证据来缩小运行包。

review.5 的工作台数据状态位于 useWorkspace，查询请求状态位于 useDeviceQueries，生命周期长于单个标签面板。设备查询提交后在 UI 标记基线过期，成功/失败均刷新会话；只有当前连接的最新快照能用于新计划。App 仍协调表单动作与布局，尚未实现前端全部用例的包级隔离。

review.7 将环境导航、首页和演示库存初始化拆出 App。环境是档案的视图筛选，不是传输全局开关；切换沿用设备选择代次清理快照和计划，手工终端仍按 session ID 挂载。review.8 新建真实档案默认 SSH + 自动识别，手动指定系统继续保留；模拟档案必须指定场景。

review.8 将版本签名集中到 commands/identify.go，探测顺序位于 discovery，应用只消费 PlatformDetector。bootstrap/drivers.go 为运行时与目录导出构造同一驱动表，Comware 实例明确绑定 5/7；导出器读取真实 ReadCommands/Version，生成器校验 profiles 中的驱动版本。auto 保存在档案中，Identity 保存最近成功采集的版本；每次连接仍重新探测，不把上次记录视为当前事实。

CLI 的 normalizer 保留跨分片 ANSI/CRLF/UTF-8 状态，只扫描新内容和当前行，完整响应不逐次重复处理；4 MiB 总量、64 KiB 单行上限及只匹配当前行的最多 8 条确认规则明确失败边界。手工终端采用独立可复用缓冲和 useTerminalTransport；组件首次使用时加载，未展开的参考条目不创建 DOM。useWorkspace 只轮询未完成 Job，结束后刷新一次历史；历史响应另有请求代次，提交新作业会作废在途旧历史。

库存与历史通过各自端口分页，存储复用私有 recordPage，按持久写入序号 revision 降序，避免时钟同值和回拨造成乱序。每次查询只解密本页，额外行仅判断下一页，返回前释放游标。无生产消费者的 Repository.Records 已删除。SQLite 使用 `(kind,revision DESC)` 索引；request 唯一索引通过 ClaimedJob 提供直接防重查询，核心不接触 SQL。旧 List 和 Terminal 查询接口均已删除。

Repository.History 使用 `(kind,device,revision DESC)` 索引，在数据库内筛选和限制数量。快照摘要与结构同一行写入，用独立 AAD 加密，只含 id/deviceId/at/complete；四来源原文在同一事务内分别写入 source 记录。device 是不透明的档案、作业或所属快照 ID 索引，地址/名称/凭据不进入索引。导入从认证正文重新派生索引与摘要，不备份冗余列。Jobs/Snapshots 为 `(id,cursor) → {items,next}`，应用每页 30 条；游标绑定设备和类型，以字符串传输 revision，避免 JavaScript 整数精度损失。

前端历史按需追加、按 ID 去重；设备选择代次和历史刷新代次共同拒绝迟到页。刷新或作业结束重新读取第一页，追加请求失败保留原列表和游标。分页是实时历史，不是跨请求数据库快照：翻页期间被更新的旧作业可能移到第一页，刷新后查看。loadSnapshot 保持独立代次保护，后端仅在快照和身份档案持久化均成功后发布可规划基线。

自动化 Session 是有界的命令/提示符交换；手工终端通过独立 InteractiveSession 与可选 TerminalConnector 实现。transport 的流工厂同时供 cli 与 terminal 使用；后者不执行自动同步、收集或确认。关闭服务时先关闭长期手工租约再排空其他 gate。完整依赖与限制见 [手工终端实现](18-manual-terminal.md)。

review.10 的 Comware 解析器在适配层验证独立结束行和 VLAN 范围，不把格式错误降为有效资源；采用有界标记表和逐行迭代控制临时分配。VRP/RGOS 的完整原文只保存于 Raw，Unknown 使用明确的未解析标记，避免双份序列化；没有改变领域字段或仓库格式。CLI 归一化只处理已知的华为格式空格，不模拟任意终端光标。前端参考目录按展开状态加载，分类/请求代次随分支切换，厂商语法仍完全位于 commands。

review.12 将 VLAN 集合运算和命令分批分别放在 Comware 的 vlan_sets.go、vlan_commands.go；领域只验证 ID、数量、重复及冲突，不携带厂商命令上限。规划器保留资源级 diff，发送步骤按手册最多 10 组压缩范围，保持增加/PVID/移除顺序。Comware 驱动为 /0.3.2。旧 SQLite 升级逻辑已在 review.13 删除。

schema.go 仅初始化 SQLite v13 空库，PRAGMA 与拒绝检查共享版本常量，拒绝旧格式且不自动删除数据。jobs.go 在同一事务追加加密事件并写入轻量作业摘要；pending 索引供启动恢复使用。maintenance.go 按引用保护删除记录，保留正文不重写，有可回收页才 VACUUM。BackupRepository 协调导出/恢复；独立只读连接以 WAL 一致视图导出 NWBK10，避免占住单写连接。归档逐帧认证与有界压缩，导入验证结束帧、事件连续性及所属作业；仅空库单事务恢复，完成结果保留，中断标记未知。

Comware 当前驱动为 /0.3.6。静态路由目的前缀统一掩码化；Unknown 中存在未建模 ip route-static 属性或缺省策略时，只拒绝路由规划，避免把 preference/description/VRF 配置误当为空。不相关的系统名修改仍可独立规划。复杂路由参考不自动升级为执行能力。

review.15 将 `ConfigPersister.Persist` 改为返回 `(Snapshot, error)`，不保留旧签名。厂商负责保存应答、身份、运行资源与主启动配置的核对；应用 `storeSnapshot` 统一身份关联、保护策略、加密归档和读回，成功后才发布基线。保存前清空旧基线，归档失败保留 `Persisted=confirmed`，整体作业报 `storage_failed`，不能假装完整成功。驱动不直接写数据库，应用不重复执行一轮整机采集。

路由规划按前缀/下一跳排序副本并二分查找，避免逐意图全表扫描；验证器用 Route 结构键避免拼接临时字符串。接口排序每个组件复用 Intl.Collator，保留原有自然顺序。两项优化均不改变源快照或扩大自动写入范围。

VLAN 删除依赖位于 `comware/vlan_dependencies.go`：先构造有界删除集合，再检查意图应用后的接口，覆盖 Access、Trunk 的 PVID/允许列表、SVI 及未知配置/模式；不存在 VLAN 的删除保持幂等。只读检查不修改原快照，厂商关系规则不进入领域或 UI。VLANChange.Name 省略表示保留，显式空串表示恢复默认，Comware 编译为 `undo name`；不保留另一套旧语义接口。

Resources 按每页 50 项切片已有快照，ResourcePager 仅负责页码交互。端口保持自然排序、跨页选中编辑；切换资源或新快照重置分页。这减少 DOM 数量，仍会完整传输/解析快照，不是数据库分页，也不宣称恒定内存。重置的默认态检查额外拒绝 Hybrid/未知模式、自定义 VLAN 1 名称和非默认允许列表；仅证明当前建模字段，精确设备出厂默认值仍待认证。

review.17 的 SSH 在 TCP 建连后保留同一 15 秒期限，覆盖认证、通道、PTY 和 Shell；Shell 成功且调用未取消后撤销底层期限，既有 CLI/terminal 继续拥有自己的操作超时。失败清理由流工厂集中处理，传输层不感知厂商。Comware 的启动文件只做共享结束标记检查；运行配置及保存一致性校验仍做完整解析。主备指向同一路径时成功、内容不完整和明确拒读均复用本次采集结果，传输异常立即终止，不跨采集缓存。接口 /32 规则属于 MSR V7 适配器，领域继续验证通用 IPv4，静态路由和其他厂商不继承该接口限制。

## 4. 已实现的驱动契约

review.11 把 PTY 尺寸请求收敛到 useTerminalTransport：最多一个在途请求和一个最新待发送尺寸，组件只测量并用同一范围调整渲染网格。关闭期间返回的输入结果按未知处理。自动化 CLI 仅将完整控制行识别为分页，普通描述原样保留；读取循环复用接收缓冲、队列只持有实际字节数的副本。commands 按分支惰性初始化只读参考；详细资料取代同命令的通用查询描述，返回值仍复制隔离。未新增跨层依赖、数据迁移或驱动契约。

```go
type Driver interface {
    Version() string
    Collect(context.Context, Session, string) (domain.Snapshot, error)
    Capabilities(domain.Identity, string) []domain.Capability
    ReadCommands() []string
}
type PlatformDetector interface {
    Detect(context.Context, Session) (string, error)
}
type ChangePlanner interface {
    Plan(domain.SnapshotView, domain.Intent) (domain.Plan, error)
}
type ConfigPersister interface {
    Persist(context.Context, Session, domain.Snapshot) (domain.Snapshot, error)
}
type ResetDriver interface {
    Reset(domain.SnapshotView) (domain.Plan, error)
    Reboot() domain.Step
    CheckDefault(domain.Snapshot) error
}
```

内部 driver_api_major=4；配置目录 schema_version=1，恢复包 NWBK10，SQLite v13。Driver 是注册所需的只读契约，其余接口按实现能力组合。接口存在表示实现可调用，不表示设备已认证：创建计划和执行前仍核对身份、通道和 Required 能力。执行支持在 Claim 前解析，缺少规划、保存或重置实现时返回错误，不能靠空方法、零值重启步骤或 panic 兜底。构造服务时复制注册表；驱动实例须保持不可变或自行保障并发安全。

接口参数不出现具体 SSH/串口类型。设备适配器将规划结果编译成步骤，当前执行模型仍面向 CLI。NETCONF 事务执行器尚未实现，届时需设计协议适用的业务端口，不能把现有字符串步骤描述为通用协议支持。

Wails 边界为 Collect、CreatePlan、Execute、Job、Cancel 等 DTO 方法；Execute 立即返回作业。UI 轮询持久状态，每步骤记录递增序号，尚未采用事件推送。CreatePlan 随新开局意图接收可空凭据，PlanView 不返回密码或秘密引用；事件不含敏感命令参数。库存列表只返回摘要，详情独立读取。

## 5. 决策记录

| ADR | 决策与理由 | 代价 / 何时重评 |
|---|---|---|
| ADR-001 | Go + Wails v2 + Vue 3/TS：贴合先前讨论与 Windows 体积、维护要求 | WebView2 依赖；P0 测包体和最低 OS；稳定版本可用性不足时重新评估 |
| ADR-002 | 模块化单体：现场离线、单用户，不承担服务器运维 | 多人协作时引入受保护的服务边界；现在只保留可替换端口 |
| ADR-003 | `x/crypto/ssh` + `go.bug.st/serial`，CLI 会话引擎独立 | 自己维护提示符/交互；必须用回放和实机验证；不直接绑定 Scrapligo v2 主线 |
| ADR-004 | 资源意图 + 局部语义规划 | 首版无法编辑所有 CLI；换来可控删除、幂等和可验证影响范围 |
| ADR-005 | SQLite + 加密对象 + Windows 密钥保护 | 首版单用户；大规模跨主机协作再换实现，不让 SQL 进入业务 |
| ADR-006 | 内置 Go 驱动 + 受约束数据配置包 | 不加载任意 Go plugin/DLL/Python；未知能力需要新代码和测试 |
| ADR-007 | 运行态、验证态、保存态分开 | UI 多几个清楚的状态；能避免“命令没报错=保存成功” |
| ADR-008 | 清空重开局独立生命周期 | 比两条命令更多实现量；保证旧配置不被意外保存回来 |
| ADR-009 | 自动写入只开放已认证的精确组合 | 新固件先读后认证；不为扩大宣传覆盖率放宽匹配 |
| ADR-010 | 本地能力不依赖实时抓官网/LLM | 官网资料转成经审核的能力包；设备操作不受网页漂移影响 |
| ADR-011 | 基础只读契约与可选规划/保存/重置接口分离 | review.3 已出现只读占位方法，故提前拆分；接口存在与实机认证分开检查，普通变更和重置保持独立 |
| ADR-012 | 固定查询与手工终端分开，review.6 已实现独立流工厂/InteractiveSession/全会话所有权 | xterm.js 只负责呈现，手工原文不自动脱敏或持久化；返回自动化需重新连接、识别和采集 |
| ADR-013 | 环境切换只改变导航与筛选，保留连接和档案；新建默认值由当前环境决定 | 顶部连接数统计所有环境；需要断开时通过具体设备操作，避免切页暗中执行设备动作 |
| ADR-014 | 默认自动读取版本，手动选择仍需版本校验；探测器与资源驱动分开 | 未知分支或异常输出停止；手工终端不自动探测，不能把识别成功当成精确固件认证 |

当前使用原生 Vue 表单与纯文本原文面板、modernc.org/sqlite，无 ORM/CodeMirror。便携包附 SBOM 与第三方声明。

## 6. 扩展和维护规则

- **新增型号/补丁**：补官方证据、身份样本、能力与回放；仅明确相容的操作共享规则。新增型号无需改变用例 API。
- **新增厂商**：实现 identity、session、parser、resource planner、verification、persist；reset 单独认证，不能因普通写入通过自动开启。
- **新增资源**：领域 schema + 表单 + 规则校验 + 适配能力 + 验收一起提交；小版本可增加可选字段，大版本处理破坏性变化。
- **新增协议**：实现业务端口及协议专用执行器；沿用快照、计划、审核和结果模型。
- **库存集成**：明确外部 ID、单向导入和冲突规则；外部“期望状态”不能覆盖实时观测值。
- **将来拆服务**：确有多人、远程 worker 或规模需求后，再加认证、授权、租约和事件传输；不把现有 Wails 调用裸露为 HTTP。

`go test ./...` 自动执行 [Go 导入规则](../internal/architecture/dependencies_test.go)，通过 Go 语法树读取所有 internal 生产文件，包括非当前 OS 的文件；检查核心依赖方向、生产厂商隔离、外围依赖白名单和未知模块。集成测试可使用具体实现，不计入生产导入图。Python [范围检查](../scripts/check_architecture.py)检查前端写命令模式与认证目录；它不是任意字符串拼接的静态证明。作业行为和重置禁保存由回归测试验证。

## review.28 扩展边界

- `domain/statuses.go` 定义 JobStatus、CapabilityStatus、CapabilityID，契约生成器读取这些常量生成 TypeScript 联合类型；新增值必须同时提供前端展示语义。
- JobRepository 使用 SaveJob 类型化保存检查点；通用 Put 拒绝 job/snapshot，证据仍通过 ArchiveSnapshot。
- `bridge/native.go` 的 NativeHost 封装文件对话框、端口枚举和指纹探测。默认桌面实现仍在外围，测试可注入；核心层没有 Wails/系统依赖。
- `record_refs` 保存不透明 ID 关系，作业恢复窗口单独索引。索引从认证正文构造并与所有者事务提交；导入重新生成，禁止由恢复包直接提供索引。
- 维护预览与执行共用同一候选查询，SQLite 临时表持有候选集合。普通保留周期不变；作业证据无隐式过期策略。

## review.29 校验与状态共享

资源预算统一在 `domain/limits.go`，地址语义统一在 `domain/ipv4.go`。Comware 解析与规划使用同一资源上限，规划检查合并后的接口 VLAN、路由和用户总量；等量路由替换先删除再新增。离线审计仅新增对纯领域函数的依赖，导入守护仍禁止其访问 application/storage/transport。

`features/history/useJobTracker.ts` 由工作台根组合一次，通过类型化参数提供给全部历史；两个视图都按作业身份解析当前状态。每轮最多并发 8 个状态请求，保留活动任务和最近 100 个终态，完成同步保留重试语义。设备导航分页不改变库存搜索范围，当前库存以浅响应式数组及 ID 索引读取。

ForgetCredentials 经 inventory 和设备锁解除指定 SSH 端点的凭据引用，与 SaveConnection 共用更新路径。存储继续按引用索引保留秘密，不能为界面“忘记”操作破坏历史计划。详细边界见 [本轮设计](41-planning-validation-history.md)。

## review.31 状态恢复与有界读取

Device(id) 支持定向库存更新；前端保存结果直接进入库存索引，日常会话/任务刷新不再读取全部加密设备。SaveDevice 通过 InventoryRepository 创建稳定请求对应的档案；端点唯一性由 storage/inventory.go 的 HMAC 索引在事务内保证，保存不再遍历解密整个库存。功能组合只依赖显式的小接口，SSHCompatibility 位于 shared 并被连接与开局验证共同使用。

Job.RecordPending 仅为应用内存覆盖状态，不写入数据库；JobSummary.recordPending 显式表达本地记录尚未持久化，与设备 PersistedState 无关。跟踪器保持待落盘任务，终态缓存仍限制最近 100 个已落盘任务；较晚返回的旧待落盘响应不能覆盖已确认终态。

bridge/text_pages.go 统一整行脱敏和 UTF-8 分页，配置与查询各自持有一份有界来源。RunQuery 返回结果身份及首个 TextPage，QueryPage/ReleaseQuery 按身份读取与释放；新请求使旧请求失效，避免跨设备迟到响应替换缓存。查询缓存五分钟后自动释放。详见 [前轮设计](43-reconciliation-bounded-reads.md)和[当前库存契约](44-inventory-atomicity-audit-budget.md)。

## review.32 库存事务与资源生命周期

InventoryRepository 只暴露 CreateDevice 与 DeleteDevice 两个库存事务。application 保留设备锁、连接限制、平台和领域校验；storage 统一处理端点归属、原子提交与新建请求标记。普通记录写入、凭据保存、快照归档和恢复均同步端点索引，不能绕过唯一性。删除设备同时删除模拟状态及索引，成功提交后才回收模拟器缓存，既有历史与创建标记保留。

桥接 SaveDevice(device, requestID) 新建必须带 32 位十六进制请求标识，编辑必须为空。Device(id) 返回 Device 或 null，读取失败仍为错误；这一映射由 application.LookupDevice 完成，bridge 不依赖 ports/storage。前端表单固定创建标识，结果不确定时只补读对应档案；删除同样核对后端存在性。在途库存请求使用全局递增序号，完成即移除记录，迟到结果不会覆盖较新的库存。

审计将同设备相同地址/前缀合并后比较，以结构化冲突键去重后格式化，达到报告上限后停止跨设备告警计算；接口清单仍完整返回。StorageStats 在只读连接的一致事务中查询，不排队占用写连接。源码仍采用模块化单体，不新增服务、UI 框架或兼容层。

## review.33 重连与状态恢复

存储连接通过 file URI 编码路径，并在每个物理连接设置 foreign_keys、busy_timeout、synchronous；WAL 文件模式在初始化时设置。通用 RecordRepository 仅保留 Put/Get/Records，删除由库存事务及引用维护用例承担。模拟器依赖私有 Get/Put 小接口，运行账号与每份启动文件的账号映射分离；保存和重启分别复制映射，密码不进入展示配置。结构变更采用 SQLite v12 / NWBK9，拒绝旧数据格式。

前端库存回读收敛到 reconcileDeviceChange；设备忙碌计数按 ID 隔离，初始化使用全局作用域。TerminalWorkspace 负责多终端展示和共享历史行预算，useTerminalTransport 负责游标、输入序号及有限读重试，根组件保留唯一选择和会话状态。JobDetails 复用历史阶段映射并显示步骤/影响，不增加详情请求。历史设计见 [review.33 说明](45-reconnection-state-recovery.md)。

## review.35 连接接管与读取边界

OpenTerminal 接收可空 SSHConnectionSettings，应用层在容量、凭据和传输参数预检、原子设置保存之后才释放原租约。ConnectionValidator 由 transport 实现、bootstrap 转发；桥接方法仍为 43 个，生成契约同步新签名。模式转换及 IPv4 平台规则集中在 Comware 适配层，规划器和模拟器共用。

StorageStats 的 context 贯穿端口到 SQLite，记录数和字节数共用一次分组聚合；根级数据操作管理一个在途统计、30 秒缓存及维护后失效。SessionState.Closed 为不等待 I/O 的状态读，会话排序与能力计算位于全局锁外。具体取舍见 [设计](47-takeover-state-consistency.md)。

## review.34 状态归属与资源上限

useInventory 独立承担库存读写合并：全量响应叠加请求期间的局部修改/删除，不因新增一个设备丢失整表。useStorageActions 在根组件存活，SettingsPanel 只持有表单，导入/整理完成或响应错误后均同步工作区、统计与当前历史视图；写操作不自动重发。JobDetails 监听稳定标量，同页事件请求串行且有界。

模拟器拆分 configuration.go 与 render.go，按 Identity.OS 生成平台配置，领域校验前不修改数据/视图；重复无变化命令不落盘，dirty 仍重试。应用层原子预留最多 8 个终端名额（含建立连接和尾部回收），失败和关闭释放，同设备重开先回收旧尾部；Info 传递领域常量，TypeScript 契约自动生成。运行驱动仍以 bootstrap.Drivers 为唯一注册点，profiles 仅用于目录声明校验。见 [当前设计](46-state-ownership-simulator.md)。

## review.36 规划与资源预算

规划和重置使用 SnapshotView，比较元数据在归档时产生；核心层没有新增具体存储或厂商依赖。接口地址约束来自适配器能力，前端只读取契约并提交意图。自动连接预留与已有租约共用上限，备份导入利用事件索引验证顺序，中断作业按 64 个一批恢复。详细设计见 [规划与资源预算](48-planning-resource-budgets.md)。

## review.37 DHCP 检查与接口契约

离线审计增加独立 DHCP 解析及区间索引，前端范围组件消费生成 DTO 并复用分页；43 个桥接方法与前端 API 双向覆盖。配置冲突按地址/网段聚合，报告按解析规模预分配，前端使用浅响应式结果。设备编排与离线规则依旧分离，无新增迁移层或外部服务。见 [当前设计](49-dhcp-review-contract.md)。

## review.38 界面读模型与请求一致性

内部 domain.SnapshotView 继续承载规划/核验需要的完整结构化证据。bridge/views.go 的 SnapshotView、ResourceState、InterfaceView 只描述界面使用的字段：接口 unknownCount 替代未建模命令数组，全局 unknown、配置指纹及运行/启动比较标志不出桥。PlanView 保留目标、摘要、差异、可执行性与审阅步骤，执行租约、完整 Intent、Required 和秘密引用仅在领域计划与加密归档中。投影复制可变集合，脱敏不改变原计划及其 Digest。

Comware 在验证原始输入后规范化明确指定的描述，按需复制意图，存储与执行核验都使用同一结果；页面不编译命令。审阅 HTTP 的请求解码与有界读取集中在 cmd/review/requests.go，业务资源预算仍由 domain 强制。前端令牌缓存按请求身份失效，不重发写请求。详见 [本轮设计](50-presentation-request-consistency.md)。

## review.39 库存、开局与界面一致性

InventoryRepository 增加 Devices(cursor, limit)，bridge 固定最多 100 条；列表只读取同事务加密的 DeviceSummary。前端 useInventory 持有摘要集合与最多 16 条详情，完整刷新与并发变更合并，选择设备时定向获取详情。通用 RecordRepository 现仅 Put/Get，备份与维护保留专用事务路径。

PlanRepository.SavePlan 原子写入计划、可选秘密和引用索引，application 先完成约束校验与驱动规划。移除独立 StoreCredentials，42 个桥接方法均有前端调用；清空拒绝非空意图。接口 StructuralEditReason 替代 unknownCount，并与后端规划共享规则；页面使用现有表单禁用与提示样式，ConfigText 使用现有次级按钮重试当前页。Snapshot ResourceState 移除无消费者的 SSH 字段，内部证据不变。Windows 目录验证先于 ACL 改写，数据格式仅支持 SQLite v13 / NWBK10。详见 [当前设计](51-inventory-bootstrap-consistency.md)。
