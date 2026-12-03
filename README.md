# NetWorkbench · 网络配置工作台

本地优先的 Windows 网络工程师工具，通过 Console 串口或 SSH 读取设备。Comware 5/7 提供配置规划与模拟闭环；新增华为 VRP 5/8、锐捷 RGOS 11/12 只读试验适配。

**当前版本：0.2.0-review.39，可构建的桌面审阅版。** 已实现应用程序、加密存储、连接层、Comware 资源规划、普通变更、清空重开局、模拟设备、界面与自动化测试。**真实设备认证组合仍为 0**：MSR3610-X1-DP、S5120-28C-EI 的完整固件与现场测试尚缺，真实设备自动写入、保存和清空保持关闭。模拟器可完整演练这些操作。

## 运行与审阅

双击根目录 `Build-Portable.cmd`，或执行 `./scripts/build-portable.ps1`，即可验证、编译并生成 Windows x64 绿色便携版（构建机器需要下述工具链）。输出 `build/release/NetWorkbench-0.2.0-review.39-windows-amd64-portable.zip`；同时保留含完整源码的审阅 ZIP。

解压便携 ZIP 到可写目录，双击 `NetWorkbench.exe`。随包 `portable.txt` 将数据和浏览器缓存定位到 EXE 旁的 `data/`；无需安装本程序或管理员权限。目标电脑需要 Microsoft Edge WebView2 Runtime，不需要 Go、Node、Python；本包不捆绑或自动安装运行时。跨电脑/用户迁移使用加密备份导出导入。

便携包包含独立用户指南、许可证及 SBOM；源码审阅 ZIP 另含架构、命令参考、测试源码和验证摘要。两类发布包均排除部署资料、数据库、截图、日志和开发缓存。

1. 启动程序，在环境选择页点击“载入演示环境”。已有演示设备会复用，不重复创建。
2. 选择交换机或路由器，读取配置；编辑系统名、接口、VLAN 或路由。
3. 审阅目标、字段差异、命令顺序和影响，执行后在历史中分别查看生效、验证、保存状态。
4. 在“重新开局”中演练主备启动配置清空、重启、默认状态检查，再单独生成新开局计划。

**从模拟环境进入真实设备：** 点击左侧“真实设备”或横幅“切换到真实设备”；没有档案时点击“添加真实设备”，默认 SSH，也可选 Console。左下角“返回环境选择”随时回到首页。切换保留已有连接、手工会话与历史。

真实设备默认“自动识别”：连接后读取版本，识别 Comware 5/7、VRP 5/8 或 RGOS 11/12，保存并显示版本信息。仍保留手动指定分支，实际版本不匹配时停止采集；未知版本不套用相近模板。模拟设备需指定场景分支。华为/锐捷的自动化仅采集原文、运行固定查询，尚无结构化修改/保存/清空；六分支均可独立使用手工终端。

review.22 增加按端点启用的旧设备 SSH 兼容选项，指纹探测和连接使用同一配置，仍强制核对主机指纹；通用“配置检查”继续支持多台 Comware 5/7 的 IPv4/DHCP/路由和 NAT 回程风险检查，不绑定单位业务。六系统现有 542 项命令参考。当前存储与备份已更新为 SQLite v13 / NWBK10，见 [SSH 兼容说明](docs/34-ssh-legacy-compatibility.md)与[配置检查](docs/33-config-review.md)。

**已内置基础手工终端。** 在“手工终端 → 打开手工终端”中通过 SSH/Console 直接登录并输入命令，支持控制键、ANSI/VT、搜索、复制及粘贴审阅。采用 xterm.js，参考 Tabby 等开源终端；无需安装 PuTTY。手工会话独占设备，关闭后重新连接并采集。真实手工输入已开放，自动化写入仍独立认证；功能、边界与验收见 [本轮交付](docs/18-manual-terminal.md)。

review.39 将新开局凭据与计划改为原子保存，拒绝清空混入配置意图；修复 Windows 数据目录权限预检、跨设备 DHCP 静态绑定漏报。接口编辑限制直接消费后端原因，配置原文支持原页重试；库存按加密摘要分页、详情按需读取，减少原文解压分配。当前 SQLite v13 / NWBK10，仅接受当前格式或新空目录，不迁移旧应用格式。见 [当前设计](docs/51-inventory-bootstrap-consistency.md)、[维护规范](docs/35-project-maintenance.md)和[本轮验证](docs/review.39-checks.md)。

## 开发

验证工具链为 Go 1.27.3、Node 24.18.0、npm 11.16.0；锁定 Vue 3.5.45、TypeScript 6.0.3、Vite 8.3.7、Wails 2.17.1。TypeScript 7 与当前 vue-tsc 的实际构建接口不兼容，迁移记录见 review.19 审阅。Python 3.13 仅用于文档检查与发布打包。

```powershell
./scripts/build-portable.ps1
```

仅审阅 UI 可运行本地模拟服务（仅回环地址，不提供真实设备访问）：

```powershell
./build/bin/NetWorkbench-review.exe --data-dir ./runtime-data/review
# 在浏览器打开 http://127.0.0.1:47831
cd frontend
npm test
```

测试默认使用本地模拟器、回放字节流和回环 SSH 服务，不连接真实路由器或交换机。详细命令见 [开发指南](docs/12-development.md)。

## 审阅入口

| 文档 | 内容 |
|---|---|
| [库存与开局一致性](docs/51-inventory-bootstrap-consistency.md) / [验证](docs/review.39-checks.md) | 原子计划、目录预检、DHCP 跨设备冲突、摘要分页、界面适配与清理 |
| [界面读模型与请求一致性](docs/50-presentation-request-consistency.md) / [验证](docs/review.38-checks.md) | 描述规范化、请求预算、令牌恢复、只读 DTO 与精简清理 |
| [DHCP 与前后端契约](docs/49-dhcp-review-contract.md) / [验证](docs/review.37-checks.md) | 地址范围摘要、用户类池语义、静态绑定、区间检索、接口适配与清理 |
| [本轮规划与资源预算](docs/48-planning-resource-budgets.md) / [验证](docs/review.36-checks.md) | 完整快照门槛、接口能力契约、规划读模型、连接与导入预算 |
| [审阅总览](docs/00-review.md) | 本次交付与关键决策 |
| [本轮通用配置检查](docs/33-config-review.md) | 多设备地址、DHCP、路由、版本、NAT 回程和报告导出 |
| [项目维护规范](docs/35-project-maintenance.md) | 模块边界、界面规范、文件收录、定向验证与清理 |
| [前轮规划与提示符审阅](docs/32-planning-prompt-review.md) | 规划资源开销、锐捷提示符修复、端口模式差异、验证与清理 |
| [前轮依赖与终端审阅](docs/31-runtime-terminal-review.md) | 核心更新、技术取舍、终端缓冲/唤醒/关闭修复和清理 |
| [前轮状态与脱敏审阅](docs/30-baseline-redaction-review.md) | 规划基线失效、脱敏开销、DHCP/地址借用版本边界及清理 |
| [前轮连接与采集审阅](docs/29-connection-collection-review.md) | SSH 建立超时、启动文件去重与分配、接口 IP 版本边界 |
| [前轮资源与重置审阅](docs/28-resource-reset-review.md) | 默认状态、VLAN 依赖和名称恢复、资源分页 |
| [前轮保存与命令审阅](docs/27-persistence-command-review.md) | 保存校验和快照复用、VLAN 恢复、数字掩码、规划/界面性能与清理 |
| [历史版本与证据](docs/14-release-notes.md) | 历次改动、详细审阅和验证记录入口 |
| [手工终端实现](docs/18-manual-terminal.md) | 前轮开源借鉴、实际功能与验收边界 |
| [手工命令参考](docs/manual-command-reference.md) | 六系统 542 项分支条目；视图、型号/版本范围和来源逐条可查 |
| [前轮模块化审阅](docs/16-modularity-review.md) | 应用职责、可选驱动接口、依赖检查 |
| [多厂商审阅](docs/15-multivendor-review.md) / [命令目录](docs/command-catalog.md) | 六个系统分支、16 个型号/系列候选与扩展路线 |
| [实现与需求对照](docs/11-implementation.md) | FR-01～FR-13 的源码、可用能力、限制 |
| [完成进度](docs/STATUS.md) | 实现与验收分列的唯一状态台账 |
| [系统架构](docs/03-architecture.md) | 实际目录、依赖方向、扩展规则 |
| [验证记录](docs/review-checks.md) | 构建、后端、界面、安全检查证据 |
| [用户指南与部署](docs/13-user-guide.md) | 手工终端、自动化只读、模拟、备份迁移、故障处理 |
| [设备兼容性](docs/08-compatibility.md) | 两台目标设备、固件缺口与认证边界 |
| [调研依据](docs/01-research.md) / [来源](docs/references.md) | 前序开源/商用方案及厂商资料 |
| [需求](docs/02-requirements.md) / [适配契约](docs/04-adapters.md) | 功能范围和设备差异 |
| [变更引擎](docs/05-change-engine.md) / [重置](docs/06-reset-bootstrap.md) | 生命周期和恢复 |
| [数据](docs/07-data-security.md) / [路线](docs/09-roadmap.md) / [验证矩阵](docs/10-validation.md) | 数据设计、后续认证与发布门槛 |

`domain/application/ports` 不依赖 Wails、SQLite、SSH 或厂商；Vue 从后端获取查询目录，不编译写命令；设备差异位于适配器，真实传输与模拟器分别实现同一端口。架构和命令文档漂移检查纳入构建。

Git 远端为 `sck03/Net-tool`，主分支为 `main`。项目对外许可证尚未选择，第三方许可见 [组件说明](THIRD_PARTY_NOTICES.md)。部署材料统一保存在被忽略的 `local-only/`；`work/`、`runtime-data/`、构建产物及测试截图均不进入 Git 或源码包。提交前运行 `python scripts/check_repository.py` 检查暂存区；`.gitignore` 不会自动移除已跟踪文件。

更新：2026-12-01（Asia/Shanghai）。
