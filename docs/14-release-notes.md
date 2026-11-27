# 发布说明

## 0.2.0-review.29 · 2026-11-28

修复配置正文随流分片误判交互、最终路由/用户/Trunk VLAN 总量未校验以及广播/回环下一跳被模拟器接受的问题。资源与地址规则集中到领域层，保持 /31、/32 和私网的合法用途。全部历史复用统一任务跟踪器；新增忘记单个 SSH 端点凭据，模拟档案单端点，导航每页 50 台。只读查询完成只刷新会话，ID 索引消除多次线性查找，任务状态最多并发 8 个请求。数据库/备份沿用 SQLite v9 / NWBK6，不增加旧版兼容层。范围、定向验证与清理记录见 [设计](41-planning-validation-history.md)和[验证](review.29-checks.md)。

## 0.2.0-review.28 · 2026-11-28

修复提示符主机名、采集切换、历史终态和手工终端重载协议；统一端点校验并补齐只读启动能力。增加领域状态联合类型、类型化作业写入、可注入宿主边界、引用索引维护预览和事务压缩复用。SQLite v9 拒绝旧库且无迁移；恢复包沿用 NWBK6 并重建索引。清理旧测试程序、数据库、日志及部分重复工具链，保留当前交付；工具链剩余目录因自动审批拒绝而保留。见 [设计](40-lifecycle-index-maintenance.md)和[定向验证](review.28-checks.md)。

## 0.2.0-review.27

修复连接弹窗目标错配、连接失败后的档案状态陈旧和导入后的统计陈旧；共用原生模态框处理键盘焦点、后台隔离与忙碌关闭。前端按 implemented / enabled 区分预览和执行；接口、VLAN、路由、导航与设备页头分离，历史改为有界单页，作业跟踪保持独立。

Comware 解析增加文本、行数、资源和累计 VLAN 展开上限；重启步骤仅在明确确认后接受预期的新主机名，随后仍核对硬件和默认态。身份排重移入带密钥摘要的唯一索引事务，同快照原文引用去重，备份复用操作内压缩器；SQLite v8 / NWBK6 不兼容旧格式。补充独立凭据脱敏样本与 CI 依赖覆盖。真实设备自动写入、保存、清空仍关闭。

详见 [设计](39-boundaries-resource-optimization.md)和[定向验证与清理](review.27-checks.md)。本轮未执行全量测试或实机认证。

## 0.2.0-review.26

快照、设备身份与作业证据在同一事务归档，失败不再生成悬空证据；中断恢复保护部分登记的观察窗口。修复 A→B→A 快速切换后的作业状态、响应丢失后提交幂等和模拟终端 UTF-8 输入/退格。

新增 SnapshotView、JobSummary 与每页 50 条的 JobEvents；快照结构和四来源分别压缩加密，Sessions 不再重复读取库存。连接操作、全局作业跟踪及共享分页独立组织，配置检查减少同时渲染的行数。SQLite v7 / NWBK5 不迁移旧格式。见 [设计](38-atomic-evidence-read-models.md)和[必要验证](review.26-checks.md)。

## 0.2.0-review.25

2026-11-27。修复计划差异泄露敏感描述、保存入口丢失保存意图、切换设备后基线未恢复、恢复作业误显示成功、Full 构建扫描本地工具链及无效备份基准夹具。前端增加组合草稿、全部历史与计划/证据导航；原文按需读取，长计划分页，串口参数与 UTF-8 限制对齐。

SQLite v6 作业事件独立追加，启动只查询未完成作业；整理不重写保留正文，NWBK4 导出使用独立只读连接。前端契约从 Go 自动生成并由 CI 检查。移除旧应用数据库兼容路径、无用包装和临时产物；旧格式不自动迁移或删除。真实自动写入认证仍为 0。见 [设计](37-contract-events-performance.md)和[必要验证](review.25-checks.md)。

## 0.2.0-review.24

2026-11-27。修复空凭据覆盖、隐藏私钥混入密码认证、新开局异步取值、关闭 CLI 仍占用连接和模拟设备改分支后重连失败。新增启动信息原文、完整串口候选、能力原因及前后端契约检查，拆分概览/能力/原文组件与离线审计模块。

记录压缩、显式保留清理、空间回收和 NWBK3 流式备份解决重复采集体积与原 64 MiB 总备份限制。SQLite v5 仅无损升级上一版 v4，更早数据库和 NWBK1/NWBK2 不导入。依赖版本未变，真实自动写入认证仍为 0。见 [设计](36-refactor-data-lifecycle.md)和[定向验证](review.24-checks.md)。

## 0.2.0-review.23

2026-11-26。两个设备对话框复用 SSH 兼容选项组件；重复指纹探测先清除候选与确认状态，失败后不能沿用旧候选。算法选择仍位于传输层，接口、存储结构和认证门槛不变。

新增公开源码清单，文档检查、Git 暂存区检查和打包共用收录规则。现场资料及生成器移出公共源码，历史截图、日志、测试数据库和旧构建包清理；保留历史验证文字摘要，截图默认进入临时测试目录。详见 [维护规范](35-project-maintenance.md)和[定向验证](review.23-checks.md)。

## 0.2.0-review.22

为旧设备提供按 SSH 端点启用的兼容选项；默认保持现代算法，指纹探测和连接共用选择，错误主机指纹仍拒绝，浏览器审阅服务仍禁止真实联网。配置档案和连接面板均可设置，产品不依赖某个单位的 IP/MAC。

详细边界见 [SSH 说明](34-ssh-legacy-compatibility.md)与[验证记录](review.22-checks.md)。

## 0.2.0-review.21

2026-11-26。新增通用“配置检查”，支持 Comware 5/7 配置导入、IPv4 子网归一化、DHCP/静态地址重叠、路由和版本差异、跨出口 NAT 回程提示及报告导出。输入修改即清除旧结果，离开页面清空输入。新增 PPPoE、DHCP 类与 V5 Snooping 命令说明，六分支共 542 项参考。

便携包：`NetWorkbench-0.2.0-review.21-windows-amd64-portable.zip`。设备自动写入认证仍为 0；本功能不提供一键网络部署。功能和边界见 [配置检查](33-config-review.md)，测试结果见 [验证记录](review.21-checks.md)。

## 0.2.0-review.20

2026-11-10。修复锐捷接口视图提示符含空格时查询/同步等待超时。Comware 规划取消整机资源复制，只保存本次变更；串口档案复用校验正则。新增六分支端口模式恢复参考，共 536 项，明确 H3C、华为和锐捷缺省模式及命令差异。见 [规划与提示符审阅](32-planning-prompt-review.md)。

便携包：`NetWorkbench-0.2.0-review.20-windows-amd64-portable.zip`。内部 API v3、SQLite v4 / NWBK2、驱动版本不变，无旧库/旧接口兼容层；依赖未改，真实设备认证仍为 0。

## 0.2.0-review.19

更新 Go 1.27.3、Wails 2.17.1、SQLite 1.62.0、SSH/串口库及 Vue/Vite；TypeScript 采用与 vue-tsc 构建通过的 6.0.3。终端输出改为有界环形缓冲，修复在途轮询丢失输入唤醒和关闭串口尺寸请求误报成功。Wails CLI/Go CI 版本从 go.mod 读取，移除重复声明。技术取舍、性能和边界见 [依赖与终端审阅](31-runtime-terminal-review.md)。

便携包：`NetWorkbench-0.2.0-review.19-windows-amd64-portable.zip`。当前 SQLite schema v4 / NWBK2、驱动 API v3；未保留旧格式兼容层。530 项参考、实机认证 0 的范围不变。

## 0.2.0-review.18

2026-11-10。修复执行中、取消及重启失败后旧快照仍成为可规划基线的问题，采集/写入前统一失效。脱敏按行扫描并复用相同运行/主备文本，合成基准耗时约下降 79%、累计分配约下降 96%。新增六分支 DHCP 客户端和 MSR V7 地址借用参考，共 530 项。见 [本轮审阅](30-baseline-redaction-review.md)。

便携包：`NetWorkbench-0.2.0-review.18-windows-amd64-portable.zip`。Comware /0.3.6、只读驱动 /0.3.0-readonly、内部 API v3、SQLite v4 / NWBK2；无旧库/旧接口兼容层，未新增运行依赖。真实设备认证仍为 0，华为/RGOS12 的新增条目仍是待核对候选。

## 0.2.0-review.17

2026-11-09。修复 SSH 已认证后通道/PTY/Shell 无界等待、共用不可读启动文件重复请求，以及 MSR V7 普通接口误放行 /32 规划。启动文件采用轻量完整性检查，48 个全 VLAN 端口合成采集耗时 2.529→1.285 ms、累计分配 6.49→3.29 MB。新增三厂商接口主从地址和删除/查询参考，共 516 项。见 [本轮审阅](29-connection-collection-review.md)。

便携包：`NetWorkbench-0.2.0-review.17-windows-amd64-portable.zip`。Comware /0.3.6，内部驱动 API v3、SQLite v4 / NWBK2；无旧库/旧接口兼容层，未新增依赖。实机与原生长时验证仍未完成。

## 0.2.0-review.16

修复重置默认状态漏判和未知端口模式下的 VLAN 删除检查。VLAN 依赖单次扫描，4093 项删除/512 端口基准中位数 278.56→4.04 ms，累计分配 69.75→4.10 MB；三类资源表每页渲染 50 项。新增 VLAN 缺省名称恢复闭环，六分支参考共 490 项；详细边界见 [本轮审阅](28-resource-reset-review.md)。

Comware 驱动 `/0.3.5`，内部驱动 API v3、SQLite v4、NWBK2 保持当前契约，无旧版本兼容层。依赖未改，真实设备认证仍为 0。便携包为 `NetWorkbench-0.2.0-review.16-windows-amd64-portable.zip`。

## 0.2.0-review.15（历史）

修复 Access VLAN 1 恢复命令、数字掩码长度解析，以及保存失败/身份变化/运行漂移的误判。保存接口返回已验证快照，由应用统一归档，少采集一次整机配置；归档失败独立呈现。4096 条路由基准约 29.13→1.565 ms；接口排序复用 Collator，VLAN 输入允许首尾空格。六分支新增 18 项恢复命令参考，共 480 项，详见 [本轮审阅](27-persistence-command-review.md)。

Comware 驱动 `/0.3.4`，内部驱动 API v3；不保留旧 Persist 接口。数据库仍为 SQLite v4，备份仍为 NWBK2，依赖未改。便携包 `NetWorkbench-0.2.0-review.15-windows-amd64-portable.zip`；真实设备认证仍为 0。

## 0.2.0-review.14（历史）

按设备索引读取历史，快照列表改用独立加密摘要；作业与快照每页 30 条，可按需加载更早记录，迟到页不会混入重新选择后的历史。修复复杂静态路由误判为空和目的前缀未掩码导致的重复规划。Comware 驱动更新为 /0.3.3，手工参考新增 17 项静态路由优先级/管理距离，共 462 项，见 [本轮审阅](26-history-route-review.md)。

**SQLite v4 不迁移旧库，请使用新空 data 目录。** NWBK2 恢复时从正文重建索引和摘要；旧目录原样保留。Jobs/Snapshots 统一返回 items/next 页结构，不保留旧接口包装。便携包为 `NetWorkbench-0.2.0-review.14-windows-amd64-portable.zip`。真实设备写入认证仍为 0，依赖未变。

## 0.2.0-review.13（历史）

历史按数据库写入序号排序，修复时钟同值/回拨导致乱序。NWBK2 保留历史时间、顺序与完成作业结果，逐条处理并原地加密，统一大小限制，恢复冲突整体回滚。旧 Terminal 查询入口更名 RunQuery，没有兼容别名。新增 25 项链路聚合参考，共 445 项，完整范围见 [本轮审阅](25-storage-backup-review.md)。

**未投产版本使用新空数据目录：SQLite v3 不升级旧库，NWBK1 不导入。** 旧数据原样保留给旧程序；当前恢复包为 NWBK2。驱动版本、设备认证和依赖未变，真实自动写入仍待认证。便携包名称为 `NetWorkbench-0.2.0-review.13-windows-amd64-portable.zip`。

## 0.2.0-review.12（历史）

2026-11-07。修复超过 10 组 VLAN 的 Comware Trunk 命令、无界/重复输入和历史时间戳排序；规划按范围压缩分批，集合运算移入专属模块。48 端口基准约 321→31 ms、43.6→23.5 MB 累计分配。六分支新增 16 项参考，共 420 项，补齐锐捷 add/only/缺省恢复边界。见 [本轮审阅](24-vlan-planning-review.md)。

便携包：`NetWorkbench-0.2.0-review.12-windows-amd64-portable.zip`。Comware /0.3.2，VRP/RGOS /0.3.0-readonly，驱动接口仍为 v2。SQLite 自动从 v1 事务升级为 v2；恢复包、密文格式和依赖不变。升级前导出加密备份，旧程序拒绝打开 v2 库；回退使用升级前数据副本。真实自动写入、保存和清空仍待精确设备认证。

## 0.2.0-review.11

2026-11-07。修复配置描述中的分页字样被删除/触发空格、关闭期间输入误报成功，以及连续缩放导致 PTY 尺寸请求乱序。读取循环复用缓冲，小分片累计分配减少约 89%；参考按分支缓存，前端使用浅层响应式引用。新增 17 项三厂商会话/诊断参考，合并 6 项重复查询描述，共 404 项。见 [本轮审阅](23-session-resource-review.md)。

便携包：`NetWorkbench-0.2.0-review.11-windows-amd64-portable.zip`。驱动版本、接口、数据库/恢复包格式及依赖未改；手工参考详细条目的 ID 保留，被替代的通用重复条目不再展示，不影响历史计划。真实自动写入、保存、清空仍待精确设备认证。清理沿用可恢复归集，旧源代码回退包与用户数据保留。

## 0.2.0-review.10

2026-11-07。修复配置结束标记和无效 VLAN 静默解析、华为格式空格破坏提示符、参考系统切换后的分类空白；优化全 VLAN Trunk 解析，去除 VRP/RGOS 原文重复存储，参考目录按需读取。三厂商手工参考增至 393 项，固定查询 72 条；明确 Comware 5/7 的接口速率参数差异和 VTY/AAA 前提。见 [本轮审阅](22-parser-command-review.md)。

便携包：`NetWorkbench-0.2.0-review.10-windows-amd64-portable.zip`。Comware 驱动 `/0.3.1`、VRP/RGOS `/0.3.0-readonly`；接口、数据库/备份格式和依赖未变。旧历史仍可读取，新采集采用单份原文，不自动压缩旧数据库。真实自动写入、保存、清空仍待精确设备认证。

## 0.2.0-review.9

日期：2026-11-07（Asia/Shanghai）。修复采集末尾身份档案写入失败却发布最新基线、同设备旧快照/旧错误覆盖新结果，以及保存与删除档案的竞争。设备租约只保留当前占用项；重复执行请求直接查询 claims 唯一索引，不扫描整个作业历史。

历史读取改为逐条解密并投影独立 SnapshotSummary，按时间索引取当前设备最近 30 条，完整配置按需读取。内部 List 接口移除，前后端同步更新，无旧 API 兼容路径。SQLite/备份格式仍为 v1；驱动与依赖未变。基准及范围见 [本轮审阅](21-history-stability-review.md)，验证见 [检查记录](review-checks.md)。

便携包：`NetWorkbench-0.2.0-review.9-windows-amd64-portable.zip`。当前未正式生产部署，实机认证和原生窗口长时验收仍待完成。

## 0.2.0-review.8

日期：2026-10-09（Asia/Shanghai）。真实档案默认自动识别，读取版本后选取 Comware 5/7、VRP 5/8、RGOS 11/12 驱动；保留手动指定并校验。未知/冲突版本停止，手工终端不自动探测，已有手动选择保持原样。

修复 Comware 查询分支混用、取消后发送、短写入、分片控制序列/提示符、可选采集故障隐藏及旧基线失效。CLI 增量处理；历史只轮询未完成作业；终端延迟加载、空闲退避、缓冲复用与大粘贴预检。六分支 68 条不同查询、163 条关联、363 项手工参考，补 Hybrid/撤销/诊断及版本默认值。详情和测量口径见 [本轮审阅](20-performance-discovery-review.md)。

便携包：`NetWorkbench-0.2.0-review.8-windows-amd64-portable.zip`。依赖及 SQLite/备份 v1 不变；新增可选 PlatformDetector，Driver 接口仍为 v2；Comware 驱动 `/0.3.0`、VRP/RGOS `/0.2.0-readonly`。运行时、型号目录和文档同步校验。自动识别不开放未经认证的实机写入；实机和原生窗口仍待验收。

## 0.2.0-review.7

日期：2026-10-08（Asia/Shanghai）。修复模拟环境缺少真实设备入口和返回导航；增加常驻环境切换、真实空状态与 SSH/Console 默认端点，保留已有连接和手工会话，重复载入演示复用档案。环境导航、首页展示和演示初始化分别封装。

六分支目录扩至 66 条不同查询、159 条关联、325 项手工参考；按华三/华为/锐捷文件组织，参考 ID 不随排序漂移。锐捷 RGOS 11.4(1)B74P22 相关语法已对照官方正文；VRP 和 RGOS 12 保留候选标识。完整功能、来源、架构及未完成项见 [本轮审阅](19-environment-command-review.md)和 [验证记录](review-checks.md)。

便携包：`NetWorkbench-0.2.0-review.7-windows-amd64-portable.zip`。依赖版本、SQLite/备份格式和驱动接口不变；精确实机认证仍为 0。环境切换不自动断开或保存设备。

## 0.2.0-review.6

日期：2026-10-08（Asia/Shanghai）。已实现基础手工终端：SSH/Console 原始交互、xterm.js 屏幕、搜索/字号/复制/粘贴审阅、全会话设备独占、关闭排空和重采集。真实手工输入已开放，自动化写入仍独立限制。

华三优先命令参考涵盖 S5120-EI R2220 和 MSR V7 R0821；固定查询 55 条不同命令/135 条分支关联，手工参考 217 项分支条目。华为/锐捷的会话与保存差异单列，精确设备认证仍为 0。采用 xterm.js 6.0.0、Fit 0.11.0、Search 0.16.0（MIT）；数据格式不变。功能与剩余项见 [本轮交付](18-manual-terminal.md)。

便携包：`NetWorkbench-0.2.0-review.6-windows-amd64-portable.zip`。目标 Windows 仍需 WebView2，USB 与原生窗口待验收。

## 0.2.0-review.5

日期：2026-10-08（Asia/Shanghai）。本轮将“终端”准确标为“设备查询”，分离查询用例、前端查询状态和工作台数据状态；修复查询失败仍可编辑旧基线、切换标签丢失占用状态、缺少最新快照无法进入查询的问题。

基础手工终端尚未实现；本版本不能像 PuTTY 一样自由输入命令修改设备。必要性、扩展边界、分阶段验收与外部终端衔接见 [终端审阅](17-terminal-review.md)和 [用户指南](13-user-guide.md)。

便携文件为 `NetWorkbench-0.2.0-review.5-windows-amd64-portable.zip`。依赖版本、内部驱动 API v2、SQLite/备份格式 v1 和 Wails 方法签名不变。前端不再硬编码旧回退版本。源码、软件验证、Windows 构建与未验收项分别列在 [验证记录](review-checks.md)，实机认证仍为 0。

## 0.2.0-review.4

拆分应用层的档案、连接、快照、计划、作业调度、普通变更和重置职责；只读 Driver 与可选 ChangePlanner、ConfigPersister、ResetDriver 分开，删除只读驱动中的写入占位方法。执行前检查所需接口，缺失时不占用计划、不发送命令；注册表在构造时复制。

修复历史快照摘要仍携带 StartupRaw 的问题，尤其避免 RGOS 启动配置原文进入未经脱敏的摘要响应。完整原文仍加密保存，通过现有脱敏详情入口查看。Go 架构检查改用语法解析，覆盖所有平台文件及生产模块；文档校正实现目录和剩余耦合。详见 [本轮审阅](16-modularity-review.md)、[验证记录](review-checks.md)。

便携文件为 `NetWorkbench-0.2.0-review.4-windows-amd64-portable.zip`。内部驱动 API 主版本改为 2，新增驱动按可选接口实现；SQLite/备份格式仍为 v1，Wails 方法与前端 DTO 不变。设备范围沿用 review.3，真实设备认证仍为 0。

## 0.2.0-review.3

新增 VRP 5/8、RGOS 11/12 只读试验适配，统一六个系统分支的查询来源；扩展 39 条不同查询和 16 个型号/系列研究候选。完善 CLI 提示符/分页/错误处理、平台选择、未解析状态显示，生成命令文档并在构建中检查漂移。架构决策、配置命令差异、认证缺口见 [多厂商审阅](15-multivendor-review.md)，测试结果见 [验证记录](review-checks.md)。

本版便携文件为 `NetWorkbench-0.2.0-review.3-windows-amd64-portable.zip`；数据格式和 WebView2 要求延续旧版。华为/锐捷只读，真实设备写入、保存、清空仍关闭。以下保留 review.2 历史记录。

## 0.2.0-review.2

日期：2026-10-07（Asia/Shanghai）。承接 review.1，不修改真实设备写入、保存、清空的禁用边界。

## 本轮交付

- 新增 `Build-Portable.cmd` 与 `scripts/build-portable.ps1`：一键验证、编译 Windows x64 程序，同时生成完整源码审阅包和绿色便携运行包。
- 便携包内 `portable.txt` 使双击 EXE 使用旁边的 `data/`，WebView2 缓存也在该目录。显式 `--data-dir` 优先；无标记的普通版本沿用 LocalAppData。
- 修复退出时只等待后台作业的问题：连接、采集、终端操作也取消并排空，之后关闭会话和数据库，防止退出后登记连接。重复关闭不重复释放会话。
- 合并重复能力判断，移除未使用的能力排序/超时函数；继续保留厂商能力声明与应用门槛的职责边界。
- 修复切换设备后延迟快照、计划、执行回执和作业轮询响应覆盖当前工作台的问题。
- 新增生命周期、便携路径和延迟界面响应回归；验证明细见 [review-checks](review-checks.md)。

## 使用和限制

解压 `build/release/NetWorkbench-0.2.0-review.2-windows-amd64-portable.zip` 到可写目录，运行 `NetWorkbench.exe`。目标电脑需要 Windows x64 和已有 WebView2 Runtime，不需要开发工具。运行包不安装程序、不写注册表启动项、不捆绑浏览器运行时；不承诺系统自身没有日志或缓存。

DPAPI 密钥绑定当前 Windows 用户，跨电脑/用户迁移请使用加密恢复包。数据格式保持 SQLite v1，不需要迁移；升级前关闭并备份旧数据。实际固件、USB 串口、完整交互终端和干净 Windows 部署仍需后续验收，不根据模拟通过计算生产完成率。
