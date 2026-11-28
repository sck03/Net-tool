# 连接接管、配置一致性与读取开销

版本：0.2.0-review.35；日期：2026-11-28（Asia/Shanghai）。沿用模块化单体、端口/适配器和现有前端设计，验证范围见 [定向记录](review.35-checks.md)。

## SSH 手工接管

OpenTerminal 接受可空 SSHConnectionSettings，包含指纹、算法开关及是否保存本次凭据。前端仍提交独立 Credentials，不通过 Disconnect/SaveConnection/OpenTerminal 三次调用拼接接管。接口修改后生成 TypeScript 契约，方法总数仍为 43，不保留旧签名。

应用层按 inventory → device 顺序取得操作门，先预留终端容量、解析凭据，调用可选 ConnectionValidator 检查本地传输参数，再以现有原子事务保存连接设置和凭据。校验失败、容量不足、私钥无效或设置保存失败均保留原自动连接。校验与保存成功后才接管并建立新流；网络握手仍可能失败，此时不自动恢复或重放命令。已保存设置通过原有 settled 回读与界面同步。

ConnectionValidator 属于 ports，SSH 密钥解析留在 transport，bootstrap 负责转发并限制审阅模式；application 不导入具体传输实现。库存设置复用 storeSSHConnection，避免两套凭据事务。

## 配置模型

Comware 适配层共享 SwitchportMode 与 ValidateInterfaceIPv4。模拟 Access/Trunk 转换以 VLAN 1 为新模式初始值，清除旧模式中不会写入配置文本的字段；重复当前模式不重置字段。规划器使用转换后的状态计算后续显式 VLAN 意图，前端切换模式展示相同初值，并明确提交目标值。此规则用于当前受支持模型，不增加真实设备认证。

模拟器对二层接口的 IPv4 命令明确拒绝；Comware7 非 LoopBack 的 /32 限制与规划器共用。拒绝前不修改状态或写库。保存、重启、重新采集之后的状态保持一致。

保存指纹在副本上按前缀和下一跳排序静态路由，忽略已建模路由集合的排列差异；仍检查实际路由内容、设备身份、运行状态和未知配置，不改写原快照。

## 读取与资源

- settings/useStorageActions 共享一个统计在途请求，成功结果缓存 30 秒；导入/整理完成或结果不确定时使缓存失效。在途旧结果不发布，结束后串行读取新结果，不并发堆积统计请求。请求标记在 Promise 完成前同步释放，避免完成微任务与强制失效交错时漏掉刷新。
- StorageStats 使用一次分组聚合计算记录数和字节数。context 经 bridge/application/ports 传到 SQLite；界面统计最长 15 秒，维护内部沿用维护期限。
- SessionState.Closed 要求不等待执行或 I/O。模拟会话使用原子关闭标记，会话列表只在锁内复制有效租约，排序与能力计算移到锁外。配置写入、尾部回收和会话独占规则不变。

## 维护与清理

未引入运行依赖、旧应用兼容或数据库迁移。当前格式仍是 SQLite v11 / NWBK8。保留测试源码与简洁验证记录；已确认的旧包、测试库、截图、日志及开发缓存在当前便携交付验证后清理。用户设备数据和来源不明的 data 目录不作为测试缓存处理。
