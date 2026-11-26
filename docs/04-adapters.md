# 设备适配器、能力与命令证据契约

版本：0.2.0-review.19。Comware 识别、解析、规划和模拟验证已实现，见 [驱动代码](../internal/adapters/comware/driver.go) 与 [能力目录](../profiles/catalog.json)。下面 YAML 保留为目标契约示意；真实设备自动化写入关闭，目录中的空认证列表不会自行启用能力。独立手工终端可直接输入，由工程师核对结果。

当前 Comware /0.3.6 在适配层执行 MSR V7 普通三层接口 /1–/31、LoopBack 可 /32 的规划限制；此项不属于通用 IPv4 或静态路由规则。启动文件采集只复用独立结束标记检查，保存验证仍完整解析。主从地址参考、各版本证据和未完成项见 [本轮审阅](29-connection-collection-review.md)。

## 1. 识别对象

身份分为四层，不把品牌等同于操作系统：

| 层次 | 必要内容 |
|---|---|
| DeviceIdentity | 厂商、精确型号、机箱/序列号或其他稳定证据；缺失字段显式标注 |
| PlatformIdentity | Comware 5/7、VRP 或 RGOS 等系统系列；原始 version 输出摘要 |
| SoftwareIdentity | 原始软件串、解析后的发行线、Release、Patch、解析器版本 |
| ExecutionContext | 独立/IRF/HA、成员列表、角色/权限、接口/槽位、接入通道、语言/编码 |

IP、COM 口、系统名会变化，不能作为唯一硬件身份。无法证明 Console 与 SSH 指向同一设备时，需要建立明确关联，不能自行合并设备档案和锁。

## 2. 适配选择与未知版本

1. 真实档案默认 auto，保留手动指定系统。通过 PlatformDetector 读取版本后选择六个已注册分支；手动指定仍校验实际版本。不能单凭 `>`/`]` 认定厂商，也不根据主版本推定型号能力。
2. 自动探测先发送 `display version`，仅明确命令拒绝并回到正常提示符后改试 `show version`。超时、BootROM、首次登录改密码、未知确认提示立即停止；不进行写入、保存或自动登录。普通查询不使用备用命令。
3. 按精确型号、系统系列、固件、模式匹配 Profile；同优先级多匹配属于冲突，禁止写入。
4. 厂商版本不是 SemVer。保留原串；使用系统专用解析器，发行分支分别管理。不得以 `version >= 7` 或字符串大小比较选择写入命令。
5. 精确型号/固件/模式的操作认证优先。家族 Profile 只复用实现，不继承“已实测”标签；范围匹配必须有覆盖边界的证据。
6. 不匹配或不能解析：自动化连接可能失败，但可单独打开 [手工终端](18-manual-terminal.md)，它不依赖提示符识别或资源解析。手工接管会关闭已有自动化连接，退出后需重连重采集。自动修改、保存和重置关闭，选择型号不会提高认证等级。

当前仅自动选择系统家族，尚未实现按实机认证键选择写入 Profile。auto 保持在档案中，成功采集后的 Identity 保存版本证据，下次仍重新探测。实现与失败路径见 [本轮审阅](20-performance-discovery-review.md)。

## 3. 分项能力

每项能力的状态：`unsupported`、`documented`、`implemented`、`replay_verified`、`lab_verified`、`pilot_verified`。只有满足本版本发布门槛的 `lab_verified`/`pilot_verified` 才开放对应自动写入。认证键包含完整型号、固件、运行模式、通道和操作；CLI 相同不代表 SSH/串口交互都已认证。

能力 ID 示例：

```text
facts.read                config.running.read       config.startup.read
interface.description     interface.admin_state     interface.ipv4
vlan.ensure               vlan.delete               switchport.access
switchport.trunk           route.static.ipv4         bootstrap.ssh
config.apply              config.commit             config.persist
reset.startup             reset.factory             system.reboot
transaction.confirmed     rollback.native           rollback.compensate
```

能力除了 enabled 还应说明输入约束、查询来源、视图、授权、风险、执行语义、验证方式、恢复级别。`config.apply` 不能隐含 `config.persist`；`reset.startup` 不能隐含 `reset.factory`；协议支持 NETCONF 不意味着支持 candidate/confirmed-commit。

## 4. 配置包与代码的分工

**数据包**放型号匹配、有限状态/提示符规则、只读命令、参数化命令格式、错误标记、证据链接和能力清单。**Go 代码**放语法解析、输入约束、语义规划、复杂交互和未知结果处理。首版包随应用发布，运行中不从网站下载新命令。

不得允许数据包运行 shell、任意脚本或自定义 Go 函数。模板变量经过类型检查和设备语法约束；端口 ID 必须来自采集结果；描述/名称拒绝换行、控制字符和命令注入。IP、掩码、VLAN 范围用结构化类型处理。序列化不能改变命令顺序。

### 非执行示例

```yaml
schema_version: 1
profile_id: h3c-s5120-ei-r2220-draft
profile_version: 0.1.0
driver_api_major: 2
status: documented
match:
  vendor: h3c
  models: [S5120-28C-EI]
  os_family: comware5
  release_candidates: [R2220]
  exact_software_allowlist: []  # 空：尚无用户实际固件及实机认证
  modes: [standalone]
transports: [serial, ssh]
capabilities:
  reset.startup:
    status: documented
    enabled_for_execution: false
    evidence: [V03]
    interaction_strategy: comware_startup_reset
    requires: [config.running.read, config.startup.read]
    rollback_kind: manual_restore
certifications: []
```

正式 schema 在 P0/P1 固定。空 allowlist、无认证、证据缺失或 API 大版本不匹配时必须拒绝启用。版本号示例表示文档候选，不宣称用户设备就是 R2220。

## 5. 一条操作的完整契约

当前保存接口为 `Persist(context.Context, Session, Snapshot) (Snapshot, error)`。驱动返回已经核对身份、运行资源与主启动资源的保存后证据；应用负责持久化证据并发布最新基线，不再重新读取一次设备。返回错误时不能宣称已保存；设备保存确认后若本地归档失败，分别报告 `Persisted=confirmed` 和作业 `storage_failed`。未保留旧错误单返回接口。完整设计目标如下。

| 字段 | 含义 |
|---|---|
| operation_id / schema_version | 稳定能力 ID 与输入版本 |
| applicability | 精确设备/固件/模式/接口适用条件 |
| arguments | 类型、范围、枚举、必填、秘密引用 |
| preconditions / read_set | 必须读取的资源与完整性要求 |
| effects / write_set | 将修改的资源；可预见的派生影响 |
| commands / view_transitions | 进入/退出视图、顺序命令、期待提示和错误 |
| interaction | 有限确认步骤；指定哪个问题答什么；步数上限 |
| apply_semantics | immediate / candidate；何时真正生效 |
| verification | 重新读取的命令和语义断言 |
| persistence | 保存对象、启动主备指针、确认与核对办法 |
| recovery | native / compensating / manual / none，及前提 |
| evidence / tests | 官方版本/章节、源码参考、回放样本、实机报告 |

每条 CommandStep 都有 deadline、输出上限、敏感片段、允许的下一个状态及副作用类别。会话引擎只对与当前步骤精确匹配的提示响应，不能“遇到 Y/N 一律答 Y”。

## 6. 原文与结构化状态

- Snapshot 包含原始 running、main/backup 文件及指针、操作状态查询输出；分别标明不存在、权限不足、超时、不完整。
- 解析结果附 `coverage`、未知段、错误和每字段 provenance。`unknown`、`default`、`absent` 与值 `false/0/空列表` 必须分开。
- Intent 中省略字段代表不管理；`delete/reset-to-default` 必须显式表达。删除一个对象前检查已知引用，依赖读取不完整时拒绝自动删除。
- 日常编辑只对受支持资源生成 patch。未知配置仍在原始快照里；不做“未知段丢弃后重建整机”。
- 默认值归一化、接口别名、VLAN 列表排序只有在确认语义无关时才使用；ACL/路由策略等有序资源不能排序后比较。
- NTC/TextFSM 可借鉴“输入输出样本”的测试方法；不把一个解析成功结果当作完整设备模型，也不默认依赖 Python 包。

## 7. 新适配器接入流程

建立设备资料卡 → 获取对应官方手册和来源 → 采集脱敏 transcript → 实现身份/查询 → 校验解析 → 实现一个资源的计划/验证 → 保存单独测试 → 故障回放 → 实机测试 → 更新兼容矩阵。

重置最后单独认证。一个新 Profile 必须有反例测试：近似型号、另一补丁、未知视图、输出含提示符文本、权限不足、保存失败。文档或代码升级不能直接覆盖旧认证，版本和证据一起保留。

外部包导入留到后续：需要 schema 校验、路径穿越/资源上限检查、来源签名或审核状态、升级回退、驱动 API 约束。签名只能证明来源，不替代功能测试。
