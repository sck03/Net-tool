# 程序与文档验证记录

当前版本 0.2.0-review.36 的结果见 [本轮全量验证](review.36-checks.md)。下文为 review.20 及更早版本的历史结果，其中格式编号和“本轮”均属于当时语境。

> 历史记录：原始截图、日志及旧构建已于 review.23 清理。本文保留当时结果和边界，相关文件名仅表示历史材料，不作为本轮重新验证的证据。

历史日期：2026-11-10（Asia/Shanghai）；当时版本：0.2.0-review.20。

## review.20 验证

| 检查 | 结果与证据 |
|---|---|
| 后端无缓存 | 266 条含子测试 pass 记录、0 失败；JSONL、汇总 |
| 并发 | 全量 go test -race -count=1 ./... 通过；日志 |
| 缺陷复现 | 锐捷带空格接口视图修复前超时；前测、定向回归；最终全量测试覆盖三厂商提示符、分片及主机名约束 |
| 规划性能 | 48 接口/4094 VLAN 单接口描述修改：535.612→2.932 µs、449,004→2,313 B；三次中位数，仅规划微基准；前、后 |
| 命令 | 六分支 536 项，固定查询仍为 72 条/171 关联；H3C 两版/RGOS11 模式恢复与提示符正文核对；[来源](research/review20-sources.json) |
| Windows 构建 | 格式/类型、Vite、Go test/vet/mod verify、架构/命令目录/文档检查、Wails/review EXE 通过；日志 |
| 界面与实际版本 | 最终 EXE 上 28 条 Playwright 流程通过；实读 review.20 和 536 项参考，二进制摘要已保存；界面、版本 |
| 清理 | 删除 4,994,881 B 生成绑定、报告/字节码和本轮模拟测试库；旧程序核对 review.19 回退包后替换；29,885,103 B review.18 ZIP 移至 pending-delete（未释放）；逐项清单 |

本轮没有依赖变更，未重新扫描漏洞。未进行原生窗口、USB、精确固件或长期内存验收，真实设备认证为 0。当前采用 SQLite v4 / NWBK2 / API v3，无旧格式兼容层。[本轮审阅](32-planning-prompt-review.md)说明设计、性能口径和剩余条件。

## review.19 验证

| 检查 | 结果与证据 |
|---|---|
| Go / 并发 | 全量测试、vet、mod verify 和架构检查通过；最终依赖全量 race 通过；构建日志、race |
| 依赖安全 | 生产 desktop/production 标签下 govulncheck 调用/导入包 0 漏洞，未使用的 openpgp 仍有模块层提示；npm audit 0 漏洞；Go、npm |
| 缺陷复现 | 串口关闭/取消的尺寸请求修复前失败；前测；环形跨边界/扩容/重放/排空、关闭与背压回归通过 |
| 性能 | Go 1.27.3 同工具链饱和队列三次中位数 67.587→13.289 µs；64 KiB / 2 次分配基本不变；前、后 |
| 核心与技术 | Go/Wails/SQLite/SSH/串口/Vue/Vite 更新；Wails 3.1 稳定版和 TS7/vuetsc 不兼容边界有记录；上游 |
| 运行版本 | 最终审阅 EXE 实读 review.19、六分支共 530 条；版本与二进制摘要 |
| 界面 | Playwright 1.65.0 / Chromium 158，28 条流程全部通过；包含在途空闲读取的输入唤醒回归；日志 |
| 清理 | 删除 678,908 B 可重建绑定/报告/临时副本；旧 29,612,032 B EXE 替换为已测新版本；review.17 ZIP 归集，review.18 回退包及数据保留；清单 |

本轮未测试真实硬件、原生窗口和长期内存。依赖更新后 EXE 比前版增加约 1.52 MiB，不将清除重复产物称作程序本体缩小，见 [本轮审阅](31-runtime-terminal-review.md)。

## review.18 验证

| 检查 | 结果与证据 |
|---|---|
| Go 无缓存 | 125 个 Test 顶层测试、1 个 Fuzz 种子目标，含子项共 243 条 pass 事件，0 失败；JSONL、汇总 |
| 并发与模糊 | 全量 race 通过；最终 10 秒模糊运行 13,890 次、0 失败；race、fuzz |
| 缺陷复现 | 写失败、重启超时、执行中和取消后基线泄漏均有修改前失败；回归验证修复与主动重采集恢复 |
| 界面 | 27 条 Playwright 流程通过；新增刷新界面后故障基线仍不可规划的用例；日志 |
| 性能 | 相同 running/main/backup 合成配置，三次中位数 146.094→31.239 ms，5,715,148→239,649 B，208→1 次分配；前、后 |
| 命令 | 六分支 530 项；H3C DHCP/地址借用、RGOS11 DHCP 正文核对；VRP/RGOS12 候选；[来源](research/review18-sources.json) |
| Windows 构建 | 格式、类型、Vite、mod/test/vet、架构/目录/文档、Wails/review EXE 全通过；日志 |
| 最终运行 | EXE 实读 review.18、六分支目录共 530 项，附文件 SHA-256；记录。验证后原样移至 build/bin |
| 清理 | 替换旧 EXE、移除未引用生成绑定及可重建报告，旧 review.16 ZIP 移入 pending-delete/review18；清单 |

生产设备认证、USB 串口、Windows 原生交互/长期内存未验收；不以合成基准代替全程序性能承诺。详细边界见 [本轮审阅](30-baseline-redaction-review.md)。

## review.17 验证

| 检查 | 结果与证据 |
|---|---|
| Go 无缓存 | 122 个顶层测试、232 条含子测试 pass 事件、0 失败；JSONL、汇总 |
| 并发 | 全量 go test -race -count=1 ./... 通过；日志 |
| 缺陷复现 | SSH 通道/PTY/Shell 卡住超过期限的 修改前失败；MSR 普通接口 /32 的 修改前失败；全量测试覆盖修复及允许的边界 |
| 界面 | 26 条 Playwright 流程全通过，使用本轮最终 EXE 和独立模拟库；日志 |
| 性能 | 48 个全 VLAN 端口合成采集中位数 2.529→1.285 ms，6,490,795→3,287,831 B，577→316 次分配；前、后 |
| 命令 | 六分支 516 项；H3C5/7 和 RGOS11 主从地址/掩码/查询正文已核对，VRP/RGOS12 仍候选；[来源](research/review17-sources.json) |
| Windows 构建 | 格式/类型、Vite、Go mod/test/vet、架构/目录/文档检查、Wails 及 review EXE 通过；日志 |
| 最终运行版本 | 本轮 EXE 返回 review.17，六分支实读 516 项，附 EXE 摘要；记录。验证后原样移至 build/bin |
| 清理 | 替换旧 EXE，移除无引用生成绑定及可重建测试报告；旧 review.15 ZIP 移至 pending-delete/review17，保留 review.16 回退包；清单 |

本轮没有依赖变更，未重跑漏洞扫描。Windows 编译和浏览器测试不等于原生交互或真实设备认证；USB、完整固件及长时内存验收仍待完成。ZIP 的 CRC 与包内逐项 SHA-256 由发行脚本核验，最终摘要位于 build/release/SHA256SUMS.txt。

## review.16 验证（历史）

| 检查 | 结果与证据 |
|---|---|
| Go 无缓存 | 118 个顶层测试、219 条含子测试 pass 事件、0 失败；JSONL、汇总 |
| 并发 | 全量 `go test -race -count=1 ./...` 通过；日志 |
| 缺陷复现与回归 | 默认态漏判、未建模模式的 VLAN 删除及名称恢复；修改前、[回归和基准](../internal/adapters/comware/vlan_dependencies_test.go)、[两分支保存闭环](../internal/application/persistence_test.go) |
| 界面 | 26 条 Playwright 全部通过；名称恢复预览/保存、512 接口/4094 VLAN/4096 路由分页与新快照重置；日志、[新增用例](../frontend/tests/resources.spec.ts) |
| 性能 | 4093 VLAN 删除、512 端口三次中位数 278.56→4.04 ms，69,747,958→4,101,439 B，4,093,968→32,689 次分配；前、后 |
| 命令 | 六分支 490 项；H3C 两版及 RGOS11 删除/名称正文已核对，VRP/RGOS12 仍为候选；[来源](research/review16-sources.json) |
| Windows 构建 | 格式/类型、Vite、Go mod/test/vet、架构/目录/文档检查、Wails 及 review EXE 通过；日志。Comware /0.3.5，API v3 / SQLite v4 / NWBK2 |
| 最终运行版本 | 最终 review EXE 返回 review.16，六分支目录实读合计 490 项；运行记录与 EXE 摘要 |
| 清理 | 删除本轮临时文件 20,628,340 B；旧发布包 46,005,681 B 按历史偏好移至 pending-delete/review16，尚未释放；清单 |

界面全量测试使用包含本轮功能的临时 review EXE，之后版本元数据与参考目录同步后生成最终 EXE；后端全量测试与最终构建包含全部命令变更。包内 CRC 和逐项 SHA-256 由发行脚本核验，最终摘要位于 build/release/SHA256SUMS.txt。依赖未变，本轮未重跑漏洞扫描。真实设备认证仍为 0，原生窗口/USB/精确固件及长时内存验收未完成。

## review.15 验证（历史）

| 检查 | 结果与证据 |
|---|---|
| Go 无缓存 | 113 个顶层测试、196 条含子测试 pass 事件、0 失败；JSONL、汇总 |
| 并发 | 全量 `go test -race -count=1 ./...` 通过；日志 |
| 命令与保存缺陷 | VLAN 1 恢复、数字掩码、unsuccessful/否定成功、身份与运行漂移；修改前、[保存回归](../internal/adapters/comware/driver_test.go)、[应用复用与归档故障](../internal/application/persistence_test.go) |
| 界面 | 24 条流程均有通过证据：第二次全量 23 条通过，历史测试因旧数据造成定位不唯一；修正为本次设备后补测两次通过。新增 Access 保存闭环和空格 VLAN 列表通过；全量、历史补测 |
| 性能 | 4096 路由：29.13→1.565 ms、534,744→524,642 B、4144→20 次分配；512 端口排序：43.44→1.714 ms；路由前、路由后、排序 |
| 命令参考 | 六分支 480 项，新增 18 项恢复命令；H3C 两版与 RGOS11 正文核对，VRP/RGOS12 候选等级保留；[来源](research/review15-sources.json) |
| Windows 构建 | 格式/类型、Vite、Go mod/test/vet、架构/目录/文档检查、Wails 与 review EXE 通过；日志。内部驱动 API v3、Comware /0.3.4 |
| 清理 | 实际删除 23 个历史临时 EXE / 重复便携 ZIP，释放 321,562,729 字节（约 306.7 MiB）；保留源码 ZIP、数据和历史证据；逐项 SHA-256 清单 |

首次 UI 新增用例因精确 label 定位包含下拉选项而失败，改用带可访问名称的 combobox 后通过；原始记录见 首次运行。没有为通过测试放宽业务断言。最终界面测试重复使用同一模拟库，暴露并修复了历史用例的定位范围问题。

最终文档和 API 元数据修订后的检查见 最终检查。源码和便携 ZIP 由发行脚本核验 CRC 和包内逐项 SHA-256；摘要与最终打包日志位于 build/release。依赖未改，本轮未重新做漏洞扫描。真实设备认证为 0；原生窗口、USB、精确固件和长期内存未验收，软件测试不替代现场认证。

## review.14 验证

| 检查 | 结果与证据 |
|---|---|
| Go 无缓存 | 108 个顶层测试、180 条含子测试 pass 事件、0 失败；JSONL、汇总 |
| 并发 | 全量 `go test -race ./... -count=1` 通过；日志 |
| 路由缺陷 | 未建模静态路由误当不存在、未掩码目的前缀重复添加均已复现并修复；前、后、[回归](../internal/adapters/comware/route_regression_test.go) |
| 历史存储 | 65 条分页/末页、设备和游标隔离、损坏记录隔离、摘要不读取原文、索引更新和恢复重建；[源码](../internal/storage/history_test.go) |
| 界面 | 23 条 Playwright 流程全部通过，新增分页按需加载/去重/迟到响应隔离；日志、运行版本 |
| 性能 | 同一 120×128 KiB 快照基准，第一页累计分配中位数 12,584,941→75,557 B，耗时 44.75→8.64 ms，分配次数增加；前、后 |
| 命令 | 新增 17 项，共 462 项；H3C 两版及 RGOS11 路由正文核对，华为/RGOS12 保留候选边界；[来源](research/review14-sources.json) |
| Windows 构建 | 格式、类型、Vite、Go mod/test/vet、架构/目录/文档检查、Wails 和 review EXE；构建日志 |
| 清理 | 旧构建、重复 ZIP、生成绑定和本轮临时材料归集并逐项 SHA-256 核对；清单，不计为释放磁盘空间 |

当前结构及限制见 [历史与路由审阅](26-history-route-review.md)。真实设备写入认证仍为 0；原生窗口、USB、精确固件及长时内存尚未验收。依赖未改，本轮未重新执行漏洞扫描。旧证据中的未分页历史、旧库版本和旧接口不代表当前实现。发行脚本在生成最终 ZIP 时核验 CRC 和包内每项 SHA-256，最终摘要位于 build/release/SHA256SUMS.txt。

## review.13 验证

| 检查 | 结果与证据 |
|---|---|
| Go 无缓存 | 104 个顶层测试、171 条含子测试 pass 事件、0 失败；JSONL、汇总 |
| 并发 | 全量 internal race 通过，最终存储/桥接变更补测通过；全量、最终 |
| 历史与备份 | 完成状态误写已复现并修复；同时间/回拨/重开/更新顺序、时间保留、中断结果未知、请求/计划冲突整体回滚、大小边界与旧库拒绝通过；复现、[回归源码](../internal/storage/backup_regression_test.go) |
| 排序稳定性 | 应用历史测试连续 50 次通过；结果 |
| 界面 | 22 条 Playwright 流程全部通过，包含更名后的 RunQuery、六分支、终端/历史/环境隔离；日志、运行版本 |
| 资源基准 | 100×64 KiB 备份导出累计分配中位数约 121.29→108.47 MB，分配次数增加；负载不同，不比较速度；前、后 |
| 命令来源 | H3C 两版聚合、RGOS11 交换分册核对；华为正文 403，VRP/RGOS12 仍为候选；[来源](research/review13-sources.json) |
| Windows 构建 | 格式、类型、Vite、Go mod/test/vet、架构/命令目录/文档检查与 Wails/review EXE 通过；日志 |
| 清理 | 23 文件、64,230,060 字节移动至 pending-delete/review13，逐项 SHA-256 核对；清单；尚未释放磁盘空间 |
| 发行包 | 便携包约 6.19 MB（前版约 12.62 MB）；完整审阅材料保留于源码 ZIP，两个 ZIP CRC/逐项 SHA-256 验证；校验说明，最终日志和摘要在 build/release |

当前结构与限制见 [存储审阅](25-storage-backup-review.md)。软件测试只访问模拟、回放和回环 SSH；原生窗口、USB、精确固件及长期内存仍待验收。依赖未变，未重新执行漏洞扫描。历史版本中 SQLite 升级与旧 Terminal 接口描述不再代表当前实现。

## review.12 验证

| 检查 | 结果与证据 |
|---|---|
| Go 无缓存 | 100 个顶层测试、含子测试 157 条 pass 事件、0 失败；JSONL、汇总 |
| 并发 | 全量 `go test -race ./... -count=1` 通过；日志 |
| 历史升级 | 不同 UTC 精度/同时间 ID 排序、重复打开、失败事务回滚和解密正文保留通过；历史应用测试修改前 20 次中 18 次失败、修改后 20 次通过；前、后 |
| VLAN 规划 | 超过 10 组离散 VLAN、连续范围压缩、顺序、输入隔离、有界/重复/冲突拒绝、模拟执行与幂等通过；缺陷复现、[回归测试](../internal/adapters/comware/planner_regression_test.go) |
| 界面 | 新 EXE 的 22 条 Playwright 流程全部通过；日志、运行版本 |
| 性能 | 48 端口规划中位数 321.29→30.66 ms、43.60→23.49 MB；分配次数因分批上升约 13.3%；前、后 |
| 命令来源 | H3C 两版 VLAN、RGOS11 交换分册；华为正文 403，VRP/RGOS12 保留候选等级；[来源](research/review12-sources.json) |
| Windows 构建 | 格式、类型、Vite、Go mod verify/test/vet、架构、目录和文档检查，以及 Wails/review EXE 全部通过；日志 |
| 清理 | 旧产物和临时材料可恢复归集并逐项 SHA-256 验证，未释放磁盘空间；数量和字节见 清单 |
| 发行包 | 源码/便携 ZIP 的 CRC、逐项 SHA-256、EXE 一致性和工作/数据目录排除通过；校验记录。最终 ZIP 摘要在发行目录 SHA256SUMS.txt |

本轮范围、SQLite v2 升级和性能口径见 [VLAN 规划与稳定性](24-vlan-planning-review.md)。发行脚本会验证两个 ZIP 的 CRC 和每项 SHA-256，发行目录保留最终摘要。测试只使用模拟、字节回放和回环 SSH；原生窗口、USB、精确固件与长时内存未验收。依赖未改，本轮未重新执行漏洞扫描。

## review.11 验证

| 检查 | 结果与证据 |
|---|---|
| Go 无缓存 | 93 个顶层测试、含子测试 137 条 pass 事件、0 失败；JSONL、汇总 |
| 并发 | 全量 `go test -race ./... -count=1` 通过；日志 |
| 界面 | 22 条 Playwright 流程通过，新增挂起首个尺寸请求再连续缩放，验证串行合并；日志、实际运行版本 |
| 性能 | 64 KiB / 64 字节分片累计分配 4.82 → 0.51 MB；同时核对 4096 字节分片，3 次中位数；修改前、修改后 |
| 命令依据 | H3C 两分支 CLI、RGOS11 系统分册；华为正文 403，候选等级保留；[来源](research/review11-sources.json) |
| 构建 | 格式、类型、Vite、Go mod verify/test/vet、架构、目录与文档检查，以及 Wails/review EXE 全部通过；日志 |
| 清理 | 21 个文件、59,926,743 字节可恢复归集、逐项 SHA-256 核对；清单 |
| 发行包 | 源码 ZIP 和便携 ZIP 的 CRC、逐项 SHA-256、EXE 一致性与工作/数据目录排除通过；校验记录。当前 EXE 位于默认 build/bin，最终 ZIP 摘要见发行目录 SHA256SUMS.txt |

范围、架构边界及剩余事项见 [会话与资源审阅](23-session-resource-review.md)。测试使用模拟设备、字节回放与回环 SSH；原生窗口、USB、精确固件和长时内存仍待验收。依赖未改，本轮未重新进行漏洞扫描。

## review.10 验证

| 检查 | 结果与证据 |
|---|---|
| Go 无缓存 | 90 个顶层测试、含子测试 134 条 pass 事件，0 失败；包含配置边界、版本查询、原文去重及输入集合隔离；JSONL、汇总 |
| 并发 | 全量 `go test -race ./... -count=1` 通过；日志 |
| 界面 | 21 条 Playwright 流程通过；增加目录首次展开读取、同分支复用、切换清空分类；日志 |
| 性能 | 48 个全 VLAN Trunk 解析：65.47 → 1.17 ms，36.17 → 3.16 MB 累计分配，3 次中位数；修改前、修改后 |
| 构建 | 类型、格式、架构、文档与目录漂移、Go vet/mod verify、Wails/review EXE；日志 |
| 命令依据 | 两份 H3C 官方接口分册、RGOS11 系统分册及 Netmiko 华为格式说明；[来源](research/review10-sources.json) |
| 清理 | 20 个文件、58,734,266 字节可恢复归集，逐项 SHA-256 验证；清单 |
| 发行包 | 本轮源码 ZIP 与便携 ZIP 已生成，CRC 与包内逐项 SHA-256 通过；校验范围，最终 ZIP 摘要位于发行目录 SHA256SUMS.txt |

软件范围、复现条件、版本差异和扩展边界见 [本轮审阅](22-parser-command-review.md)。UI 使用独立回环端口和本轮临时模拟库；没有访问真实设备。原生窗口、USB、精确固件和长时内存仍待验收。依赖未改，本轮未重跑漏洞扫描。

## review.9 历史验证

| 检查 | 结果与证据 |
|---|---|
| Go 全量无缓存 | 83 个顶层测试，含子测试 127 条 pass 事件，0 失败；JSONL |
| 并发 | 全量 `go test -race ./...` 通过；新增档案竞争用例单独 race 通过；全量、档案 |
| 存储和历史 | 最近 30 条排序/设备隔离、摘要字段白名单、提前停止游标释放、损坏启动记录退出、请求索引与保存选项核对；[应用测试](../internal/application/history_test.go)、[存储测试](../internal/storage/records_test.go) |
| 生命周期和一致性 | 失败身份写入不发布可规划快照、2,000 次租约无遗留、保存/删除互斥；[租约](../internal/application/gates_test.go)、[档案](../internal/application/inventory_test.go) |
| 界面 | 21 条 Playwright 流程通过，含同设备迟到成功/失败不能覆盖新采集；日志、工作台 |
| 性能 | 120 条 × 128 KiB 加密快照，相同基准 3 次中位数：251.42 → 33.88 ms，66.68 → 12.59 MB 累计分配；数据及口径 |
| Windows 构建 | Prettier、类型检查、Vite、Go vet/mod verify、架构、命令目录漂移和本地文档检查通过；Wails 桌面与 review EXE 构建成功；日志 |
| 文件清理 | 21 个文件、82,996,532 字节移入 pending-delete/review9，移动后逐项校验 SHA-256；保留源码、当前程序、review.8 源码回退包和用户原有数据；清单 |
| 发行包 | 使用 [发布脚本](../scripts/package_release.py)生成 review.9 源码 ZIP 和便携 ZIP，验证 CRC 及包内每项 SHA-256；最终归档摘要位于发行目录 SHA256SUMS.txt |

构建先输出到独立 build/review9，完成验证后移入默认 build/bin，保持 README 运行命令有效。本轮范围、模块边界和限制见 [审阅说明](21-history-stability-review.md)。测试使用模拟设备、回放字节和回环 SSH，不涉及现场设备；原生窗口、USB 串口、长时负载和进程树内存尚未验收。依赖未改变，本轮未重跑漏洞扫描。

最终 EXE 复测曾遇到测试路由尚未完成而上下文已销毁的问题，见 失败记录。补充 afterEach 等待路由退出后，全量 21 条通过；最终 UI 日志和截图来自 review.9 EXE。未将失败运行记为通过。

## review.8 历史验证

| 检查 | 结果与证据 |
|---|---|
| Go 无缓存 | 76 个顶层测试，含子测试 120 条 pass 事件，0 失败；JSONL、汇总 |
| 并发 | internal 全量 race 无缓存通过；日志 |
| 自动识别 | 六分支模拟连接、版本持久化、实际查询表选择、未知/冲突/手动不匹配拒绝；发现器只在明确拒绝时改试只读命令；[用例](../internal/application/discovery_test.go)、[发现器](../internal/adapters/discovery/detector_test.go) |
| CLI 与内存 | 取消/无效交互零发送、短写入、分片 OSC/UTF-8、末尾提示符与完整结束行、单行上限、原始缓冲复用、超时后不重启计时器；[CLI 回归](../internal/session/cli/regression_test.go)、[终端回归](../internal/session/terminal/session_test.go) |
| 查询与快照 | Comware5/7 分支隔离、同一主备文件只读一次、可选查询传输错误传播、重采集失败失效旧计划、脱敏副本无共享可变字段 |
| UI | 最终独立目录的 review EXE 执行 19 条流程通过；原始日志、汇总。新增空闲零历史扫描、终端延迟加载/退避、大中文粘贴、非法字号、识别后的系统显示与查询表刷新；原 16 条流程继续通过 |
| 性能 | 相同回放三次中位数：1 MiB 从 10.13 s / 1,229.47 MB 累计分配降为 31.35 ms / 10.63 MB；数据及口径、输出 |
| 命令资料 | 68 条不同查询、163 关联、363 项手工参考；13 条请求索引，明确正文核对与未采用结果；[来源](research/review8-sources.json) |
| Windows 构建与文档 | 独立输出目录 build/review8：Prettier、vue-tsc、Vite、Go vet/mod verify、架构与目录漂移、本地链接检查、Wails 桌面 EXE 与 review EXE 全部通过；日志 |
| 发行包 | 源码审阅 ZIP 与绿色便携 ZIP 的 CRC、逐项 SHA-256 通过；校验范围。最终 ZIP 摘要在发行目录 SHA256SUMS.txt，避免在包内嵌入自身摘要 |
| 文件清理 | 移除 65 个可重建/重复文件，共 121,919,596 字节（约 121.92 MB）；逐项清单。保留现有数据、运行中的旧审阅进程、解压工具链和上一版完整源码回退包 |
| 用户补充后的清理方式 | 后续不直接删除；4 个旧 EXE 共 69,402,624 字节已移动到工作区 pending-delete，等待用户手动删除；可恢复清单。这部分尚未释放磁盘空间 |

本轮的运行时、架构和范围见 [审阅入口](20-performance-discovery-review.md)。测试仅使用合成设备、字节流和回环服务；原生 Wails、USB 串口、真实型号/固件、长时负载和进程树内存未验收。依赖版本未变，本轮未重新执行漏洞扫描，历史扫描不能代表本轮状态。

## review.7 历史验证

| 检查 | 结果与证据 |
|---|---|
| Go 无缓存 | 59 个顶层测试，含子测试 94 条 pass 事件，0 失败；JSONL |
| 并发 | internal 全量 race 无缓存通过；日志 |
| 命令边界 | 查询只读与副本隔离、六分支显式查询组、不同厂商语法、VRP commit 限定、RGOS 12 不继承官方核对状态、稳定参考 ID；[回归](../internal/adapters/commands/catalog_test.go) |
| UI | 最终 review.7 构建在独立回环端口执行 16 条流程，全部通过；日志。新增环境切换、默认 SSH/Console、演示复用、离开后不自动连接、跨环境响应隔离；手工终端切环境后保留 |
| 界面布局 | 1440 宽真实空状态、1060 宽模拟工作台可见导航与返回入口，无横向溢出；环境切换、真实空状态 |
| Windows 构建 | vue-tsc、Vite、Go vet/mod verify、Wails 桌面 EXE 与 review EXE 构建成功；日志 |
| 文档与架构 | Prettier、Go 导入规则、前端命令范围、生成目录漂移与本地链接检查通过；文档检查 |
| 研究 | 18 条来源记录，明确正文核对、仅源码行为参考、未采用搜索与空页面；[索引](research/review7-sources.json)。66 条不同查询/159 关联/325 项手工参考 |

首轮 UI 发现的入口与后续代码复核中的异步边界已由上述最终构建回归覆盖，最终日志和截图保留在独立 review7 目录。测试仅使用本地模拟器、字节流及回环 SSH；真实库存导航测试只替换库存响应，不连接 SSH/Console。未进行原生 Wails 点击、USB 串口、干净系统或任何精确固件认证。依赖版本未变，本轮未重跑漏洞扫描，不能将历史 audit 结果视为本轮扫描。

程序包采用现有 `package_release.py` 生成 Windows x64 源码审阅包与绿色便携包，并验证两个 ZIP 的 CRC 和逐文件 SHA-256。软件检查与便携包完整性不替代原生窗口、升级数据迁移和实机验收。源码改动、模块边界与下一步见 [本轮审阅](19-environment-command-review.md)。

## review.6 历史验证

| 检查 | 结果与证据 |
|---|---|
| Go 无缓存 | 57 个顶层测试，含子测试 92 条 pass 事件；JSONL |
| 并发 | internal 全量 race 无缓存通过；日志 |
| 原始终端 | 控制字节/UTF-8 分片、游标、1 MiB 背压、顺序输入拒绝、超时、最终输出和尺寸；[会话测试](../internal/session/terminal/session_test.go) |
| SSH 与用例 | 不依赖提示符，原始标准输出/stderr 与键盘字节；整会话锁、旧计划失效、关闭排空、浏览器实机拒绝；[SSH](../internal/transport/transport_test.go)、[用例](../internal/application/terminal_test.go) |
| UI | 13 条流程通过，含直接修改/保存/重新采集、控制键、切页保留、粘贴取消/占位符；日志、终端截图 |
| Windows | 类型检查、Vite、Go vet/mod verify、Wails EXE 与 review EXE 构建成功；日志 |
| 依赖 | xterm/fit/search 固定版本，npm 官方 registry audit 0 项；报告。默认镜像不提供 audit，改用官方源；Go 依赖未变，未重跑 govulncheck |
| 格式与目录 | Prettier、架构守护、查询及手工参考同源漂移检查、本地文档链接检查通过；55 条不同查询/135 关联、217 手工分支条目 |

软件测试只使用本地模拟器、内存字节流和回环 SSH。未访问真实网络设备，未进行原生窗口、USB 串口或干净 Windows 验收。手工终端开放不等于精确型号认证；自动化 apply/save/reset 的认证边界没有放宽。来源响应索引有 34 条，包含一条文档 404；其余“已获取”也不表示完整审计了全部正文。

## review.5 历史验证

| 检查 | 结果与证据 |
|---|---|
| Go 全量无缓存 | 50 个顶层测试、含子测试 85 条 pass 事件，无失败；JSONL |
| 并发 | CGO_ENABLED=1，internal 全量 race 无缓存通过；日志 |
| 查询边界回归 | 非白名单/控制字符/预先取消零发送且保留基线；已发送查询失败后禁止旧计划和旧快照；重采集恢复；目录副本隔离；[测试](../internal/application/queries_test.go) |
| 界面 | 12 条 Playwright 流程全部通过；新增失败查询、跨标签保留占用、A→B→A 迟到输出、无快照时查询入口；日志 |
| Windows 构建 | vue-tsc、Vite、Go vet/mod verify、Wails Windows EXE 与 review EXE 成功；日志 |
| 一致性 | 架构/前端命令范围、命令目录 --check、本地文档检查通过；Prettier通过；命令范围仍为 6/16/39/114 |
| 界面证据 | 本版本 review EXE 在独立回环端口演练；查询页面、工作台、计划 |

测试只使用本地模拟器、字节回放和回环 SSH。初次 Bash 后台验证因工作目录未生效而未启动，改用明确工作目录的 PowerShell 后完成上述验证；不将未运行的尝试计为通过。没有连接或修改真实设备，没有完成原生窗口点击、USB 串口、干净 Windows 安装验收；依赖版本未变，本轮未重新运行漏洞扫描。

本轮源码和便携 ZIP 使用已有发布脚本打包并核对 CRC 与逐文件 SHA-256，发布日志见 打包记录。这仅证明包完整性；未把历史便携启动冒烟当作本版本原生启动验收。

## review.4 历史验证

| 检查 | 结果与证据 |
|---|---|
| Go 全量无缓存 | 48 个顶层测试，含子测试 83 条 pass 事件，无失败；JSONL |
| 并发 | CGO_ENABLED=1，internal 全量 race 无缓存通过；日志 |
| 可选驱动接口 | 只读、仅规划、仅重置独立工作；保存缺失和不支持的持久计划在 Claim/命令前拒绝；构造方修改 map 不影响服务；[回归](../internal/application/driver_support_test.go) |
| 历史摘要 | 运行、主备、StartupRaw 和资源未知行均不进入列表响应，存储原文不受影响；TestSnapshotHistoryExcludesRawConfiguration |
| 架构 | Go 语法解析生产模块和全部 OS 文件；反向依赖、生产厂商耦合、未知模块与外部基础设施有拒绝用例；[规则](../internal/architecture/dependencies_test.go) |
| 界面 | 原 10 条 Playwright 流程全部通过，含四个只读分支、普通变更、VLAN、重置、服务边界和延迟响应；日志 |
| 构建 | vue-tsc、Vite、Go vet/mod verify、Wails Windows EXE 和 review EXE 成功；日志 |
| 运行版本与界面 | 本轮 review EXE 在独立回环端口运行；查看 工作台截图，页脚版本为 0.2.0-review.4、模拟标识和工作区显示正常 |
| 格式与文档 | Prettier、前端/认证范围检查、命令目录 --check、本地文档完整性检查通过；命令范围仍为 6/16/39/114 |

本轮截图另存为 工作台和 计划审阅，没有覆盖前轮截图。Windows 编译和浏览器操作不等于原生窗口或干净系统部署验收。未连接实机，未核验新增官方命令正文，未重新扫描依赖漏洞；物理写入、保存、清空仍关闭。便携包使用原打包脚本生成并校验 CRC 与逐文件摘要，未进行新包原生启动验收。

## review.3 历史验证

| 检查 | 结果与证据 |
|---|---|
| Go 全量无缓存 | 41 个顶层测试；含子测试 73 条 pass 事件，无失败；JSONL |
| 并发 | CGO_ENABLED=1，全量 internal race 无缓存通过；日志 |
| 新增软件回放 | VRP5/8、RGOS11/12 版本确认、错误/空输出拒绝、启动信息失败降级、禁止写入、查询白名单隔离；合成文本不代表固件认证 |
| CLI | VRP 标记提示符、RGOS 提示符与分页、配置结束标记、错误拒绝；原有 Comware 用例继续通过 |
| 界面 | 十条 Playwright 流程通过：原六条加四个厂商分支只读连接/查询/原文/编辑入口限制；日志 |
| 构建 | vue-tsc、Vite、go vet、go mod verify、Windows Wails EXE 与 review EXE 通过；日志 |
| 一致性 | Prettier、架构检查、文档链接、自动生成命令目录 --check 通过；6 分支/16 型号候选/39 条查询/114 条关联 |

本轮未连接真实设备、未补齐官方命令正文、未验证原生窗口点击或干净 Windows 部署。依赖版本未变，漏洞扫描沿用历史记录，未重新扫描。review.2 便携启动冒烟只证明旧包，本轮未将其算作新包启动证据。

## review.2 历史验证

执行环境记录：Windows 10 企业版 LTSC 10.0.17763 x64，Go 1.26.8、Node 24.18.0、npm 11.16.0、Python 3.13.3。以下“本轮”均指 review.2。

## 已执行

| 检查 | 结果与证据 |
|---|---|
| Go 测试 | 本轮无缓存运行：37 个顶层测试函数通过；含子测试共 58 条 pass 事件。完整输出 go-tests.jsonl |
| 资源规划 | 描述/系统名/VLAN/Trunk/路由、未管理字段保留、幂等、注入和非法参数、未知依赖、受保护接口 |
| 作业与恢复 | 漂移、连接/终端失效、重复提交、消费防重、命令失败、验证失败、保存失败、磁盘失败、进程恢复、取消及设备锁 |
| 清空与开局 | main/backup 共用、不同、缺失/均无；不保存旧 running；Comware5/7 模拟新 SSH 验证和保存 |
| CLI 字节流 | 分片、分页、提示符、确认、超时、命令拒绝、更名、ANSI/退格/脱敏 |
| SSH 集成 | 回环服务的密码/私钥认证、候选指纹、错误/缺失指纹拒绝。未连接实际网络设备 |
| 存储与 DPAPI | AES-GCM 对象绑定、错密钥/损坏拒绝、数据库/WAL 无测试明文、Argon2id 导出导入、实例锁、schema 前向拒绝、Windows 密钥读回 |
| 前端 | vue-tsc、Vite、Prettier 通过；6 条 Playwright 流程通过（系统名保存、VLAN/参数拒绝、清空、浏览器服务边界、延迟采集/计划与设备切换） |
| 界面观察 | 检查 工作台截图、计划截图，1440 与 1060 宽度；无脚本错误或横向溢出 |
| Windows 程序 | Wails 2.11.0 production/amd64 打包成功；WebView2 策略为 error，不自动安装 |
| 绿色便携构建 | 实际执行 [build-portable.ps1](../scripts/build-portable.ps1)，完整日志；生成两个 ZIP，脚本自动验证 CRC 与逐文件 SHA-256 |
| 便携启动冒烟 | 解压运行包，从不同工作目录启动 EXE，进程保持运行并启动 WebView2；data 内创建数据库、DPAPI 密钥与 WebView2 缓存。仅进程/文件证据，未验证原生点击交互；见 portable-smoke.json |
| 关闭与 race | 新增连接/采集/终端关闭取消、排空和重复关闭回归；GCC + CGO_ENABLED=1 的 race 检查通过。首次 race 运行暴露旧测试 1 秒等待过短，改为 10 秒上限后通过；未发现数据竞争报告 |
| 架构/静态检查 | go vet、go mod verify、check_architecture.py 通过；核心不依赖基础设施，前端不含写命令 |
| 依赖扫描 | 沿用 review.1 的 npm 官方审计与 govulncheck证据；本轮未变更依赖版本，未重新执行漏洞扫描。前轮可达代码/导入包 0 项，x/crypto 模块包含未调用的 openpgp 告警 GO-2026-5932 |
| 文档结构 | check_docs.py 检查本地链接/锚点、JSON 来源映射、UTF-8、围栏；53 条研究来源保留 |

依赖扫描曾发现 x/crypto 0.53.0 的 SSH 拒绝服务问题 GO-2026-6354/6355，已固定到 0.56.0 并复扫。TypeScript 7 与 vue-tsc 的打包接口不兼容，固定到已构建通过的 5.9.3。

## 未验证，不能替代

- 两款实际型号/固件/通道的所有设备操作；实机认证为 0，无真实设备下发/清空/重启。
- USB 串口拔插/重枚举、登录流程、旧 SSH 算法、IRF/HA、BootROM、ZTP、启动镜像与证书恢复。
- Win10 22H2/Win11 干净安装、原生 Wails 窗口操作、WebView2 缺失安装、启动时间/进程树内存、长时负载。
- GitHub CI 已定义但没有远程仓库运行；本地通过不能描述为云 CI 通过。

本轮 computer-use 初始化返回 `Module not found: @oai/sky`；原生交互未完成。已通过普通进程启动完成上述便携冒烟，未遇到前轮的启动审批拒绝。浏览器演练、进程启动、Windows 编译和 DPAPI 测试分别记账，不代替原生窗口验收。

## 与原矩阵对应

T01、T04～T16、T18～T20、T23 的独立逻辑/模拟场景已有部分或完整软件证据；T02、T03 的设备硬件部分，以及 T17/T21/T22 的实机重连、完整现场重开局和干净部署仍待执行。详细范围按测试名称与 [实现对照](11-implementation.md)核对，不将整行需求整体标为验收完成。
