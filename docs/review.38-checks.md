# review.38 定向验证记录

日期：2026-12-01。使用虚构设备与独立模拟数据库；没有连接现场设备。本轮按影响范围验证，不执行完整测试矩阵。

## 已完成的定向验证

- `go test ./internal/domain ./internal/adapters/comware ./internal/application ./internal/bridge ./cmd/review` 通过；相关包 `go vet` 通过。
- 描述回归覆盖 Comware 5/7 的末尾普通空格、Unicode 空白、纯空白、保留前导空格，验证输入不变、规范化意图归档/摘要一致、设备读回/保存成功及重复计划无差异。
- 请求回归覆盖符合领域预算且超过 1 MiB 的意图，以及超限尾随空白、额外 JSON、格式错误。桥接回归验证不暴露内部字段、不变更原摘要或共享可变集合。
- 生成契约、Go/前端架构、源码清单的两项 Python 回归、文档链接检查通过。
- 前端 Prettier、Vue 类型、Playwright 测试辅助类型、Vite 构建通过。主 JS 193.01 kB、终端惰性 JS 373.89 kB（Vite 十进制未压缩报告）；本轮主要优化运行数据流，并未显著缩小静态 JS。
- Playwright **20/20 通过**：transport、planning-resources、refactor、stability、capabilities 共 16 项；workflows 中系统保存、接口编辑、清空重启、迟到计划响应 4 项。原有未编辑的含引号/超长描述仍允许修改其他字段。
- 当前 Wails Windows x64 生产构建通过，使用已验证的前端产物；未再次执行完整 Full 构建或完整浏览器矩阵。

## 有界响应示例

同一组内部对象，比较完整领域结构与精简界面投影的 JSON 字节数：

| 合成样本 | 完整结构 | 界面投影 |
|---|---:|---:|
| 一个接口和两段未建模配置 | 5143 B | 474 B |
| 64 组完整 VLAN 意图、一个固定展示步骤 | 1241283 B | 364 B |

第二行特意固定展示步骤以隔离重复 Intent 的代价，真实大计划的命令/差异仍随规模增长。此数据证明已移除重复/无消费者字段，不代表整体进程峰值内存、真实网络吞吐或所有计划都获得同样比例。内部完整证据、执行校验与加密存储不删减。

## 交付和清理

当前 Wails 程序已编译，源码/便携 ZIP 的 CRC 与每个文件 SHA-256 校验通过。保留 `build/release/NetWorkbench-0.2.0-review.38-windows-amd64-portable.zip`（7132414 字节，约 6.80 MiB），删除重复独立 EXE、源码审阅 ZIP 和 review.37 旧便携包。当前便携 ZIP 的 SHA-256 为 `eaf63732ddbd996ed019083e562819efab991ada23f217170e92faa09aa3a4be`。

执行 `clean_workspace.ps1 -Apply -ArchiveOnly -DevelopmentCache`，清理前核对进程退出、绝对路径和当前 EXE/ZIP 哈希一致。删除 4 个明确的审阅测试数据目录、截图/日志/HTML 报告、生成绑定、Python 缓存、node_modules 和 dist；删除后再次验证保留 ZIP 的 CRC/逐文件哈希及私有路径排除。

- 清理阶段：227617593 → 35929396 字节，实际删除约 **182.81 MiB**，包含本轮新建的构建/验证产物。
- 从本轮开始计算：185718682 → 35929396 字节，约 **177.12 → 34.26 MiB**，净减少约 **80.7%**。统计包含 `.git` 和所有本地资料；文档补记和 Git 提交会带来少量增长。
- `local-only` 仍为 25544372 字节，清理未修改其内容。未删除未知来源的用户数据库，没有抹除 Git 提交历史。
- 清理后开发需先 `npm ci`、`npm run build`；界面验证再编译 cmd/review。直接运行时解压保留的便携 ZIP。保留 local-only、本地用户数据、源码和 Git 历史；旧格式不增加迁移或兼容层。设计与边界见 [界面读模型与请求一致性](50-presentation-request-consistency.md)。
