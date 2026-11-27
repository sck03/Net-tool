# review.27 定向验证与清理记录

日期：2026-11-27（Asia/Shanghai）。本轮按受影响范围验证，未运行全量测试。设计见 [边界修复与资源优化](39-boundaries-resource-optimization.md)。

## 已执行的软件检查

- Go：storage、application、session/cli、adapters/comware、adapters/readonly、adapters/simulator、bridge、domain、architecture 定向包测试通过；cmd/contract 生成与检查通过。并发身份归档新增 race 单项检查通过。
- 新增回归覆盖并发序列号冲突的全事务回滚、凭据事务共享身份索引且冲突回滚、备份恢复后索引重新派生、同快照来源去重/引用验证、禁止通用 Put 写快照、解析资源和重复范围展开上限、重启确认后主机名变更和后续读取、未确认/错误提示符拒绝，以及独立敏感配置样本。
- 受影响 Go 包 vet 通过。源码清单 2 项测试、架构边界、命令目录校验通过；六分支 542 项命令参考未删减。
- 前端类型检查、Prettier 与 Vite 生产构建通过。Go 生成的契约包含 implemented、Platforms 能力列表和 restartPrompt；不手改生成文件。
- Playwright 选测共 15 个不同场景通过：connection-regressions、history、resources、lifecycle，以及 capabilities 单项与终端空闲/粘贴单项。首轮新增焦点用例发现 Tab 越过末尾控件，补充显式循环后复验通过；未重复执行完整 UI 套件。
- Windows 桌面程序和 review 模拟服务编译通过。原生窗口长时占用、干净系统、USB 串口与实机重启未验收。

## 资源观察

同机合成基准：100 份 64 KiB 快照，BackupExport 3 次测量为约 125 ms/op、95,246,354 B/op、14,485 allocs/op。上一轮相同基准约 176–177 MB/op；本轮累计分配约下降 46%，其中 Argon2 的固定 64 MiB 保持不变。这是累计分配而非峰值内存或实机性能结论。

前端主 JS 约 176.3 kB（gzip 63.1 kB），手工终端懒加载 JS 约 373.1 kB（gzip 97.1 kB）。模块拆分以职责清晰和边界正确为目标，未声称产物 JS 变小。

## 本地清理限制

检查开始时 work 约 282.92 MiB、build 约 71.33 MiB、frontend 约 113.76 MiB，其中当前 node_modules 约 111.22 MiB。旧 work/toolchain 约 224.98 MiB，当前构建实际使用用户共享的 Go 1.27.3 工具链；本地和远端原本都只有 main，无其他独有分支提交需要合并。

本轮清理前核对了用途、绝对路径和运行进程。自动审批拒绝了批量递归删除；改为固定绝对路径的 8 个旧程序/压缩包/日志文件后仍被拒绝，返回仅为 `blocked by policy`。因此未将这些旧文件记为已删除，也未通过其他工具绕过限制。旧程序、旧测试库、日志截图仍占用空间。

已提供 [本地清理脚本](../scripts/clean_workspace.ps1)：默认仅预览，显式 `-Apply` 才执行。仅接纳已知测试产物和旧版本包，检查替代工具链、保留当前程序、检查占用进程、校验绝对路径并拒绝链接目录。脚本语法和只读预览通过，当前候选约 326.10 MiB；删除模式未运行成功，释放空间未确认。保留 local-only 现场资料、开发依赖、work/go.mod、当前构建及任何不明数据；不访问默认桌面数据库。

当前程序位于 build/bin。清理受限期间不额外生成重复发布 ZIP；发布脚本与包内指南已经更新为 SQLite v8 / NWBK6。旧数据库/备份不兼容，程序不会自动删除用户旧数据。
