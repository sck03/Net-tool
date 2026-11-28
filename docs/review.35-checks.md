# review.35 定向验证记录

日期：2026-11-28（Asia/Shanghai）；版本：0.2.0-review.35。改动说明见 [连接与配置一致性](47-takeover-state-consistency.md)。按任务要求只运行受影响模块和相邻关键场景，不运行完整发布测试矩阵。

## 范围

- Go：application、adapters/comware、adapters/simulator、storage、bridge、bootstrap、transport、architecture。
- 新增回归：接管前凭据/私钥/指纹/容量/存储失败保留租约，接管后的网络失败释放预留；端口模式往返和保存重启；二层 IPv4 与 Comware7 掩码限制；路由重排与真实差异；统计总量与取消；关闭状态读取不等待配置锁。
- UI：SSH 接管单请求、统计去重与维护失效、导入跨页/丢失回复、连接弹窗和认证字段、手工终端生命周期、接口 VLAN 编辑，共 10 个定向场景。
- 前端类型/生产构建、契约生成检查、受影响包 vet、架构/文档/源码边界及差异检查。

上述 Go 包、10 个 UI 场景最终均通过。`go test -race` 按名称选择 TerminalTakeover、TerminalCapacity、ClosedDoesNotWait、ClosedTransportInvalidates，在 application 与 simulator 通过；未执行全包 race。文档离线检查覆盖 72 篇、669 个本地链接，架构检查通过。

UI 首次执行发现新增用例使用了错误的 tab 角色和非唯一统计定位；修正测试定位后两例通过，其余八例首次通过。后端新增统计用例最初使用了缺少设备 ID 的 fixture，改为有效领域数据后通过。以上不隐去失败记录。

没有连接真实设备，没有执行全量 UI、完整系统兼容、长时间负载或原生窗口验收。真实设备自动写入、保存、清空仍关闭。

## 交付与清理

Windows x64 Wails 桌面构建成功。打包脚本验证源码审阅包与便携包的 CRC 及每个 SHA-256 项，之后按精简交付策略删除可重建源码包和审阅 EXE。

| 保留文件 | 字节 | SHA-256 |
|---|---:|---|
| `build/bin/NetWorkbench.exe` | 17220096 | `75faece34531f097ff3f78cd40dacc81f3ab2feb32110258693704773fbfd88d` |
| `build/release/NetWorkbench-0.2.0-review.35-windows-amd64-portable.zip` | 7107063 | `5cafaac512cc4a4f839ffd491e8d76937a4a10a0e89caf7d4c6914ab0e9ab605` |

执行 `clean_workspace.ps1 -Apply -DevelopmentCache -RuntimeOnly`，删除约 **150.40 MiB**：review.34 便携包、明确命名的审阅数据库、测试结果/报告、node_modules、dist、本轮审阅 EXE 和源码审阅 ZIP。大部分是本轮构建与回归产生的可重建数据，此数字不代表源码缩减量。

清理后、提交前工作区约 **38.15 MiB**，其中当前交付目录 23.26 MiB、本地资料 10.25 MiB、Git 2.76 MiB。用户设备数据与本地资料保留，未清除全局工具链/浏览器缓存。再次开发需恢复 npm 依赖并构建前端。

开始实施时本地和远端已只有 main，工作树无其他分支成果需要合并；本轮提交仍直接进入 main。
