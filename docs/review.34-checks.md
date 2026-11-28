# review.34 定向验证记录

日期：2026-11-28（Asia/Shanghai）；版本：0.2.0-review.34。按用户要求只验证受影响模块和相邻功能，没有运行完整测试矩阵。变更说明见 [状态归属与模拟器](46-state-ownership-simulator.md)。

## 已执行

- `go test ./internal/adapters/simulator ./internal/application ./internal/bridge ./internal/architecture` 通过。新增回归覆盖两平台初始化/保存/重启一致性、手工命令拒绝前不变更状态、路由/用户/VLAN 预算、无变化命令避免写盘且 dirty 仍重试，以及并发终端限额和失败/关闭释放。
- `go test ./internal/storage -run 'Test.*Backup' -count=1` 通过；`CGO_ENABLED=1 go test -race ./internal/application -run 'Test(TerminalCapacity|RemoteTerminalClosure|ShutdownClosesManual|ManualTerminal)' -count=1` 通过。
- simulator/application/bridge/storage 的 `go vet`、`go run ./cmd/contract -check`、前端格式检查与类型检查通过。前端 Vite 构建及 Windows 桌面构建通过；主 JS 为 190.33 kB（gzip 67.87 kB），延迟加载的终端 JS 为 373.89 kB（gzip 97.47 kB）。这些是构建产物大小，不是运行内存或性能提升实测。
- 9 个不同的定向 Playwright 场景通过：库存首次加载并发创建；整理后的迟到库存响应不能覆盖编辑或恢复删除；导入切页成功及响应丢失；浏览器原生备份能力门槛；慢速事件请求去重和增量追赶；相邻事件/历史分页隔离；导入后的统计代次隔离。导入场景也核对了已打开的全部历史在完成后自动更新。
- `scripts/check_architecture.py`、文档检查、命令目录生成一致性检查及 `git diff --check` 通过。命令目录覆盖 6 系统、16 型号候选、174 查询关联、75 唯一查询与 542 项手工参考，未发现生成漂移。
- 清理后的最终暂存检查通过：`scripts/check_repository.py` 检查 360 个索引文件；`scripts/check_docs.py` 检查 70 份文档、663 个本地链接和 53 个来源；`git diff --cached --check` 无错误。

## 交付与清理

最新桌面程序已构建；源码审阅包与便携包均通过 ZIP CRC 及每项 SHA-256 校验，依赖清单含 111 个组件与 96 份许可证文件。

执行 `clean_workspace.ps1 -Apply -DevelopmentCache -RuntimeOnly` 实际释放约 153.00 MiB：删除 review.33 旧便携包、已确认的模拟测试库、测试报告、生成绑定、Python 缓存、前端依赖和构建缓存，以及可重建的审阅 EXE 与源码 ZIP。另清除没有任何文件的历史暂存目录树。保留源码、锁文件、最新桌面程序、便携包、SBOM、校验和、Git 历史及 `local-only/` 约 10.25 MiB 现场资料；没有清理默认桌面数据库或未知便携数据。

工作区本轮开始约 156 MiB；本轮构建与验证后、清理前约 190.89 MiB；清理后约 37.89 MiB（含上述资料及 Git，提交后 Git 元数据会有少量增长）。开发时在 frontend 执行 `npm ci`、`npm run build` 可恢复已清除的缓存。

| 保留交付 | 字节 | SHA-256 |
|---|---:|---|
| `build/bin/NetWorkbench.exe` | 17179648 | `479fb877563a8fc88b3e47d8e097d7c0678f1c76a6bfd3b5bb4abccd22aff85b` |
| `build/release/NetWorkbench-0.2.0-review.34-windows-amd64-portable.zip` | 7093778 | `12c5ef93e0a95f4df711f83c263682f3a09509996b8df5d93e45ae835c913549` |

## 验证边界

没有依赖升级、完整回归、真实设备/USB 串口验收、原生窗口长时资源测量或跨 Windows 部署测试。本次使用模拟器及延迟/丢失响应注入验证软件行为；不将其计为设备认证。先前分析轮次的全量结果不计为本轮重新执行。旧应用格式拒绝而不迁移，真实设备自动写入门禁保持关闭。
