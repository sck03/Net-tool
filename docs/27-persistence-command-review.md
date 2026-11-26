# 保存一致性、命令修正与性能审阅

> 历史记录：原始截图、日志及旧构建已于 review.23 清理。本文保留当时结果和边界，相关文件名仅表示历史材料，不作为本轮重新验证的证据。

版本：**0.2.0-review.15**；日期：2026-11-08（Asia/Shanghai）。架构见 [系统架构](03-architecture.md)，实现与实机验收分列见 [完成进度](STATUS.md)。继续使用 SQLite v4 / NWBK2，不增加旧库迁移或旧接口兼容层。

## 缺陷与最终行为

| 触发条件 | 修正后行为 | 代码 |
|---|---|---|
| 将 Access 端口从其他 VLAN 恢复到 1 | 生成 `undo port access vlan`；MSR R0821 不接受用 `port access vlan 1` 实现此转换 | comware/planner.go、simulator |
| 配置以数字掩码长度输出 | 接受 0–32 的数字或连续点分掩码；路由网络掩码化，接口保留主机位；无效掩码保留 Unknown | comware/parser.go |
| 保存应答包含 unsuccessful 或否定成功 | 独立词匹配并排除失败/否定词，不误报保存成功 | comware/driver.go |
| 保存读回发现设备身份或运行资源改变 | 停止确认，返回保存不确定，不发布旧规划基线 | comware/driver.go、application/changes.go |
| 驱动已经完成保存后整机校验 | 直接返回该快照；应用统一归档，少执行一轮版本/身份/运行/启动文件采集 | ConfigPersister、snapshots.go |
| 设备已保存，但本地归档失败 | 保留 `Persisted=confirmed`，作业报 `storage_failed`；明确归档失败并要求重采集 | application/changes.go |
| VLAN 输入两端存在空格 | 去掉首尾空格再解析；内部非法项与重复仍由原有校验拒绝 | Resources.vue |

修改前复现记录 Access 恢复、数字掩码及三处保存误判；测试覆盖正常保存、否定应答、设备身份变化、运行漂移、快照复用与归档失败、两分支模拟 VLAN 恢复闭环。Comware 驱动升至 `/0.3.4`。

## 模块与契约

`ConfigPersister.Persist` 从只返回 error 改为返回 `(Snapshot, error)`，内部驱动 API 升为 v3；不保留旧接口包装。厂商代码负责设备命令与语义校验，应用 `storeSnapshot` 负责身份关联、保护策略、数据库写入和读回，成功后才发布最新快照。传输和存储均不决定设备认证等级。保存核对比较受支持资源，不宣称全业务连通或跨管理系统锁定。

路由查找使用排序副本和二分，避免每条意图遍历全表，也不修改原观测顺序。输入去重改用 Route 结构键，移除临时前缀/下一跳拼接字符串。前端每个接口组件复用一个 Intl.Collator，保持端口自然排序，避免每次比较重新处理区域排序选项。

## 三厂商命令

新增 18 项手工参考，共 **480 项**；六分支数量依次为 Comware 5/7 **83/102**、VRP 5/8 **71/72**、RGOS 11/12 **78/74**。固定查询仍为 72 个不同命令、171 个分支关联；16 个型号候选，实机认证组合仍为 0。

| 分支 | 本轮核对与边界 |
|---|---|
| Comware 5/7 | Access、Trunk PVID、Hybrid PVID 的 undo 形式；Trunk/Hybrid 撤销不带 vlan。MSR Hybrid 初次转换继承 Access VLAN，但手册的 undo 操作明确设为 1，两者不同 |
| VRP 5/8 | Access 使用 undo port default vlan；Trunk/Hybrid 的候选撤销形式保留 vlan。精确产品、默认值及提交模式待官方正文核对 |
| RGOS 11/12 | no switchport access vlan 与 trunk/hybrid native vlan；Native VLAN 恢复和 allowed 列表恢复不同。RGOS11 正文核对，RGOS12 保留候选等级 |

本轮重新读取 H3C 两分支和 RGOS11 交换分册；华为正文请求为 403，未取得 RGOS12 精确版本正文。来源、时间、SHA-256 和核对范围见 [来源记录](research/review15-sources.json)，全部条目由代码生成 [命令参考](manual-command-reference.md)。数量增长不等于全版本支持。

## 性能证据

- 4096 条既有路由、4096 条重复添加意图：同机三次中位数 **29.13 → 1.565 ms**，累计分配 **534,744 → 524,642 B**，分配次数 **4144 → 20**；前、后。约 18.6 倍，仅代表此基准。
- 512 个端口名自然排序，每组 100 次、三组：单次中位数 **43.44 → 1.714 ms**；原始数据。Node 比较器基准，不代表原生窗口帧率。
- 普通保存路径由四轮整机采集减少到三轮：执行前、执行后、保存后。必要的持久化和读回校验保留；测试断言最后一份校验快照直接成为作业结果。

## 验证与清理

全量 Go/race、界面流程、构建、架构与文档检查见 [验证记录](review-checks.md)。已实际删除 23 个历史临时 EXE 和重复便携 ZIP，释放 321,562,729 字节（约 306.7 MiB），不再仅移动到待删目录。用户数据、源码审阅 ZIP、测试和历史审阅证据保留；清单记录删除前逐项 SHA-256。

后续仍需现场精确固件 transcript、串口/原生窗口和长期负载测试，华为/锐捷资源解析与自动写入未完成。建议审阅保存成功与归档失败的独立状态、版本命令差异，再推进对应设备认证。
