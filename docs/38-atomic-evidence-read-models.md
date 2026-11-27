# 原子证据、分页读模型与前端生命周期

日期：2026-11-27（Asia/Shanghai）；版本：0.2.0-review.26。

本文保留 review.26 的历史设计记录。当前格式、来源去重、身份索引及分页行为以 [review.27](39-boundaries-resource-optimization.md) 为准。

## 证据生命周期

application 完成硬件身份、平台和保护接口检查后，通过 ports.Repository.ArchiveSnapshot 提交观察。storage 在同一事务写入四份 source、结构化 snapshot、device 和可选 job；读回校验结构身份与指纹，提交成功后才更新调用方证据列表、释放已持久事件并发布规划基线。任何写入失败均回滚；保存已确认但归档失败仍显示 storage_failed，失败快照不成为证据链接。

重启后的 recovery_required 作业及未完成作业同时按显式引用和执行时间窗口保护快照，窗口规则适用于部分证据已登记的情况。已完成的原子归档依赖明确引用，避免每次整理对全部完成作业扫描快照。删除快照在同一事务删除来源；消费索引与历史作业继续保留，禁止自动重放。

## 读模型与存储

- SQLite user_version=7，备份 NWBK5。旧数据库和 NWBK1–4 被拒绝，不包含迁移层，也不自动删除用户数据。
- snapshot 保存 SnapshotView，四个 source 分别保存 running/startup/main/backup 原文，ID 从快照 ID 和来源确定；均压缩后 AES-GCM 加密。每条明文仍限 16 MiB。备份流式导出，导入检查来源归属及每快照四个来源齐全，原有事件顺序和认证结束帧检查保持。
- Connect/Collect/Snapshot 返回 SnapshotView，无 raw/startupRaw 等空占位字段。SnapshotSource 只读取指定记录，在桥接出口脱敏；后端规划/校验需要完整快照时在一致读事务中组装。
- Execute/Jobs/JobStatus 返回 JobSummary，不含事件正文。JobEvents(id, after) 返回 items/next/total，最多 50 条；按序号生成 ID 后通过索引查询，避免 OFFSET 扫描与全流解密。最终存储失败时合并内存事件尾部，仍保持序号连续。
- 单写连接保持串行，独立 WAL 只读池上限 2，支持备份与界面读取并行。Sessions 从活动会话/手工租约生成，未出现的设备视为断开，前端库存只读取一次。

## 前端职责

useWorkspace 管选择及展示读模型；useJobTracker 以作业 ID 管理执行状态，独立于设备选择代次，逐个处理 Promise.allSettled 结果。终态摘要缓存最多 100 项，防止较慢的历史响应让作业重新显示执行中；完成后的历史/基线刷新失败可重试。无活动作业及待刷新结果时停止轮询，卸载后释放定时器。

useConnections 管连接、断连、手工终端和重新采集转换；App 负责导航和组件组装。usePlanReview 对同一计划和保存选项保留 requestID，未知结果重试由后端返回原作业；提交中冻结参数并阻止重入。不会自动重新生成计划或放松消费检查。

JobDetails 仅保留当前页事件，对当前页追加部分按序号增量读取；页切换和作业切换丢弃迟到响应。配置检查地址与发现每页 50 行，导出仍含完整报告。ResourcePager 移至 shared，沿用原有色彩、布局、标签和表单样式。

模拟终端使用缓冲 UTF-8 rune 解码以容纳分片字节，按字节数限制 4096 字节输入；退格删除完整字符并重绘当前行。真实终端继续传送用户输入字节流。

实际验证和性能数字见 [review.26 验证记录](review.26-checks.md)。
