# review.28 定向验证记录

日期：2026-11-28（Asia/Shanghai）。版本：0.2.0-review.28。仅验证本轮受影响模块和关键流程，未运行全量发布测试。

## 已完成的软件检查

- domain、application、storage、CLI/terminal、Comware/readonly、bridge、architecture 受影响包测试通过。
- 终端接管与远端关闭、作业/维护相关 application/storage 定向 race 检查通过；受影响生产包 vet 通过。
- 前端类型检查及 Vite 构建通过；生成契约同步。Playwright 选测 connection-regressions、lifecycle、performance、recovery 共 22 项通过（41.9 秒），另补测 refactor 中跨设备作业完成 1 项通过，合计 23 个不同场景，覆盖采集返回、终态摄入、终端重载、响应丢失重试、大配置分页和维护预览。
- Go 消费端编译、受影响包 vet、命令目录（六分支 542 项）、文档链接和源码清单 2 项检查通过。Windows 桌面 EXE 与审阅服务编译通过；当前两个 ZIP 的 CRC 与逐项 SHA-256 校验通过，包含 111 个依赖条目和 96 个许可文件。
- Prettier、额外 noUnusedLocals/noUnusedParameters 类型检查通过；源码不携带编译产物、测试库或日志截图。
- 前端主 JS 177.85 kB（gzip 63.61 kB），终端按需 JS 373.33 kB（gzip 97.19 kB）；新增恢复协议没有改为启动即加载终端。

## 压缩对照

每次操作处理 8 条约 64 KiB 的合成配置；不包含 SQLite、设备 I/O、桥接或界面。使用同一配置和 BestSpeed，比较逐条创建与单事务复用 gzip writer。

| 方式 | 耗时/op | 分配字节/op | 分配次数/op |
|---|---:|---:|---:|
| 每条创建 | 922349 ns | 6518436 | 137 |
| 单事务复用 | 267855 ns | 814835 | 18 |

本机单次短基准，约减少 87.5% 累计分配；不代表程序常驻内存或端到端速度。基准源为 [compression_benchmark_test.go](../internal/storage/compression_benchmark_test.go)。

## 清理与限制

工作区初始 512493444 字节（488.75 MiB）。构建与验证后、清理前为 521197135 字节；两次允许的清理后为 363887513 字节（347.03 MiB），实际减少约 150.02 MiB。已删除历轮审阅程序、review.25/.26 发布包、独立 storage 测试程序、过时测试数据库、截图/报告/日志及部分重复工具链文件。保留本轮两个 EXE、当前开发依赖、Git 历史和 local-only 现场资料；当前发行包约 20.20 MiB；生成交付后工作区约 367.23 MiB，相对任务开始净减少约 121.52 MiB。数值按文件逻辑长度统计，不等同于 NTFS 压缩后的实际簇占用。

旧 `work/toolchain` 删除到 `go/doc/initial` 时 Windows 返回“目录不是空的”，后续直接递归删除被自动审批拒绝，原因为 `blocked by policy`。其余清理通过 `clean_workspace.ps1 -Apply -KeepToolchain` 完成，没有继续尝试删除受限目录。该目录仍有 207695416 字节（198.07 MiB）残留，未记作释放空间；当前构建使用工作区外的共享 Go 1.27.3。

未执行真实设备自动写入、USB/SSH 现场认证、原生 WebView2 长时压力测试或完整发布测试。真实设备自动写入/保存/清空门槛保持关闭。
