# 实现与需求对照

版本：0.2.0-review.39。本文描述实际源码；设计中尚未落实的内容以本表和 [STATUS](STATUS.md)为准。库存分页、原子开局和界面适配见 [本轮设计](51-inventory-bootstrap-consistency.md)，扩展约束见 [维护规范](35-project-maintenance.md)。

## 需求到代码

| 需求 | 实现 | 验证 / 边界 |
|---|---|---|
| FR-01 档案/端点 | [inventory.go](../internal/application/inventory.go)、[DeviceDialog](../frontend/src/features/inventory/DeviceDialog.vue)、[useInventory](../frontend/src/features/inventory/useInventory.ts) | 加密摘要每页 100 条、详情按需且缓存最多 16 项；多端点、分组、保护接口、稳定创建标识、原子删除、规范化端点事务索引、并发结果合并 |
| FR-02 Console | [transport.go](../internal/transport/transport.go) | COM 枚举、波特率、数据位、校验、停止位；仅无流控，需已登录用户视图；硬件未测 |
| FR-03 SSH | 同上、[ConnectDialog](../frontend/src/features/inventory/ConnectDialog.vue) | 密码/私钥、候选指纹与显式信任、严格校验；按端点显式启用旧设备算法；弹窗目标固定、保存状态与连接结果分开刷新 |
| FR-04 识别/能力 | [discovery](../internal/adapters/discovery/detector.go)、[版本签名](../internal/adapters/commands/identify.go)、各驱动、[catalog](../profiles/catalog.json) | 自动读取版本并选择六分支，手动指定仍校验；Comware 解析两款目标型号/序列号/模式，其他硬件字段待完善；实机写入无认证则关闭 |
| FR-05 读取/备份 | [snapshots.go](../internal/application/snapshots.go)、Driver.Collect、[store.go](../internal/storage/store.go) | running、next main/backup 文件、缺失/失败分开；结束标记、加密读回、原文保留；历史摘要剔除全部配置原文 |
| FR-06 接口/VLAN | [planner.go](../internal/adapters/comware/planner.go)、[VLAN 依赖](../internal/adapters/comware/vlan_dependencies.go)、[Resources](../frontend/src/features/config/Resources.vue) | 描述/启停、VLAN 增删命名及默认名恢复、Access/Trunk 显式增删；最终接口依赖单次检查；每条最多 10 组范围，表格每页 50 项 |
| FR-07 IPv4/路由 | 同上 | 点分掩码/数字长度解析；路由前缀归一化、排序副本二分查找；已存在三层接口和简单路由，不推断 SVI/VRF 能力 |
| FR-08 预览/漂移 | [plans.go](../internal/domain/plans.go)、Service.CreatePlan、[PlanDrawer](../frontend/src/features/plans/PlanDrawer.vue) | 绑定身份/快照/会话/驱动/秘密引用；摘要与执行前指纹比较；实现支持和执行许可独立 |
| FR-09 执行/验证/保存 | [jobs.go](../internal/application/jobs.go)、[changes.go](../internal/application/changes.go)、[快照归档](../internal/application/snapshots.go) | 保存应答/身份/运行及启动资源校验；复用验证快照，归档失败与设备保存状态分别呈现；防重、取消、未知不重放 |
| FR-10 新开局 | [BootstrapPanel](../frontend/src/features/bootstrap/BootstrapPanel.vue)、verifyManagement | 名称、已有管理接口、默认路由、SSH 账户、新会话身份验证后保存；实机密钥/AAA/ACL 待完善认证 |
| FR-11 清空重开局 | ResetDriver、[reset.go](../internal/application/reset.go) | 独立计划，主备清除后核对，不保存旧 running；默认态拒绝 Hybrid/未知模式及 VLAN 名称/列表非默认值；现场默认基线和串口重枚举未完成 |
| FR-12 历史/恢复 | [HistoryBrowser](../frontend/src/features/history/HistoryBrowser.vue)、[数据操作](../frontend/src/features/settings/useStorageActions.ts)、[历史存储](../internal/storage/history.go)、[备份模块](../internal/storage/backup.go) | SQLite v13 来源去重/身份与端点唯一索引/事件追加；历史每页 30 条、事件每页 50 条且同页读取去重；NWBK10 保持顺序/时间/完成结果，导入跨页面同步，只使用当前格式，不自动续发 |
| FR-13a 查询 | [TerminalPanel](../frontend/src/features/terminal/TerminalPanel.vue)、[查询状态](../frontend/src/features/terminal/useDeviceQueries.ts)、[queries.go](../internal/application/queries.go) | 固定只读查询、脱敏纯文本、互斥、失败失效、跨标签/设备隔离；可选择文本复制 |
| FR-13b 手工终端 | [ManualTerminal](../frontend/src/features/terminal/ManualTerminal.vue)、[用例](../internal/application/terminal.go)、[字节会话](../internal/session/terminal/session.go) | 自由输入、交互登录、ANSI/VT、尺寸/搜索/复制/粘贴、独占、背压/顺序/取消；实机与原生窗口待验收 |

## 实际模块边界

| 模块 | 职责 |
|---|---|
| domain / ports | 纯数据、约束、摘要；Session / Connector / Driver、可选 ChangePlanner / ConfigPersister / ResetDriver、Repository / Secrets |
| application | 档案、身份关联、连接租约、采集、计划、作业；只依赖领域和端口 |
| adapters/comware | 厂商识别、解析、局部规划、保存与重置策略 |
| adapters/commands | 六分支显式查询组；按厂商维护手工参考、版本范围和依据，稳定 ID；前端和文档共同来源 |
| adapters/discovery | 只读版本探测和失败边界；只返回已注册分支，不解析或写入资源 |
| adapters/readonly | VRP/RGOS 版本确认和单份原文采集；Unknown 标记资源未解析，拒绝全部配置写入、保存、清空 |
| adapters/simulator | 独立持久模拟设备，解释正式命令并生成查询输出；不建立网络连接 |
| session/cli | 流处理、提示符、独立行分页、交互、超时；配置中的分页字样保留，队列复制实际分片长度 |
| transport | SSH 与串口；不包含厂商命令 |
| storage / vault | 加密事务、恢复包、Windows DPAPI、实例锁 |
| bridge | 用例与脱敏 DTO；导入导出路径由原生文件对话框选择 |
| bootstrap | 依赖组装；Wails 主入口与仅模拟回环审阅入口 |
| frontend/src/features | 库存、资源、计划、开局、历史、终端、设置切片；终端传输统一协调输入、游标及串行尺寸请求 |
| frontend/src/features/workspace | 环境导航与首页独立于设备/会话/快照读模型；历史轮询、过期状态、迟到响应隔离；App 仍协调布局和表单动作 |

## 相比原规划的调整

review.20 的交付见 [规划与提示符](32-planning-prompt-review.md)：Comware 只记录局部资源变更，VLAN 删除结合未修改接口检查；锐捷接口视图支持空格分隔编号，保留完整提示符/主机名检查。新增六项模式恢复参考并修订版本边界。现有领域、存储和驱动契约无兼容包装。

review.19 的交付见 [依赖与终端](31-runtime-terminal-review.md)：更新 Go/Wails/SQLite/传输与前端工具链；终端环形缓冲、输入唤醒代次、串口尺寸关闭状态修复；构建版本改为单一来源。前轮 [状态与脱敏](30-baseline-redaction-review.md)继续有效。没有增加领域、存储或桥接兼容层，动态/借用地址结构化编辑和华为/锐捷自动写入仍未实现。

1. **加密对象直接存储于 SQLite BLOB**，替代外部对象文件。每记录随机 nonce、AES-GCM，认证数据绑定类型/ID/格式；减少跨文件一致性问题。大对象存储可后续通过 Repository 替换。
2. **按需轮询持久作业状态**替代首版事件推送。所有未完成作业每 1.2 秒读取 JobStatus 摘要，切换设备不中断；完成后刷新历史，展开详情才读取事件。每步骤保留递增序号及持久化检查点。
3. **一个 Comware 家族包**通过明确版本分支处理差异；VRP/RGOS 共用独立只读采集骨架，未来按实际能力引入专用解析与规划。上述资源与写入行仅描述 Comware 范围，不能外推到新平台，详见 [多厂商审阅](15-multivendor-review.md)。
4. **实机自动化写入在代码层关闭**。目录保存空认证列表，修改 JSON 不会解锁。独立手工终端可输入配置命令，由工程师核对；它不提高驱动认证等级。
5. **现场串口重枚举、流控、ACL/NTP/DNS 的结构化编辑、自动 SVI 创建、启动软件预检**未完成。基础交互终端已交付，但其命令参考不等于自动化执行器，更不等于设备认证。
6. **恢复仅导入空数据库**，不静默覆盖既有档案和计划。备份逐记录流式处理、文件上限 64 GiB、固定 KDF 参数；已有显式保留策略和空间整理，增量合并、密钥轮换和自动调度后续扩展。

自动化贯穿实际解析器、规划器、作业引擎、SQLite 和界面，并以本地 SSH 服务验证握手。它证明软件不变量，不证明型号/固件接受命令。剩余门槛见 [兼容矩阵](08-compatibility.md)、[验证记录](review-checks.md)。

review.4 修正见 [驱动接口回归](../internal/application/driver_support_test.go)、[历史摘要回归](../internal/application/service_test.go)与 [模块依赖守护](../internal/architecture/dependencies_test.go)。[关闭生命周期回归](../internal/application/lifecycle_test.go)、[便携目录](../internal/bootstrap/portable.go)和 [界面回归](../frontend/tests/workflows.spec.ts)继续保障已有行为。发布脚本入口和交付差异见 [发布说明](14-release-notes.md)。

review.28 补充：采集及作业完成同步见 useWorkspace/useJobTracker；手工会话 Attach 代次保护与自动释放见 application/terminal.go；维护预览、引用索引和事务压缩见 storage/maintenance.go、references.go。作业保存使用类型化 SaveJob；NativeHost 可替换桌面对话框和系统 I/O。详情见 [前轮设计](40-lifecycle-index-maintenance.md)。

review.29 补充：`domain/limits.go` / `ipv4.go` 统一资源和地址约束，`comware/budgets.go` 计入未修改接口的 VLAN，路由与用户按最终总量检查；`cli/session.go` 区分配置文本行与交互提示。`features/history/useJobTracker.ts` 同时服务工作台与全局历史，导航每页 50 台；`application/inventory.go` / ConnectDialog 提供忘记单个端点凭据。后端保留权威校验，前端 `shared/validation.ts` 提供相同语义的快速反馈。
