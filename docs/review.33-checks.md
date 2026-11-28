# review.33 定向验证与清理记录

日期：2026-11-28（Asia/Shanghai）；版本：0.2.0-review.33。仅运行受影响模块和相邻场景，未执行完整测试矩阵。设计见 [重连与状态恢复](45-reconnection-state-recovery.md)。

## 已执行验证

- Go 定向回归通过：SQLite 取消后重连的外键/超时/同步设置、特殊字符目录、端点释放、库存删除/恢复事务、快照归档/来源、模拟多账号保存/未保存重启/重置、模拟会话回收、开局与保存结果、旧 schema 拒绝和备份恢复。运行范围为 storage、simulator、application 中对应 Test 名称，未运行 `go test ./...`。
- 针对取消重连、库存删除、模拟认证与缓存回收的 `-race` 通过；storage、simulator、application、ports 的 `go vet` 通过。
- 首组 Playwright：inventory、connection-regressions、reconciliation、lifecycle、stability、resilience 当时已有的场景，共 31 项通过。
- 终端补充验证：按 terminal/slow device action 筛选 performance、recovery、resilience 共 8 项通过（其中 3 项为修改调度后复验）；另执行已入队 5000 字节粘贴在读重试期间不截断的回归 1 项通过，以及双终端切换/关闭后的会话保留回归 1 项通过。共 38 个不同 UI 场景、41 次成功执行，未运行整个前端套件。
- `npm run format:check`、`npm run build`（含 vue-tsc）、生成桥接契约检查、命令目录检查、Go/前端架构检查、公开源码清单 Python 两项回归通过。
- Windows Wails 桌面和模拟审阅服务编译通过；本轮使用新建、隔离的 v11 审阅数据库验证。

主要回归覆盖：丢失创建响应不重复创建，丢失编辑响应精确核对字段，编辑回读失败不误删，凭据解除引用的接受/拒绝同步，终端同游标恢复与三次重试上限，不重放输入，跨设备忙碌隔离，阶段/步骤/影响展示，原有挂接和游标恢复。

## 资源与产物

前端主脚本 186.74 kB（gzip 66.59 kB），终端异步脚本 373.89 kB（gzip 约 97.47 kB）。终端仍按需加载，多个会话平均共享 5000 行回滚预算；没有用此预算替代进程内存实测。原有后台字节缓冲、每次输入/读取上限和空闲退避继续有效。

桌面程序及便携包已生成，打包校验通过：ZIP CRC、包内每个文件的 SHA-256。便携包大小 7,086,894 字节（约 6.76 MiB），SHA-256 为 `454c770cfa3a93ed89c2d137d6f6a0314866a5e4d9feea397da790e5a70ea84c`。依赖清单包含 111 项组件和 96 份许可文件。

已执行 `clean_workspace.ps1 -Apply -DevelopmentCache -RuntimeOnly`，项目内删除约 **193.46 MiB**，清理后、提交前文件内容合计 **39,477,381 字节（约 37.65 MiB）**，包含约 10.25 MiB 私有 local-only 与约 2.40 MiB Git 数据；不将这些保留内容计作应用体积。193.46 MiB 包含本轮验证与打包新产生的临时产物，不等于相对任务开始时目录大小的净减少。

已清理旧 review.32 包、analysis/review33 审阅程序及数据库、测试截图/报告/日志、前端 node_modules/dist、Python 缓存，以及当前可重建的审阅 EXE/源码 ZIP。保留最新桌面 EXE、便携 ZIP、SHA256SUMS/SBOM、源码与依赖锁文件、私有资料。默认桌面数据、用户 data/ 和未知目录不作为清理对象；以后开发先运行 `npm ci` 和 `npm run build`。

系统 Temp 下两份本轮诊断目录合计 20,958 字节，删除命令被自动审批以 `blocked by policy` 拒绝，没有返回更具体原因，已保留且未改用其他工具绕过。项目内清理已完成。

## 验证边界

未执行真实交换机/路由器访问、自动写入认证、USB 串口、原生窗口交互、跨 Windows 版本、干净安装与长时 RSS/吞吐验证。生产验收矩阵继续开放。旧应用数据格式拒绝而不迁移，应用启动不删除用户库；仅清理用途已确认的测试数据。远端 CI 由推送触发，本地验证结果不代表远端运行结果。
