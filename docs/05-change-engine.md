# 普通配置变更执行引擎

版本：0.2.0-review.19；作业调度位于 [jobs.go](../internal/application/jobs.go)，普通执行与验证位于 [changes.go](../internal/application/changes.go)，均有模拟与故障测试；下文保留完整发布要求，实际差异见 [实现对照](11-implementation.md)。清空使用 [独立状态机](06-reset-bootstrap.md)。

## 1. 不可变计划

Intent 与 Plan 分开：Intent 表达要改什么；Plan 固定在哪台设备、基于哪份现状、使用哪个驱动/规则版本、按什么顺序改。离线可生成草案，必须连接设备补全前提才能变成可执行计划。

Plan 记录 `planID`、设备身份、软件与模式、snapshotID、read/write set、规范化资源指纹、原始快照指纹、driver/profile/parser 版本、顺序步骤、验证断言、保存选择、风险和恢复策略。字段差异与原生命令均可预览。

审核后将 canonical serialization 的摘要作为 reviewedDigest。包含秘密的命令使用 SecretRef 和秘密版本号，展示脱敏占位；摘要绑定引用及版本，不使用低熵密码裸哈希。秘密更改、规则升级、参数变化、手工终端接管、重新识别和现状漂移均使计划失效。

## 2. 状态机

```mermaid
stateDiagram-v2
    [*] --> Draft
    Draft --> Planned: 采集完整且前提满足
    Planned --> Reviewed: 确认不可变计划
    Reviewed --> Preflight: 获取设备独占租约
    Preflight --> Stale: 身份/固件/依赖状态变化
    Stale --> Draft: 重新采集规划
    Preflight --> Applying: 前快照已持久化
    Applying --> Committing: 设备要求候选提交
    Applying --> Verifying: 即时生效
    Committing --> Verifying
    Verifying --> Verified: 配置断言通过
    Verified --> Persisting: 选择保存
    Verified --> AppliedUnsaved: 暂不保存
    Persisting --> Persisted: 保存核对通过
    Persisting --> SaveUncertain: 失败或无法核对
    Applying --> Interrupted: 部分执行/超时/取消/断线
    Committing --> Interrupted: 结果无法确认
    Verifying --> VerificationFailed: 断言不满足或采集失败
    Interrupted --> Reconcile: 重连后重新读取
    Reconcile --> Draft: 重新规划余下工作
    VerificationFailed --> Draft: 核对现状后重新规划
    Persisted --> [*]
    AppliedUnsaved --> [*]
    SaveUncertain --> [*]
```

状态图简化了每步的失败边；所有阶段统一产出 typed error 和副作用结果。校验失败时不执行下一阶段；验证未通过时不自动保存。应用前失败为 `not_started`；应用中失败可能为 `partial/unknown`，不能标成“未修改”。

## 3. 实际执行规则

1. **锁与新鲜度**：一个物理/逻辑设备同一时刻只允许一个写任务；Console 和 SSH 共用锁。加锁后重读 read set；未支持细粒度稳定归一化时比较完整配置，宁可要求重算，不忽略未知变化。
2. **一致性界限**：本地锁不能阻止其他工程师或网管系统修改。原生配置锁仅在已认证能力下使用；否则记录外部并发风险、执行前后比较，检测漂移就停止。没有跨设备原子性。
3. **前置留存**：普通现网写入前，必须持久化完整 running 快照和可获取的启动状态。读取权限不足、不完整、备份加密失败或磁盘满阻止写入。设备确实没有启动文件与备份失败不同；新开局默认状态须有验证证据。
4. **依赖顺序**：如创建 VLAN → 变更端口；删除时先核对引用。按同一会话顺序发送，不能并发写同一设备，也不能把长脚本一次性粘贴。
5. **完成判定**：结合当前视图、命令回显、完整提示符行、错误模式和查询断言。分页处理有上限，ANSI/退格/分片 UTF-8/CRLF 归一化必须可测试。固定 sleep 不作为完成条件。
6. **确认提示**：只对预览计划中声明的当前步骤答复；遇到未知 prompt、改密码或权限交互，转入“需要处理”。不照搬上游驱动自动响应安全配置提示的全部行为。
7. **验证**：读取新的实际状态，比较资源语义；Ping/SSH 可作为管理可达性测试，但不能证明业务全通。候选配置设备先检查提交结果，再验证运行态。
8. **保存**：单独执行保存策略；核对保存应答、启动文件/指针和可验证的已保存资源。不能用 running == startup 全文本相等作唯一标准，因为时间戳、缺省项、加密密文可能不同。无法证明已保存时显示未知。

当前实现额外核对保存后身份和运行资源是否仍与验证基线一致，拒绝 `unsuccessful` 或含失败/否定词的应答。保存前清空规划基线；保存策略返回已校验快照，应用统一归档。归档失败显示本地存储失败，但不抹掉已确认的设备保存结果；重采集后才能再次规划。资源语义比较仍只覆盖已解析字段，不是并发设备配置锁或业务连通性证明。

review.18 进一步统一基线失效：内部采集开始、普通变更/清空开始、重启前均撤销 latestSnapshotId。取消或命令异常后保留历史证据但不允许旧 preflight/cleared 快照继续规划；重新采集成功后恢复。当前基线表示最新持久观测，配置意图验证失败仍单独体现在 Job 中。

存在其他未保存运行配置时，保存整个 running 会同时持久化那些改动。UI 必须在计划中展示 running 与 startup 的额外差异；不能只显示本次 patch 而隐瞒保存范围。

## 4. 幂等、取消与恢复

- 幂等针对受支持资源：在相同观测状态上重复同一个 Intent，应得到零配置步骤。CLI 操作本身并不一定可安全重试。
- 调用 ExecutePlan 使用幂等请求 ID；UI 双击/重连不能创建第二个写作业。拒绝再次执行已消费计划，重新工作必须重新规划。
- 下发前写入 `step_started` 检查点，再发送命令，观察并写 `step_observed`。应用崩溃可能发生在设备已执行而本地未记账之间；不宣称 exactly-once。
- 只读步骤允许受限重试；写入、commit、save、reboot 默认不盲重试，先查询状态。超时是“尚未证实完成”，不是已取消设备操作。
- 取消表示停止调度后续步骤；已发出的命令可能继续生效。尽量在命令边界退出；强制关闭后标注结果未知，不发送通用 Ctrl-C 作为回滚。
- 应用重启后加载未完作业，进入恢复检查，不从最后序号继续发送。重新核对身份、模式、规则与现状后生成新的计划。

## 5. 错误与结果契约

错误分类：`TransportUnavailable`、`AuthenticationFailed`、`HostKeyMismatch`、`UnsupportedCapability`、`AmbiguousProfile`、`IncompleteSnapshot`、`StalePlan`、`PrivilegeDenied`、`CommandRejected`、`UnexpectedPrompt`、`DeadlineExceeded`、`VerificationFailed`、`PersistenceFailed`、`StorageFailed`。

每个结果包含：阶段、步骤、已观察输出（脱敏）、副作用 `none/confirmed/possible`、是否可重试、必须补读的资源和下一步。网络断线不能被包装成不含上下文的“执行失败”。

展示三个正交状态：

| 维度 | 示例 |
|---|---|
| 配置生效 | 未执行 / 部分执行 / 已应用 / 未知 |
| 验证 | 未验证 / 配置通过 / 业务探测通过 / 失败 / 不完整 |
| 持久化 | 未请求 / 已确认 / 失败 / 未知 |

## 6. 回滚边界

原生回滚必须是设备/固件已认证能力。支持 candidate discard 或 confirmed commit 的设备有自己的策略和定时器，不能用于即时 CLI 设备。通用补偿必须重新检查现状，生成逆向资源计划并重新预览；并非给每行加 `undo/no`。

第一版以“停止、记录、重读、生成补偿计划或提供 Console 恢复步骤”为主。没有可信前态、涉及管理链路、隐藏默认值或副作用未知时，转为人工恢复。即使恢复成功，前次失败记录也不抹除。

## 7. 将来的批量变更

复用单设备引擎，逐设备生成和审核计划；小批 canary 后有限并发；失败阈值触发停止未开始作业。已经完成的设备不自动反向修改。重置不进入普通批量队列。首版先完成单台闭环。
