# 0.2.0-review.3 多厂商适配审阅说明

日期：2026-10-07（Asia/Shanghai）。本轮扩展查询与原文采集，不把软件回放升级为设备认证。

本文记录 review.3 的历史交付。review.4 已拆分 Driver 的可选写入接口，以下“后续拆分”决策已被 [模块化审阅](16-modularity-review.md)更新；型号、查询和实机认证范围延续本文。

## 可审阅结果

| 项目 | 本轮结果 | 边界 |
|---|---|---|
| 系统分支 | Comware 5/7、VRP 5/8、RGOS 11/12，共 6 个 | VRP/RGOS 为只读试验适配；未知或不匹配版本拒绝采集 |
| 命令目录 | 39 条不同查询，114 条分支关联 | [自动生成清单](command-catalog.md)；固定无参数白名单，新增命令尚未全部核对厂商正文 |
| 型号研究 | 16 个型号/系列候选，含三厂商交换机与路由器 | [源目录](../profiles/catalog.json)；区分部分手册、仅元数据、资料待补，不用于运行时匹配 |
| 采集 | 新增系统的版本、运行原文、启动信息 | 不解析资源、不推断序列号/型号/运行模式，Complete=false；不能用来恢复或清空 |
| 模拟 | 四个新分支只读合成场景 | 标注 SIM/SYNTHETIC，与 Comware 持久变更模拟器分开 |
| 界面 | 平台及命令从后端获取；只读平台隐藏变更入口 | 资源显示“尚未解析”，不误显示已证实的零接口/零 VLAN |
| CLI | VRP 标记提示符、RGOS 提示符、分页与拒绝文本 | 配置需要 return/end 结束行；仍需固件 transcript 验证 |

## 模块和维护决策

- [commands](../internal/adapters/commands/catalog.go)集中维护系统元数据和查询白名单；返回独立切片，调用方不能修改运行时规则。前端不保留另一份命令字符串。
- [readonly](../internal/adapters/readonly/driver.go)负责原文采集和明确拒绝未实现操作，不复用 Comware 解析器猜测 VRP/RGOS。后续专用解析器可逐项替换，不改变用例接口。
- 领域仅校验系统标识格式；平台可用性由应用层注入的 Driver 注册表判断，新增平台无需修改领域分支。
- 会话能力来自当前采集身份；无序列号时仍可显示只读能力，不伪造硬件信息。
- 生成器从运行时注册表导出文档，构建时检查漂移；型号候选 JSON 不参与授权，编辑它不会开启写入。
- Driver 仍同时包含读取和变更方法，这是后续拆分点。第二个可写家族具备真实解析/验证后，再将 Collector、Planner、Persister、Resetter 拆为按能力组合的端口，避免现在建立空抽象。

## 配置命令差异登记（仅研究，不执行）

下表是后续核对索引，除既有 Comware 实现外不构成可用计划模板。占位参数需要按精确型号/软件核对视图、权限、范围、默认行为和确认提示，不能整行粘贴到设备。

| 操作 | H3C Comware 候选 | 华为 VRP 候选 | 锐捷 RGOS 候选 |
|---|---|---|---|
| 配置视图 | `system-view` | `system-view`；候选配置/commit 需按产品核对 | `configure terminal` |
| 系统名 | `sysname <name>` | `sysname <name>` | `hostname <name>` |
| VLAN | `vlan <id>` / `undo vlan <id>` | `vlan <id>` / `undo vlan <id>` | `vlan <id>` / `no vlan <id>` |
| Access VLAN | `port access vlan <id>` | `port default vlan <id>` | `switchport access vlan <id>` |
| Trunk VLAN | `port trunk permit vlan <list>` | `port trunk allow-pass vlan <list>` | `switchport trunk allowed vlan <list>`；覆盖/add/remove 分开建模 |
| 接口启停 | `shutdown` / `undo shutdown` | `shutdown` / `undo shutdown` | `shutdown` / `no shutdown` |
| IPv4 地址 | `ip address <ip> <mask>` | 同名但二三层约束需核对 | 同名但二三层约束需核对 |
| 静态路由 | `ip route-static <network> <mask> <next-hop>` | 同名不代表 VRF、优先级参数相同 | `ip route <network> <mask> <next-hop>` |
| 生效与保存 | 模拟 `save force` 并读回 | 适用分支 `commit` 与 `save` 分开 | `write` / `copy running-config startup-config` 待核对，不自动尝试 |
| 清空与重启 | main/backup 分别清除，重启拒绝保存旧配置 | `reset saved-configuration` / `reboot` 仅研究 | `erase startup-config` / `reload` 仅研究 |

Comware 5/7 的 local-user、角色权限、启动配置、接口能力需保留版本差异。VRP 不按“8 一律 commit、5 一律即时”推断；RGOS 11/12 不共用未经核对的配置写入模板。RGOS 12 暂无型号归属，避免用主版本反推型号。

## 后续验收顺序

1. 优先补两台既定 H3C 设备的完整 version/patch、硬件/模式与运行/启动配置脱敏 transcript。
2. 华为和锐捷各选一台实际目标设备，补官方分册、精确型号后缀及固件；其他系列保留候选状态。
3. 引入版本专属身份/资源解析器，覆盖未知行、截断、拒绝、分页、权限不足，再开放字段级预览。
4. 实验设备分别验证应用、读回、保存、失败恢复；保存与清空独立认证。
5. 验证 Windows 原生窗口、USB Console、断线重连和便携升级，再决定生产发布范围。

本轮没有实机连接、官方文档新增正文核验或全型号全版本认证。现有 [来源](references.md)保持原证据等级。完整状态见 [进度台账](STATUS.md)，测试见 [验证记录](review-checks.md)。
