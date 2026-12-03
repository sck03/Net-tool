# 开发、构建与扩展

版本：0.2.0-review.39。工具链 Go 1.27.3 / Node 24.18.0 / npm 11.16.0 / Python 3.13.3。运行发行 EXE 不需要开发工具。架构和前端维护要求见 [项目维护规范](35-project-maintenance.md)。

## 构建和检查

日常修改按受影响模块定向验证。推送/PR 的 `verify-source.yml` 执行仓库边界、文档、架构、前端、核心 Go 回归及受影响包测试、关键 UI 生命周期回归和审阅服务构建；`verify.yml` 的完整桌面与 UI 测试改为手动触发。下方 `build.ps1` 执行 Go 与构建检查，浏览器全量测试另行运行，不能把基础 CI 通过描述为完整发布验收。

```powershell
./scripts/build.ps1
./scripts/build.ps1 -Package
./scripts/build-portable.ps1
# 默认输出被现有进程占用时，可独立构建而不中断原会话：
./scripts/build.ps1 -OutputDirectory build/review9 -Package
```

脚本优先使用 PATH 中的 Go，也可通过参数指定；本机可复用 go.mod 指定的共享 toolchain 缓存，不再复制到工作区。源码和便携包不携带工具链。构建依次执行 npm ci、Prettier、类型检查、前端构建、模块校验、选定范围的 Go 测试/vet、架构/文档检查、Wails CLI 打包，最后生成 ZIP、SBOM 与校验和。CLI 版本从 go.mod 中的 Wails SDK 读取，CI 的 Go 版本同样读取 go.mod，升级只改依赖清单。

便携 ZIP 仅保留程序、许可证/SBOM 与独立用户指南；完整审阅材料仍在源码 ZIP。用户指南由 docs/13-user-guide.md 派生，移除未打包材料的本地链接。打包检查 CRC 与逐项 SHA-256，不将历史截图和日志重复装入运行包。

Wails 使用 `-webview2 error`，缺运行时时提示，不自动联网安装。前端资源内嵌 EXE。图标重新生成可选执行 `python scripts/generate_icon.py`（Pillow 仅图标开发使用）。

```powershell
cd frontend
npm ci
npm run build
cd ..
go test . ./cmd/... ./frontend ./internal/...
go vet . ./cmd/... ./frontend ./internal/...
go run ./cmd/contract -check
go mod verify
python scripts/check_architecture.py
python scripts/check_docs.py
go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 -show verbose ./...
cd frontend
npm audit --registry=https://registry.npmjs.org
```

测试不访问真实设备。Full 验证也使用上述显式源码包范围；build.ps1 为 work 建立独立模块边界，防止 Wails 内部扫描临时工具链。优先复用 Go 缓存或已安装工具链。桥接签名/DTO 修改后运行 `go run ./cmd/contract`，提交生成文件；生成及检查需要 frontend 已安装锁定的 npm 依赖。

## 界面验证

```powershell
./build/bin/NetWorkbench-review.exe --data-dir ./runtime-data/review
# 另开终端
cd frontend
npx playwright install chromium
npm test
# 如果默认端口已有审阅服务，另启 --listen 127.0.0.1:47832，并设置：
# $env:REVIEW_URL='http://127.0.0.1:47832'
# $env:REVIEW_EVIDENCE_DIR='test-results/evidence'
```

审阅服务只接受回环 IP，校验 Host/Origin 和随机 token，拒绝 SSH/串口档案、网络探测。它不是远程管理 API。真实设备只通过桌面入口连接，审阅数据目录与默认桌面目录隔离。

截图默认写入 `frontend/test-results/evidence/`；需要临时保留时设置 `REVIEW_EVIDENCE_DIR` 到被忽略的独立目录。通用文档只记录验证范围与结果，不提交原始截图、日志或现场资料。

桌面热更新使用固定 Wails CLI 的 `dev` 命令，需要 WebView2。UI 使用 `window.go.bridge.App`，审阅服务调用相同 App 方法；没有另一套前端假数据逻辑。

## 新设备与新资源

1. 在 [领域模型](../internal/domain/model.go)增加明确字段、约束和删除语义。省略代表不管理。
2. 加入官方依据与查询样本，原文留存；未知字段不能构造成默认值。
3. 实现最小 patch、依赖检查、幂等与读回验证；扩展模拟器或会话回放及失败测试。
4. UI 仅产生 Intent，不拼 CLI；执行架构检查。
5. 型号/固件/模式/通道/操作独立认证，再修改写入门槛。

新厂商先实现只读 `ports.Driver` 并在 `bootstrap` 组装。需要配置规划时增加 `ChangePlanner`，保存时增加 `ConfigPersister`，清空时增加 `ResetDriver`；不为未实现能力添加空方法。接口存在不等于认证通过，仍须遵守能力门槛。内部驱动 API 主版本为 4（规划只接收结构化快照），接口变化需更新目录和架构说明。新传输实现 `Connector/Session`；未来 NETCONF 应设计协议适用的业务端口，不将事务强行转换为 CLI。

驱动注册集中在 `bootstrap.Drivers()`，目录导出器消费同一注册表的 ReadCommands/Version。新增自动识别签名更新 `commands/identify.go`，探测策略实现 `ports.PlatformDetector`；只有明确拒绝且回到提示符才返回 `domain.ErrCommandRejected`。补齐反例、分支隔离与连接测试，再更新 profiles 驱动版本并生成文档。

CLI 基准：`go test ./internal/session/cli -run '^$' -bench BenchmarkExecuteLargeConfiguration -benchmem -benchtime=1x -count=3`。回放不能替代端到端吞吐、原生进程内存或长时稳定性验收。

局部规划基准：`go test ./internal/adapters/comware -run '^$' -bench BenchmarkPlanSparseChange -benchmem -count=3`。分别使用 48/512 接口、4094 VLAN，执行系统名或单接口描述修改；快照准备不计时，不包含采集、持久化、桥接和渲染。规划的局部结果表不能写回原观测，删除依赖仍需考虑未修改接口。

review.12 VLAN 规划基准：`go test ./internal/adapters/comware -run '^$' -bench '^BenchmarkPlanTrunkVLANs$' -benchmem -benchtime=10x -count=3`。48 端口分别添加偶数、移除奇数 VLAN，覆盖集合与离散命令分批；不包含设备 I/O、存储或 UI。输入准备不计时。

review.11 的分片基准：`go test ./internal/session/cli -run '^$' -bench '^BenchmarkExecuteFragmentedConfiguration$' -benchmem -benchtime=20x -count=3`。同一份 64 KiB 配置分别按 64/4096 字节交付，包含会话建立与回放副本，数据文本准备不计时。必须同时保留大分片结果，不能只用小分片收益代表全部现场链路。

历史读取基准：`go test ./internal/application -run '^$' -bench '^BenchmarkSnapshotHistory$' -benchmem -benchtime=3x -count=3`。使用 120 条、每条 128 KiB 原文的加密快照，排除建库/写入，包含 SQLite、解密及 JSON 摘要投影。当前列表最多 30 条，完整历史仍保存在库中；不要把累计分配当作常驻内存。

Devices(cursor) 每次返回最多 100 条 DeviceSummary；Device(id) 才读取端点与保护设置。Snapshots 返回 SnapshotSummary。库存和历史共享存储层的有界分页，生产端口不再提供无消费者的 Records 全量迭代器。扩展列表字段需同步 Go、TypeScript 与隐私回归，不恢复完整对象作为列表 DTO。

`go test ./internal/architecture` 用语法解析检查所有生产 Go 文件的依赖，含非当前平台文件；新增模块或依赖时同步显式规则并审阅方向。`python scripts/check_architecture.py` 单独只检查前端命令与审阅认证范围，完整架构检查需两者一起运行。应用职责文件和现存外围耦合见 [架构](03-architecture.md)。

## 数据与恢复

当前 `user_version=13`，只接受当前格式或新空目录。History 按类型/设备/序号分页；id 为空表示全部设备（含已删除档案），cursor 首页为空，返回 items/next。JobSummary 不含事件字段，JobEvents(id, after) 返回最多 50 条事件及 next/total，after 为已读取序号。Connect/Collect/Snapshot 返回 SnapshotView，不含原文字段；SnapshotSource 解密指定来源或其同快照引用。Sessions 只返回活动连接或手工租约，缺席表示未连接。NWBK10 验证事件顺序、完整快照来源及身份唯一性；恢复仅进入空库，完成结果保留、中断结果未知。见 [当前契约](03-architecture.md)。

备份基准：`go test ./internal/storage -run '^$' -bench BenchmarkBackupExport -benchmem -benchtime=3x -count=3`。100 条各 64 KiB，包含加密存储读取和 Argon2id，不含建库。固定查询 RunQuery 返回结果 ID 和首个 TextPage，QueryPage 按 ID 读取后续页，ReleaseQuery 释放结果；前端每次只持有一页。手工 Open/Read/WriteTerminal 契约独立。

检查点先落盘再写设备；最后记录写失败时，JobSummary.recordPending 表明本地结果待落盘，UI 继续低频读取并在后台写入恢复后更新显示，磁盘保留最后检查点。下次启动进入恢复检查。取消不撤销已发送命令，未知结果不自动重试。

本机具备 GCC，可使用 `CGO_ENABLED=1` 运行 `go test -race ./internal/...`。各轮结果分别保存在 [验证记录](review-checks.md)，历史日志不替代当前版本验证。

## 绿色便携版脚本

双击根目录 [Build-Portable.cmd](../Build-Portable.cmd)，或执行 [build-portable.ps1](../scripts/build-portable.ps1)。它复用 build.ps1 的完整检查和构建流程；任一步失败即停止。构建机需要 Windows x64、Go 1.27.3、Node/npm、Python 3；首次构建需要下载锁定依赖，脚本不自动安装工具链。CMD 的执行策略参数只作用于该 PowerShell 进程。

package_release.py 从 domain.Version 读取版本，生成含源码的审阅 ZIP 和仅运行文件的 `*-portable.zip`，验证 ZIP CRC 与逐文件 SHA-256。便携包包含 portable.txt、独立使用说明、许可与 SBOM；发布记录位于源码审阅 ZIP，不含开发依赖、工具链或用户数据。目标机器只需 Windows x64 和 WebView2。只读目录启动会报错，不静默回退到用户目录。

`-OutputDirectory` 只允许项目 build 下的子目录；Wails 先使用唯一临时文件名，再移动到该目录，审阅服务也构建到同一目录。单独打包时传 `python scripts/package_release.py --bin-dir build/review9 --go <go路径>`。不需要停止其他输出目录中的旧进程。

工作区清理时核对绝对路径、用途和进程占用，直接删除已明确废弃的构建副本、审阅测试库、截图和日志；不再将已确认无用的产物累计到 `pending-delete/`。现场资料只放 `local-only/`，未知用户数据保留。发布包文件由 `scripts/source_manifest.py` 选择，提交前运行 `python scripts/check_repository.py`。

review.17 采集基准：`go test ./internal/adapters/comware -run '^$' -bench '^BenchmarkCollectTrunkConfiguration$' -benchmem -benchtime=20x -count=3`，48 个允许全 VLAN 的端口，包含运行状态解析、主备共用启动文件及指纹计算，排除真实传输/存储。SSH 三阶段超时测试每轮约 15 秒（子用例并行）；测试服务端的 25 秒关闭仅为失败兜底。

review.18 脱敏基准：`go test ./internal/bridge -run '^$' -bench BenchmarkRedactSharedConfiguration -benchmem -count=3`；约 232 KB running/main/backup 相同配置。当前模糊测试检查结构和幂等性：`go test ./internal/session/cli -run '^$' -fuzz FuzzRedactPreservesStructure -fuzztime=10s`，另用独立厂商凭据样本验证秘密移除，避免复制同一正则作为判断依据。基线失效覆盖应用故障回归及 `frontend/tests/baseline.spec.ts` 刷新后恢复流程。

review.19 终端基准：`go test ./internal/session/terminal -run '^$' -bench BenchmarkBufferedOutput -benchmem -count=3`，分别覆盖 32 KiB 和 1 MiB 积压，每轮确认/补入一页。TypeScript 7.0.2 与当前 vue-tsc 缺少 lib/tsc 导出而构建失败，锁定 6.0.3；Wails 3.1 已稳定但本轮未迁移桌面 API，详见 [技术评估](31-runtime-terminal-review.md)。

## 定向验证与共享工具链

`./scripts/build.ps1 -Package -Validation Targeted` 运行 application/storage/audit/cli/bridge 与架构回归和 vet，再检查文档/目录并构建。默认 Full 保留完整 Go 检查；Playwright 按变更选择文件。`-GoBinary` 可指定 Go，否则优先 PATH，再使用 go.mod 指定的共享 toolchain 缓存；构建不依赖 work/toolchain 副本。`./scripts/clean_workspace.ps1` 默认预览已知旧产物；显式 `-Apply` 才删除，`-KeepToolchain` 可明确跳过工具链副本，保留当前程序、依赖及现场资料。本轮执行结果与清理记录见 [全量验证记录](review.36-checks.md)。

bridge/contract_test.go 对照前端方法/参数及 Plan、Job、Snapshot DTO；TypeScript 在调用点推断参数和结果。新增 API 修改桥接、shared/api.ts 和 review 允许表，再从仓库根运行 `go run ./cmd/contract`，不要手改 generated-contract.ts。

review.30 的基础 CI 在生命周期、恢复和边界回归中加入 `tests/stability.spec.ts`。本地按变更使用 `--grep` 选择场景，完整前端测试按发布需要手动触发。终端先调用 AttachTerminal(id, clientID, recoverOnly)，后续 Read/Write/Resize/Close 携带 epoch；回复丢失时只能以同一 clientID 恢复，不重发输入。SnapshotSource(id, source, page) 返回有界分页对象。新增状态在 `internal/domain/statuses.go` 定义，运行契约生成器，避免手写另一份前端状态枚举。

清理开发缓存：完成编译和打包后可运行 `./scripts/clean_workspace.ps1 -Apply -DevelopmentCache`。会删除旧包、审阅测试数据和前端依赖/构建缓存，保留当前 EXE、ZIP、锁文件与源码。再次开发先在 frontend 运行 `npm ci` 和 `npm run build`，再执行 Go 编译或契约检查。详细变更和实测见 [review.33 设计](45-reconnection-state-recovery.md)及[验证](review.33-checks.md)。

需要精简为运行交付时，完成便携打包后执行 `./scripts/clean_workspace.ps1 -Apply -DevelopmentCache -RuntimeOnly`：额外删除可重建的审阅 EXE 和当前源码 ZIP，仅保留桌面 EXE、便携 ZIP 与其校验和。重新运行浏览器回归前需恢复依赖、前端构建并编译 cmd/review。

新建调用必须使用 `SaveDevice(device, requestID)`，requestID 为一次创建流程固定的 32 位十六进制字符串；编辑传空串。前端 Device(id) 返回可空结果，只有 null 表示已确认不存在，不要把网络/数据库错误映射为不存在。修改此契约后执行 `go run ./cmd/contract`，不保留旧签名适配层。当前数据库版本 11、备份 NWBK10；旧测试库应清除并重新生成，真实用户数据不由启动流程自动删除。

review.35 定向 UI 回归以 `takeover-stats.spec.ts` 为入口，并按名称选择 state-ownership/connection-regressions/workflows 的导入、认证、终端和接口场景；后端验证受影响包，race 只覆盖接管、容量和关闭状态。实际范围见 [本轮记录](review.35-checks.md)，不要求日常修改运行完整矩阵。清理脚本覆盖明确命名的 `work/analysis-review-YYYYMMDD`、`ci-review-*`、`review数字-*` 等审阅产物，不遍历删除未知数据目录。

## review.38 定向验证

`npm run typecheck` 同时检查 Vue/浏览器代码和 Playwright 辅助调用；Node 类型只配置在 tsconfig.tests.json，不进入浏览器全局类型。生成契约来自 bridge 的专用 DTO，而非内部完整证据。描述、请求预算、桥接投影的 Go 回归和受影响 UI 场景见 [本轮记录](review.38-checks.md)。

CreatePlan 请求体上限 8 MiB，普通调用 1 MiB，离线配置检查 50 MiB；超限返回 413，尾随 JSON/超限空白也被拒绝。审阅服务重启后旧令牌失效，前端提示当前请求未重试，下次显式操作重新获取；不要给写入增加透明重试。
