# 基础手工终端命令参考

由 `scripts/generate_command_catalog.py` 从后端 CommandReference 同源生成。手工终端可自由输入，本表仅辅助查找、编辑与审阅，不自动执行。

H3C 核对 S5120-EI Release 2220 与 MSR V7 R0821；锐捷核对 RG-S5750V2-L RGOS 11.4(1)B74P22 的相关分册。华为 VRP 5/8 配置参考和 RGOS 12 条目仍为待核对候选；逐条查看依据，不能外推到同主版本全部产品。所有实机认证仍为 0。

占位符必须替换。多行文本中的换行会发送命令，最后一行不自动补回车。手工操作的成功与保存由工程师核对。

## 分支覆盖

| 分支 | 固定查询 | 手工参考（含查询） |
|---|---|---|
| comware5 | 35 | 95 |
| comware7 | 45 | 116 |
| vrp5 | 24 | 81 |
| vrp8 | 24 | 82 |
| rgos11 | 25 | 86 |
| rgos12 | 21 | 82 |

条目 ID 由系统分支、分类、命令与视图生成，目录排序或新增条目不会改动既有 ID。review.7 首次由序号 ID 切换为此规则；旧 ID 仅用于历史文档，不影响保存的计划或数据库。

## H3C Comware 5 · 95 项

### comware5-fc91bb121a3a6ef4 · display version

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display version
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-37591a8594103594 · 查看当前运行配置

配置与保存 / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display current-configuration
```

包含尚未保存的修改，手工屏幕显示原文。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235508_30005_0.htm)

### comware5-9e7bcfb9f150e5df · 查看下次启动配置

配置与保存 / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display startup
```

分别核对 main/backup；不能仅凭文件存在认定已保存。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235508_30005_0.htm)

### comware5-ae7a6884270b87d1 · display interface brief

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display interface brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-adca5c490c211862 · display ip interface brief

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display ip interface brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-5e8f626e4ab7bea1 · display ip routing-table

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display ip routing-table
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-d4f8a02ad3d000ee · display ipv6 routing-table

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display ipv6 routing-table
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-cce84cbc552f9548 · display arp

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display arp
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-30797929db2d2c3b · display mac-address

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display mac-address
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-04a2ecd87d207264 · display vlan

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display vlan
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-21dfeb1e00cbd828 · display stp brief

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display stp brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-7f1d6b05daf7cd73 · display lldp neighbor brief

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display lldp neighbor brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-883a2cf71169a803 · display ospf peer

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display ospf peer
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-72c2a2f4ef1d2fff · display bgp peer

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display bgp peer
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-ba6a5caa91786b2d · display acl all

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display acl all
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-8d609a57eaa4d275 · display logbuffer

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display logbuffer
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-fdf59e037dc33951 · display clock

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display clock
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-f8222e6d9b95b8d5 · display device manuinfo

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display device manuinfo
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-c2167c0e3ae959d8 · display irf

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display irf
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-22d2e5b1168fe50a · display saved-configuration

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display saved-configuration
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-85707dc52e9d0f51 · display interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-b8c0b161340a8ea6 · display ip interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display ip interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-aa368071b785df58 · display link-aggregation summary

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display link-aggregation summary
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-efaec48e316e3077 · display link-aggregation verbose

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display link-aggregation verbose
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-6f1784b1e3f75196 · 查看 SSH 服务状态

SSH / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display ssh server status
```

还需从独立 SSH 连接验证身份与访问。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235572_30005_0.htm)

### comware5-c8a0b32ea69d5fe0 · display ssh server session

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display ssh server session
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-3b52537fba80f4d3 · display ssh user-information

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display ssh user-information
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-f20c063eb667775d · 查看 Hybrid 端口 VLAN

VLAN 与交换 / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display port hybrid
```

核对端口、PVID 和实际通过的 VLAN；标签属性仍需结合接口配置核对。不能把汇总输出当作完整配置备份。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-5b8222f3d5ed946d · 查看 Trunk 端口 VLAN

VLAN 与交换 / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display port trunk
```

核对端口、PVID 和 VLAN Passing；MSR V7 的 VLAN Passing 表示已创建且允许通过的 VLAN，不等同于完整 permit 配置列表，应结合 display this 核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-46bbec10eb146a6a · display counters inbound interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display counters inbound interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-79453769ea0b19b4 · display counters outbound interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display counters outbound interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-2bef3214c2a28a4c · display counters rate inbound interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display counters rate inbound interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-3c12f6f511540827 · display counters rate outbound interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display counters rate outbound interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-877e683a6f842b75 · 查询 DHCP Snooping 信任口

DHCP / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display dhcp-snooping trust
```

S5120-EI R2220 / Comware 5 的带连字符语法。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235534_30005_0.htm)

### comware5-c134c65575ec448c · display dhcp-snooping

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 5。

```text
display dhcp-snooping
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware5-3d1f6766a7150e31 · 修改设备名称

设备管理 / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
sysname <设备名称>
```

修改后提示符随设备改变；不会自动保存。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235510_30005_0.htm)

### comware5-0d14cec98793d276 · 信任合法 DHCP 服务器方向

DHCP / 二层以太网端口 / 二层聚合接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
dhcp-snooping trust
```

V5 手册明确支持二层聚合接口；只信任合法 DHCP 服务器方向，不应信任普通终端或另一个不提供 DHCP 的路由器。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235534_30005_0.htm)

### comware5-ed55c1a2d143ecd2 · 进入系统视图

视图与会话 / 用户视图 / interactive。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
system-view
```

不会自动进入配置模式。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235504_30005_0.htm)

### comware5-7f8cc007de1791d3 · 退回上一级

视图与会话 / 当前视图 / interactive。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
quit
```

在用户视图执行可能退出登录。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235504_30005_0.htm)

### comware5-d87b2276c98a1fda · 返回用户视图

视图与会话 / 配置视图 / interactive。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
return
```

也可使用 Ctrl+Z；不会自动保存。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235504_30005_0.htm)

### comware5-92d6c13415414301 · 查看当前视图配置

视图与会话 / 配置视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display this
```

用于核对刚修改的接口/VLAN；不是整机备份。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235504_30005_0.htm)

### comware5-1186b3d22e747f92 · 临时取消分页

视图与会话 / 用户视图 / interactive。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
screen-length disable
```

仅本会话；完整手工终端也可按空格翻页。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235504_30005_0.htm)

### comware5-070fd15b17e45ebe · 恢复当前会话分页

视图与会话 / 用户视图 / interactive。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo screen-length disable
```

恢复用户界面/用户线定义的分页设置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235504_30005_0.htm)

### comware5-2d447b070b36995d · 查看当前会话命令历史

视图与会话 / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display history-command
```

只显示设备当前用户的历史命令缓冲区，不是工作台作业历史，也不能证明配置已保存。输出可能包含之前输入的参数。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235504_30005_0.htm)

### comware5-d95d19c9fd19dcad · 查看设备快捷键

视图与会话 / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display hotkey
```

显示设备 CLI 快捷键分配；不修改键位，工作台或操作系统可能截获部分组合键。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235504_30005_0.htm)

### comware5-d4a4305c8b4ac1d4 · 交互保存当前配置

配置与保存 / 用户视图 / interactive。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
save
```

保存整个运行配置；按现场文件名/确认提示作答。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235508_30005_0.htm)

### comware5-25f5d5dbf30af70e · 进入已有以太网接口

接口 / 系统视图 / interactive。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
interface <接口类型及编号>
```

用 display interface 核对接口名称；不要照搬其他设备的槽位编号。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235516_30005_0.htm)

### comware5-bb591833673b2955 · 设置接口描述

接口 / 以太网接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
description <接口描述>
```

使用单行描述。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235516_30005_0.htm)

### comware5-25ff55c0b3844ade · 清除接口描述

接口 / 以太网接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo description
```

恢复该接口描述的缺省值，不清除其他配置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235516_30005_0.htm)

### comware5-fd21be87561d20c4 · 查看指定接口状态与计数

接口 / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display interface <接口类型> <接口编号>
```

核对实际接口类型、槽位与编号；输出用于诊断，不清零计数。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235516_30005_0.htm)

### comware5-8ea0dd19b031ec1d · 查看入方向接口速率

接口 / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display counters rate inbound interface <接口类型>
```

本 S5120-EI 手册只提供接口类型筛选，显示该类型 up 端口的最近采样间隔速率；不能添加单端口编号。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235516_30005_0.htm)

### comware5-d84aac164b7a973a · 关闭接口

接口 / 以太网接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
shutdown
```

可能切断上联或当前管理路径，先核对接口用途。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235516_30005_0.htm)

### comware5-f07dafb590b1ee25 · 开启接口

接口 / 以太网接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo shutdown
```

行政启用不代表物理链路已正常。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235516_30005_0.htm)

### comware5-174bcdccbceb0792 · 建立或进入 VLAN

VLAN 与交换 / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
vlan <VLAN_ID>
```

VLAN 范围和保留项按设备核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-9f7ddc7d5bd38492 · VLAN 名称

VLAN 与交换 / VLAN 视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
name <VLAN名称>
```

不改变成员端口。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-984e13b7d53bb0b5 · 恢复 VLAN 缺省名称

VLAN 与交换 / VLAN 视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo name
```

仅恢复 VLAN 名称，不删除 VLAN 或成员；这两份手册的缺省名称由 VLAN ID 生成。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-0cfb6f9dcd0433ca · 删除指定 VLAN

VLAN 与交换 / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo vlan <VLAN_ID>
```

不能删除 VLAN 1、保留 VLAN、动态学习或被业务锁定的 VLAN；先核对 SVI、端口与业务依赖。两份手册明确指出删除 Trunk/Hybrid 的 PVID 所指 VLAN 不会自动重置端口 PVID，不能把删除成功当作依赖已清理。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-7f70ed5d0f69d51b · 查看指定 VLAN

VLAN 与交换 / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display vlan <VLAN_ID>
```

查看指定 VLAN 的名称、类型与端口成员；接口的 PVID 和实际转发状态仍需分别核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-9849cf64c8297264 · Access 端口

VLAN 与交换 / 二层以太网接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
port link-type access
port access vlan <VLAN_ID>
```

先创建 VLAN；模式切换需核对已有配置与管理路径。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-fc3feed6a9c0231b · 恢复端口缺省链路类型

VLAN 与交换 / 二层以太网接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo port link-type
```

两份手册均恢复为 Access；Trunk 与 Hybrid 不能直接互转，需要先经过 Access。恢复模式不等于清空接口全部配置，先核对业务 VLAN、管理路径并读回。 S5120-EI R2220 另注明改变链路类型会将 loopback-detection action 恢复缺省。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-b52be3c95256fcf1 · 恢复 Access VLAN 1

VLAN 与交换 / Access 接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo port access vlan
```

两份手册均恢复到 VLAN 1；MSR V7 R0821 明确要求从其他 VLAN 回到 VLAN 1 时使用此命令，不能生成 port access vlan 1。仅改变当前端口所属 VLAN，不删除 VLAN，可能中断管理路径。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-e0b0d03ce382ea4a · Trunk 增加允许 VLAN

VLAN 与交换 / 二层以太网接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
port link-type trunk
port trunk permit vlan <VLAN列表>
```

S5120-EI R2220/MSR V7 R0821 每条最多 10 个单值或 to 范围，超出需分条；多次 permit 取并集，不替换原列表。两份手册的缺省允许列表仅 VLAN 1；切换模式后仍须读回核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-59ae35584c5606c3 · Trunk 移除指定 VLAN

VLAN 与交换 / Trunk 接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo port trunk permit vlan <VLAN列表>
```

每条最多 10 个单值或 to 范围；仅移除指定成员。先核对 PVID、上联与管理 VLAN，不默认移除 VLAN 1，也不用 all 代替明确范围。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-616bcf0c79cb3ad6 · Trunk PVID

VLAN 与交换 / Trunk 接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
port trunk pvid vlan <VLAN_ID>
```

PVID 与允许列表共同核对；两端行为需一致。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-3a1c787b65c5f03d · 恢复 Trunk 缺省 PVID

VLAN 与交换 / Trunk 接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo port trunk pvid
```

两份手册均恢复 PVID 为 VLAN 1，撤销命令不带 vlan 或编号；不改变 permit 允许列表，必须同时核对 VLAN 1 是否允许通过及对端 PVID。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-66df1e9e87e22f44 · Hybrid 增加带标签 VLAN

VLAN 与交换 / 二层以太网接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
port link-type hybrid
port hybrid vlan <VLAN列表> tagged
```

列表使用空格或 to 范围；tagged 位于列表后。多次配置取合集；先核对模式切换、已有成员和管理路径。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-baab05cae4899a56 · Hybrid 增加无标签 VLAN

VLAN 与交换 / Hybrid 接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
port hybrid vlan <VLAN列表> untagged
```

这些 VLAN 的出方向报文不带标签；不等于设置入方向 PVID。核对对端，避免混淆多个无标签业务。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-8b6f704b96bc90fa · Hybrid 移除指定 VLAN

VLAN 与交换 / Hybrid 接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo port hybrid vlan <VLAN列表>
```

只移除指定成员；不自动调整 PVID，也不保证管理路径仍然连通。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-f7be870c7fb9c189 · Hybrid PVID

VLAN 与交换 / Hybrid 接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
port hybrid pvid vlan <VLAN_ID>
```

本手册 Comware 5 缺省 PVID 为 VLAN 1。 此命令与 tagged/untagged 成员表分别配置；用 display port hybrid 核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-4c8ba9aa91635acd · 将 Hybrid PVID 重置为 1

VLAN 与交换 / Hybrid 接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo port hybrid pvid
```

撤销命令不带 vlan 或编号。S5120 手册恢复缺省 VLAN 1；MSR V7 手册明确把此撤销操作定义为设置 VLAN 1，与刚从 Access 转为 Hybrid 时继承所属 VLAN 的规则不同。成员标签表不由此重置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-7cc2d956656b07a9 · 进入 VLAN 三层接口

VLAN 与交换 / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
interface Vlan-interface <VLAN_ID>
```

仅支持三层 VLAN 接口的设备；先创建对应 VLAN。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235524_30005_0.htm)

### comware5-6dac11742e680c11 · 接口 IPv4 地址

IP 地址 / 三层接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
ip address <IPv4地址> <子网掩码>
```

先核对接口二三层能力和原地址；修改管理地址可能断线。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235533_30005_0.htm)

### comware5-0f064f4009fae185 · 接口 IPv4 数字掩码

IP 地址 / 三层接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
ip address <IPv4地址> <掩码长度>
```

S5120-EI R2220 手册列出掩码长度 0–32；不是全部地址/掩码组合均可用于业务。工作台接口规划另拒绝 /0。删除主地址前须先删除所有从地址。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235533_30005_0.htm)

### comware5-a48e22fa72756096 · 删除指定主 IPv4 地址

IP 地址 / 三层接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo ip address <IPv4地址> <子网掩码>
```

先核对完整主从地址及管理路径；不带参数的 undo ip address 会删除该接口全部 IP 地址，不能用来替代此明确目标。S5120-EI R2220 手册列出掩码长度 0–32；不是全部地址/掩码组合均可用于业务。工作台接口规划另拒绝 /0。删除主地址前须先删除所有从地址。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235533_30005_0.htm)

### comware5-840bfda27517dd08 · 添加从 IPv4 地址

IP 地址 / 三层接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
ip address <IPv4地址> <子网掩码> sub
```

sub 表示从地址；两份手册允许同接口主从地址在同一网段。动态获取/借用地址的限制依产品核对；从地址仅供手工参考，自动规划保留为未知并拒绝结构变更。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235533_30005_0.htm)

### comware5-484514b8324886e2 · 删除指定从 IPv4 地址

IP 地址 / 三层接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo ip address <IPv4地址> <子网掩码> sub
```

带 sub 精确指定从地址；先核对主从关系和业务，不省略地址、掩码或 sub。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235533_30005_0.htm)

### comware5-de4d3c0b507917b7 · 查看指定接口 IP 状态

IP 地址 / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display ip interface <接口类型> <接口编号>
```

核对主从地址、接口与协议状态；物理 UP 不等于三层业务已通。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235533_30005_0.htm)

### comware5-93a9e23e05f29687 · 接口通过 DHCP 获取地址

DHCP / 支持 DHCP 客户端的三层接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
ip address dhcp-alloc
```

S5120-EI R2220：无参数时客户端 ID 由接口 MAC 和接口名组成；空配置与出厂缺省配置的 DHCP 行为不同，不能一律推定关闭。 此命令配置客户端，不建立 DHCP 地址池；核对现有地址及管理通道，动态地址不进入静态地址自动规划。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235534_30005_0.htm)

### comware5-cf2239034bfbda74 · 取消接口 DHCP 地址获取

DHCP / 支持 DHCP 客户端的三层接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo ip address dhcp-alloc
```

S5120-EI R2220：无参数时客户端 ID 由接口 MAC 和接口名组成；空配置与出厂缺省配置的 DHCP 行为不同，不能一律推定关闭。 取消后不自动恢复旧静态地址，不等同于关闭整机 DHCP 服务。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235534_30005_0.htm)

### comware5-014b55b6c9bfa027 · 添加静态路由

静态路由 / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
ip route-static <目的网段> <子网掩码> <下一跳IPv4>
```

普通 IPv4 单下一跳；VRF、Track、VPN 等需独立语法。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235545_30005_0.htm)

### comware5-f61dbd94c66bc7ac · 删除指定静态路由

静态路由 / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo ip route-static <目的网段> <子网掩码> <下一跳IPv4>
```

指定完整目标，避免删除其他等价路由。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235545_30005_0.htm)

### comware5-1196b1c871d2c1f3 · 设置单条静态路由优先级

静态路由 / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
ip route-static <目的网段> <子网掩码> <下一跳IPv4> preference <优先级>
```

两份手册范围 1–255，出厂缺省 60；设备可能已修改缺省策略。数值越小越优先；核对主备路径和下一跳可达性，不把 preference 当作 metric。带可选属性的路由仅供手工核对，自动规划会拒绝。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235545_30005_0.htm)

### comware5-53af1e928d336b24 · 删除指定优先级静态路由

静态路由 / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo ip route-static <目的网段> <子网掩码> <下一跳IPv4> preference <优先级>
```

显式匹配已核对的前缀、下一跳和优先级；不使用 delete static-routes all。删除后核对实际选路及备用路径。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235545_30005_0.htm)

### comware5-ed4b24a49b39ca15 · 设置后续静态路由缺省优先级

静态路由 / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
ip route-static default-preference <优先级>
```

两份手册范围 1–255，缺省 60；重新配置只影响之后新增且未指定 preference 的静态路由，不追溯修改既有路由。不是单条路由设置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235545_30005_0.htm)

### comware5-6f52010ca705582f · 恢复静态路由缺省优先级

静态路由 / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo ip route-static default-preference
```

将后续未显式指定 preference 的新静态路由缺省值恢复为 60，不删除路由、不重设已存在条目的优先级。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235545_30005_0.htm)

### comware5-b4a9f1a65c09b739 · 创建动态二层聚合

链路聚合 / 系统视图起始 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
interface Bridge-Aggregation <聚合编号>
link-aggregation mode dynamic
```

核对是否已有同编号聚合、对端模式及成员速率/VLAN。本 S5120-EI 手册要求先移除全部成员才能改变聚合模式；操作会影响转发，需维护窗口和独立管理通道。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235520_30005_0.htm)

### comware5-8e8465b70eb97608 · 加入二层聚合组

链路聚合 / 二层以太网接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
port link-aggregation group <聚合编号>
```

先创建聚合接口；不可随意将管理口或不兼容端口加入。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235520_30005_0.htm)

### comware5-73492447ee8a43f5 · 移出当前聚合组

链路聚合 / 成员以太网接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo port link-aggregation group
```

不附加聚合编号；仅移出当前成员。先核对独立端口恢复后的 VLAN、STP 及管理路径。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235520_30005_0.htm)

### comware5-3bab0ede6787c32f · 恢复静态聚合模式

链路聚合 / 二层聚合接口视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
undo link-aggregation mode
```

缺省为静态聚合，不是删除聚合接口。本 S5120-EI 手册要求先移除全部成员才能改变聚合模式；操作会影响转发，需维护窗口和独立管理通道。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235520_30005_0.htm)

### comware5-46ae5d7e46fa7bb6 · 查看指定二层聚合状态

链路聚合 / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display link-aggregation verbose bridge-aggregation <聚合编号>
```

核对 Selected/Unselected、操作 Key 及 LACP 对端；创建接口不等于成员已选中。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235520_30005_0.htm)

### comware5-b87a97f24cff0478 · 查看指定聚合成员

链路聚合 / 任意视图 / read。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
display link-aggregation member-port <接口类型> <接口编号>
```

静态聚合没有 LACP 对端信息；不能据此判定链路故障。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235520_30005_0.htm)

### comware5-587ef95f00a81f50 · 开启 SSH 服务

SSH / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
ssh server enable
```

仅服务开关；仍需主机密钥、AAA、本地用户、VTY 和来源限制，不能视为完整开局。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235572_30005_0.htm)

### comware5-60228731d64fc318 · 设置 STelnet 密码认证用户

SSH / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
ssh user <用户名> service-type stelnet authentication-type password
```

只指定 SSH 服务及认证方式；本地或远端 AAA 账号、密码和 VTY 认证仍需单独配置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235572_30005_0.htm)

### comware5-9dc11ecedce650d0 · 建立本地用户

用户与权限 / 系统视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
local-user <用户名>
```

Comware 5 使用用户级别；密码需按该固件支持方式单独设置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235561_30005_0.htm)

### comware5-4ed37909225fcb24 · 本地用户权限与 SSH

用户与权限 / 本地用户视图 / write。适用研究范围：S5120-EI / Comware 5 / Release 2220-6W100。

```text
authorization-attribute level 3
service-type ssh
```

level 3 为管理级别；与 Comware 7 user-role 不同。主机密钥和 VTY 另配。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_201910/1235561_30005_0.htm)

## H3C Comware 7 · 116 项

### comware7-9be89fde7d34fc42 · display version

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display version
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-4f0db98faf15d0ea · 查看当前运行配置

配置与保存 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display current-configuration
```

包含尚未保存的修改，手工屏幕显示原文。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015615_30005_0.htm)

### comware7-6bdb4e0995adf113 · 查看下次启动配置

配置与保存 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display startup
```

分别核对 main/backup；不能仅凭文件存在认定已保存。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015615_30005_0.htm)

### comware7-bfaebff8fdf7411d · display interface brief

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display interface brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-333178842a902331 · display ip interface brief

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display ip interface brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-0b918068714b8e02 · display ip routing-table

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display ip routing-table
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-f032c9e21f3a29e5 · display ipv6 routing-table

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display ipv6 routing-table
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-38ae5de6747dc9a5 · display arp

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display arp
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-ec54ed75be36b41c · display mac-address

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display mac-address
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-e857af2c87f25d55 · display vlan

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display vlan
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-2673b314674c6f3b · display stp brief

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display stp brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-901668c044b4c689 · display lldp neighbor brief

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display lldp neighbor brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-20e5b82d0f36060f · display ospf peer

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display ospf peer
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-e452acba3fc85d3e · display bgp peer

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display bgp peer
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-cd6ce52660f6cda2 · display acl all

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display acl all
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-1c0258362efbba6e · display logbuffer

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display logbuffer
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-44b3794e72a9e6a7 · display clock

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display clock
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-476cbd15727feb9d · display device manuinfo

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display device manuinfo
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-f9a0bff68f2d41aa · display irf

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display irf
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-515e6929ac8c5a79 · display saved-configuration

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display saved-configuration
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-5e6c693db362cd40 · display interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-e28e7d037d9b54ad · display ip interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display ip interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-809181892cba78af · display link-aggregation summary

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display link-aggregation summary
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-13a979cc30c93156 · display link-aggregation verbose

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display link-aggregation verbose
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-08bdc23b6fe9e663 · 查看 SSH 服务状态

SSH / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display ssh server status
```

还需从独立 SSH 连接验证身份与访问。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015757_30005_0.htm)

### comware7-ab5317d6776d15fb · display ssh server session

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display ssh server session
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-030e038c73e8103c · display ssh user-information

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display ssh user-information
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-a88a6a84127e6693 · 查看 Hybrid 端口 VLAN

VLAN 与交换 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display port hybrid
```

核对端口、PVID 和实际通过的 VLAN；标签属性仍需结合接口配置核对。不能把汇总输出当作完整配置备份。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-80bd518520425f32 · 查看 Trunk 端口 VLAN

VLAN 与交换 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display port trunk
```

核对端口、PVID 和 VLAN Passing；MSR V7 的 VLAN Passing 表示已创建且允许通过的 VLAN，不等同于完整 permit 配置列表，应结合 display this 核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-d96971dd1d42fd2b · display counters inbound interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display counters inbound interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-24b669fa530bb71f · display counters outbound interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display counters outbound interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-e79eef2b8c963e31 · display counters rate inbound interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display counters rate inbound interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-c1913db54930637f · display counters rate outbound interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display counters rate outbound interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-1031b7f123afc0e8 · 查看拨号会话

PPPoE / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display pppoe-client session summary
```

只查询会话，不重拨；SESSION 不能证明运营商上游业务可达。

依据：R0821 命令参考核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015651_30005_0.htm)

### comware7-4b7ba09260614443 · display ospf

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display ospf
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-bbf6b7c4a33c2fa0 · display ospf interface

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display ospf interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-3e48fd1266eb57ab · display ospf lsdb

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display ospf lsdb
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-18063cd40c0f9c07 · display ospf routing

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display ospf routing
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-a4b166738c24d976 · display nat all

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display nat all
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-a7ce007c6237704d · display nat outbound

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display nat outbound
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-1f0a2267cf7659b3 · display nat session

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display nat session
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-adbffaa657122e55 · display nat statistics

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display nat statistics
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-86d0ce82bd102b12 · display dhcp server pool

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display dhcp server pool
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-4a033294753f52c1 · display dhcp server ip-in-use

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display dhcp server ip-in-use
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-66b2ce56802307ab · display dhcp server statistics

查询 / 用户/特权视图 / read。适用研究范围：H3C Comware 7。

```text
display dhcp server statistics
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### comware7-37c09e3a1365eba2 · 修改设备名称

设备管理 / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
sysname <设备名称>
```

修改后提示符随设备改变；不会自动保存。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015619_30005_0.htm)

### comware7-8bbf36facdf7b7a3 · DHCP 用户类关联选项组

DHCP / DHCP 地址池视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
class <用户类> option-group <选项组编号>
```

用户类匹配可覆盖网关和 DNS。多个类存在相同选项时按关联配置顺序匹配；避免分类重叠。修改不立即更新已有租约。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015668_30005_0.htm)

### comware7-28fda7a45b400d77 · 移除用户类选项组关联

DHCP / DHCP 地址池视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo class <用户类> option-group
```

仅撤销该类的选项关联；不清空地址池、其他用户类或所有租约。客户端需续租后核对默认网关。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015668_30005_0.htm)

### comware7-db6fd93fd4cc9639 · 进入系统视图

视图与会话 / 用户视图 / interactive。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
system-view
```

不会自动进入配置模式。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015610_30005_0.htm)

### comware7-6e3136f2e3323b6e · 退回上一级

视图与会话 / 当前视图 / interactive。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
quit
```

在用户视图执行可能退出登录。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015610_30005_0.htm)

### comware7-3ca50e615a6641b3 · 返回用户视图

视图与会话 / 配置视图 / interactive。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
return
```

也可使用 Ctrl+Z；不会自动保存。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015610_30005_0.htm)

### comware7-df7d6168b01b2fe3 · 查看当前视图配置

视图与会话 / 配置视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display this
```

用于核对刚修改的接口/VLAN；不是整机备份。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015610_30005_0.htm)

### comware7-9add2b1e3a7f0222 · 临时取消分页

视图与会话 / 用户视图 / interactive。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
screen-length disable
```

仅本会话；完整手工终端也可按空格翻页。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015610_30005_0.htm)

### comware7-709d7cb34cb5b576 · 恢复当前会话分页

视图与会话 / 用户视图 / interactive。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo screen-length disable
```

恢复用户界面/用户线定义的分页设置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015610_30005_0.htm)

### comware7-7f7bf4a18712a193 · 查看当前会话命令历史

视图与会话 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display history-command
```

只显示设备当前用户的历史命令缓冲区，不是工作台作业历史，也不能证明配置已保存。输出可能包含之前输入的参数。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015610_30005_0.htm)

### comware7-12b49403722d2e11 · 查看设备快捷键

视图与会话 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display hotkey
```

显示设备 CLI 快捷键分配；不修改键位，工作台或操作系统可能截获部分组合键。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015610_30005_0.htm)

### comware7-b8ae74af9a085581 · 查看共享命令历史

视图与会话 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display history-command all
```

本 MSR V7 手册的共享历史包含已退出用户记录，权限要求与当前用户历史不同；不外推到 S5120-EI Comware 5，也不等同于持久审计日志。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015610_30005_0.htm)

### comware7-fd7946e318d51bc3 · 交互保存当前配置

配置与保存 / 用户视图 / interactive。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
save
```

保存整个运行配置；按现场文件名/确认提示作答。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015615_30005_0.htm)

### comware7-04f2de8786adfe9f · 进入已有以太网接口

接口 / 系统视图 / interactive。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
interface <接口类型及编号>
```

用 display interface 核对接口名称；不要照搬其他设备的槽位编号。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015631_30005_0.htm)

### comware7-203d941509a0eafd · 设置接口描述

接口 / 以太网接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
description <接口描述>
```

使用单行描述。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015631_30005_0.htm)

### comware7-ee4daed9817e280e · 清除接口描述

接口 / 以太网接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo description
```

恢复该接口描述的缺省值，不清除其他配置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015631_30005_0.htm)

### comware7-796b25d5244f27f8 · 查看指定接口状态与计数

接口 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display interface <接口类型> <接口编号>
```

核对实际接口类型、槽位与编号；输出用于诊断，不清零计数。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015631_30005_0.htm)

### comware7-76e5072d8d63d98c · 查看入方向接口速率

接口 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display counters rate inbound interface <接口类型> <接口编号>
```

本 MSR V7 手册允许进一步指定接口/子接口编号；采样速率不是累计报文数，核对接口支持。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015631_30005_0.htm)

### comware7-f9d10e36e751d2ea · 关闭接口

接口 / 以太网接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
shutdown
```

可能切断上联或当前管理路径，先核对接口用途。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015631_30005_0.htm)

### comware7-30447e50edaf44f6 · 开启接口

接口 / 以太网接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo shutdown
```

行政启用不代表物理链路已正常。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015631_30005_0.htm)

### comware7-e83846c66e61aa59 · 建立或进入 VLAN

VLAN 与交换 / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
vlan <VLAN_ID>
```

VLAN 范围和保留项按设备核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-20164281dee0ee8c · VLAN 名称

VLAN 与交换 / VLAN 视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
name <VLAN名称>
```

不改变成员端口。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-c5e4c02eae850aed · 恢复 VLAN 缺省名称

VLAN 与交换 / VLAN 视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo name
```

仅恢复 VLAN 名称，不删除 VLAN 或成员；这两份手册的缺省名称由 VLAN ID 生成。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-584a2d393f46c97e · 删除指定 VLAN

VLAN 与交换 / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo vlan <VLAN_ID>
```

不能删除 VLAN 1、保留 VLAN、动态学习或被业务锁定的 VLAN；先核对 SVI、端口与业务依赖。两份手册明确指出删除 Trunk/Hybrid 的 PVID 所指 VLAN 不会自动重置端口 PVID，不能把删除成功当作依赖已清理。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-005c3875d933189c · 查看指定 VLAN

VLAN 与交换 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display vlan <VLAN_ID>
```

查看指定 VLAN 的名称、类型与端口成员；接口的 PVID 和实际转发状态仍需分别核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-d407f5b7bb41729f · Access 端口

VLAN 与交换 / 二层以太网接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
port link-type access
port access vlan <VLAN_ID>
```

先创建 VLAN；模式切换需核对已有配置与管理路径。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-6cb094cf30b89b23 · 恢复端口缺省链路类型

VLAN 与交换 / 二层以太网接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo port link-type
```

两份手册均恢复为 Access；Trunk 与 Hybrid 不能直接互转，需要先经过 Access。恢复模式不等于清空接口全部配置，先核对业务 VLAN、管理路径并读回。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-26281e58f575a15d · 恢复 Access VLAN 1

VLAN 与交换 / Access 接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo port access vlan
```

两份手册均恢复到 VLAN 1；MSR V7 R0821 明确要求从其他 VLAN 回到 VLAN 1 时使用此命令，不能生成 port access vlan 1。仅改变当前端口所属 VLAN，不删除 VLAN，可能中断管理路径。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-45a885273d1ed635 · Trunk 增加允许 VLAN

VLAN 与交换 / 二层以太网接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
port link-type trunk
port trunk permit vlan <VLAN列表>
```

S5120-EI R2220/MSR V7 R0821 每条最多 10 个单值或 to 范围，超出需分条；多次 permit 取并集，不替换原列表。两份手册的缺省允许列表仅 VLAN 1；切换模式后仍须读回核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-07cc630212e477d7 · Trunk 移除指定 VLAN

VLAN 与交换 / Trunk 接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo port trunk permit vlan <VLAN列表>
```

每条最多 10 个单值或 to 范围；仅移除指定成员。先核对 PVID、上联与管理 VLAN，不默认移除 VLAN 1，也不用 all 代替明确范围。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-58e5e57f436689cd · Trunk PVID

VLAN 与交换 / Trunk 接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
port trunk pvid vlan <VLAN_ID>
```

PVID 与允许列表共同核对；两端行为需一致。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-5270a98d5685d14b · 恢复 Trunk 缺省 PVID

VLAN 与交换 / Trunk 接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo port trunk pvid
```

两份手册均恢复 PVID 为 VLAN 1，撤销命令不带 vlan 或编号；不改变 permit 允许列表，必须同时核对 VLAN 1 是否允许通过及对端 PVID。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-21f53b4c3419ef65 · Hybrid 增加带标签 VLAN

VLAN 与交换 / 二层以太网接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
port link-type hybrid
port hybrid vlan <VLAN列表> tagged
```

列表使用空格或 to 范围；tagged 位于列表后。多次配置取合集；先核对模式切换、已有成员和管理路径。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-2c3ae53fb6e4b098 · Hybrid 增加无标签 VLAN

VLAN 与交换 / Hybrid 接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
port hybrid vlan <VLAN列表> untagged
```

这些 VLAN 的出方向报文不带标签；不等于设置入方向 PVID。核对对端，避免混淆多个无标签业务。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-c48bc3d9072f1910 · Hybrid 移除指定 VLAN

VLAN 与交换 / Hybrid 接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo port hybrid vlan <VLAN列表>
```

只移除指定成员；不自动调整 PVID，也不保证管理路径仍然连通。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-d5fb8ac0a95882d6 · Hybrid PVID

VLAN 与交换 / Hybrid 接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
port hybrid pvid vlan <VLAN_ID>
```

本手册 Comware 7 缺省 PVID 继承该端口作为 Access 时的所属 VLAN，不应一律假定为 1。 此命令与 tagged/untagged 成员表分别配置；用 display port hybrid 核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-7bdeefa99d14c6c3 · 将 Hybrid PVID 重置为 1

VLAN 与交换 / Hybrid 接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo port hybrid pvid
```

撤销命令不带 vlan 或编号。S5120 手册恢复缺省 VLAN 1；MSR V7 手册明确把此撤销操作定义为设置 VLAN 1，与刚从 Access 转为 Hybrid 时继承所属 VLAN 的规则不同。成员标签表不由此重置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-020a8dba8eb11f71 · 进入 VLAN 三层接口

VLAN 与交换 / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
interface Vlan-interface <VLAN_ID>
```

仅支持三层 VLAN 接口的设备；先创建对应 VLAN。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015642_30005_0.htm)

### comware7-f4563c62e0f239aa · 接口 IPv4 地址

IP 地址 / 三层接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
ip address <IPv4地址> <子网掩码>
```

先核对接口二三层能力和原地址；修改管理地址可能断线。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015667_30005_0.htm)

### comware7-c16782d422aa0903 · 接口 IPv4 数字掩码

IP 地址 / 三层接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
ip address <IPv4地址> <掩码长度>
```

MSR V7 R0821 手册规定普通接口掩码长度 1–31，LoopBack 为 1–32；工作台按此限制规划，不能把静态路由 /0 或 /32 的规则套到接口。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015667_30005_0.htm)

### comware7-123630b3afa2b66d · 删除指定主 IPv4 地址

IP 地址 / 三层接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo ip address <IPv4地址> <子网掩码>
```

先核对完整主从地址及管理路径；不带参数的 undo ip address 会删除该接口全部 IP 地址，不能用来替代此明确目标。MSR V7 R0821 手册规定普通接口掩码长度 1–31，LoopBack 为 1–32；工作台按此限制规划，不能把静态路由 /0 或 /32 的规则套到接口。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015667_30005_0.htm)

### comware7-5ba4c423ccd96e67 · 添加从 IPv4 地址

IP 地址 / 三层接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
ip address <IPv4地址> <子网掩码> sub
```

sub 表示从地址；两份手册允许同接口主从地址在同一网段。动态获取/借用地址的限制依产品核对；从地址仅供手工参考，自动规划保留为未知并拒绝结构变更。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015667_30005_0.htm)

### comware7-c70245e06d83f19d · 删除指定从 IPv4 地址

IP 地址 / 三层接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo ip address <IPv4地址> <子网掩码> sub
```

带 sub 精确指定从地址；先核对主从关系和业务，不省略地址、掩码或 sub。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015667_30005_0.htm)

### comware7-3168c2bcff9e97cb · 查看指定接口 IP 状态

IP 地址 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display ip interface <接口类型> <接口编号>
```

核对主从地址、接口与协议状态；物理 UP 不等于三层业务已通。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015667_30005_0.htm)

### comware7-b9a210fc493a244f · 借用其他接口的 IPv4 地址

IP 地址 / 支持地址借用的接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
ip address unnumbered interface <接口类型> <接口编号>
```

仅 MSR V7 本分册：LoopBack 可被借用但不能借用其他接口；多地址接口仅主地址可被借用。借用方不能启用动态路由协议，需核对静态路由。工作台不将借用解析为独立静态地址。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015667_30005_0.htm)

### comware7-bd5f5f490cd74909 · 取消接口地址借用

IP 地址 / 支持地址借用的接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo ip address unnumbered
```

恢复本接口未借用地址的状态；不附加 interface 参数，不删除被借用接口的主地址。可能中断管理或转发，不能外推到 S5120-EI。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015667_30005_0.htm)

### comware7-539ec89c0721527e · 接口通过 DHCP 获取地址

DHCP / 支持 DHCP 客户端的三层接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
ip address dhcp-alloc
```

MSR V7 R0821：接口缺省不通过 DHCP 获取地址；取消时发送 DHCP-RELEASE，但接口 down 时不保证送达，关闭主接口不等于释放子接口租约。 此命令配置客户端，不建立 DHCP 地址池；核对现有地址及管理通道，动态地址不进入静态地址自动规划。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015668_30005_0.htm)

### comware7-fb52fd7d81e38b04 · 取消接口 DHCP 地址获取

DHCP / 支持 DHCP 客户端的三层接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo ip address dhcp-alloc
```

MSR V7 R0821：接口缺省不通过 DHCP 获取地址；取消时发送 DHCP-RELEASE，但接口 down 时不保证送达，关闭主接口不等于释放子接口租约。 取消后不自动恢复旧静态地址，不等同于关闭整机 DHCP 服务。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015668_30005_0.htm)

### comware7-f37101e4f8d6e32b · 添加静态路由

静态路由 / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
ip route-static <目的网段> <子网掩码> <下一跳IPv4>
```

普通 IPv4 单下一跳；VRF、Track、VPN 等需独立语法。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015692_30005_0.htm)

### comware7-b093b537afecbc53 · 删除指定静态路由

静态路由 / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo ip route-static <目的网段> <子网掩码> <下一跳IPv4>
```

指定完整目标，避免删除其他等价路由。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015692_30005_0.htm)

### comware7-acb0c1ddf068b08b · 设置单条静态路由优先级

静态路由 / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
ip route-static <目的网段> <子网掩码> <下一跳IPv4> preference <优先级>
```

两份手册范围 1–255，出厂缺省 60；设备可能已修改缺省策略。数值越小越优先；核对主备路径和下一跳可达性，不把 preference 当作 metric。带可选属性的路由仅供手工核对，自动规划会拒绝。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015692_30005_0.htm)

### comware7-9675ddc2e6bc4104 · 删除指定优先级静态路由

静态路由 / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo ip route-static <目的网段> <子网掩码> <下一跳IPv4> preference <优先级>
```

显式匹配已核对的前缀、下一跳和优先级；不使用 delete static-routes all。删除后核对实际选路及备用路径。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015692_30005_0.htm)

### comware7-7e36f829cf4ce7c7 · 设置后续静态路由缺省优先级

静态路由 / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
ip route-static default-preference <优先级>
```

两份手册范围 1–255，缺省 60；重新配置只影响之后新增且未指定 preference 的静态路由，不追溯修改既有路由。不是单条路由设置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015692_30005_0.htm)

### comware7-dbb39c5835a53495 · 恢复静态路由缺省优先级

静态路由 / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo ip route-static default-preference
```

将后续未显式指定 preference 的新静态路由缺省值恢复为 60，不删除路由、不重设已存在条目的优先级。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015692_30005_0.htm)

### comware7-c2a01df05c972285 · 查看静态路由管理表

静态路由 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display route-static routing-table
```

本 MSR V7 手册的静态路由管理表；需结合 display ip routing-table 核对实际活动路由与转发，不外推 S5120-EI Comware 5。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015692_30005_0.htm)

### comware7-565c50f349af2034 · 创建动态二层聚合

链路聚合 / 系统视图起始 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
interface Bridge-Aggregation <聚合编号>
link-aggregation mode dynamic
```

核对是否已有同编号聚合、对端模式及成员速率/VLAN。本 MSR V7 手册允许有成员时修改模式，但选中端口可能变为非选中并中断转发；不能套用 S5120 的先移除全部成员规则。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015640_30005_0.htm)

### comware7-b653eef31b2e2562 · 加入二层聚合组

链路聚合 / 二层以太网接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
port link-aggregation group <聚合编号>
```

先创建聚合接口；不可随意将管理口或不兼容端口加入。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015640_30005_0.htm)

### comware7-b7b9f05b47a3f6d1 · 移出当前聚合组

链路聚合 / 成员以太网接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo port link-aggregation group
```

不附加聚合编号；仅移出当前成员。先核对独立端口恢复后的 VLAN、STP 及管理路径。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015640_30005_0.htm)

### comware7-b99a1d046b461453 · 恢复静态聚合模式

链路聚合 / 二层聚合接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
undo link-aggregation mode
```

缺省为静态聚合，不是删除聚合接口。本 MSR V7 手册允许有成员时修改模式，但选中端口可能变为非选中并中断转发；不能套用 S5120 的先移除全部成员规则。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015640_30005_0.htm)

### comware7-255fd7f4d475c321 · 查看指定二层聚合状态

链路聚合 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display link-aggregation verbose bridge-aggregation <聚合编号>
```

核对 Selected/Unselected、操作 Key 及 LACP 对端；创建接口不等于成员已选中。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015640_30005_0.htm)

### comware7-64138fa1e5ebab35 · 查看指定聚合成员

链路聚合 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display link-aggregation member-port <接口类型> <接口编号>
```

静态聚合没有 LACP 对端信息；不能据此判定链路故障。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015640_30005_0.htm)

### comware7-25975b9d4fddf7f4 · 查看指定三层聚合状态

链路聚合 / 任意视图 / read。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
display link-aggregation verbose route-aggregation <聚合编号>
```

本 MSR V7 分册支持三层聚合；不外推到 S5120-EI Comware 5。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015640_30005_0.htm)

### comware7-e1ca3d2865c411f1 · 开启 SSH 服务

SSH / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
ssh server enable
```

仅服务开关；仍需主机密钥、AAA、本地用户、VTY 和来源限制，不能视为完整开局。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015757_30005_0.htm)

### comware7-3086504e7ae0691b · 设置 STelnet 密码认证用户

SSH / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
ssh user <用户名> service-type stelnet authentication-type password
```

只指定 SSH 服务及认证方式；本地或远端 AAA 账号、密码和 VTY 认证仍需单独配置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015757_30005_0.htm)

### comware7-f44830ae0c359276 · 进入管理类本地用户

用户与权限 / 系统视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
local-user <用户名> class manage
```

Comware 7 区分 manage/network；不要套用 Comware 5 用户级别模板。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015745_30005_0.htm)

### comware7-a7b472b4ef4bc14f · 管理用户角色与服务

用户与权限 / 管理类本地用户视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
authorization-attribute user-role network-admin
service-type ssh
```

network-admin 为高权限；根据实际职责设置角色。密码和 VTY 认证另配。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015745_30005_0.htm)

### comware7-ff61cf7a0d67f60b · 将支持的接口切换为三层

接口 / 支持切换的以太网接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
port link-mode route
```

仅对应 MSR 支持的接口；切换可能清除原二层配置，不能在 S5120-EI 上照搬。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015631_30005_0.htm)

### comware7-0e7541cf99e33785 · 建立 OSPF 进程与区域

OSPF / 系统视图起始 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
ospf <进程号> router-id <Router_ID>
area <区域ID>
network <网段地址> <反掩码>
```

反掩码不是子网掩码；先核对路由授权、区域和邻居设计。不能外推 S5120 支持 OSPF。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015694_30005_0.htm)

### comware7-8624940be1dee13f · 接口地址出方向 NAT

NAT / 公网出口三层接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
nat outbound <已审核的基本ACL编号>
```

ACL 必须已限定内网源；使用出口接口地址做转换，还需正确路由，不能套用到交换机。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015670_30005_0.htm)

### comware7-be03829f0c906917 · 建立 DHCP 地址池

DHCP / 系统视图起始 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
dhcp enable
dhcp server ip-pool <地址池名>
network <网段地址> mask <子网掩码>
gateway-list <网关IPv4>
dns-list <DNS_IPv4>
```

地址池范围、排除地址、租期和既有 DHCP 服务需核对，避免地址冲突。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015668_30005_0.htm)

### comware7-6defc7942d2395bc · 在接口绑定 DHCP 地址池

DHCP / 已配置网关地址的三层接口视图 / write。适用研究范围：MSR810/830/2600/3600 / Comware 7 / R0821-6W504。

```text
dhcp select server
dhcp server apply ip-pool <地址池名>
```

仅在指定用户网段启用；先建立池并确认设备支持。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.h3c.com/cn/d_202401/2015668_30005_0.htm)

## 华为 VRP 5 · 自动化只读试验 · 81 项

### vrp5-4f2b66d7f8d2da74 · display version

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display version
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-a070c9ef4e4501aa · display current-configuration

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display current-configuration
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-c3f0c6c989981e92 · display startup

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display startup
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-7e636ed6c9b58acc · display interface brief

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display interface brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-e82996a17298b095 · display ip interface brief

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display ip interface brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-d1fceaea545ecad7 · display ip routing-table

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display ip routing-table
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-1b45466ce4c79521 · display ipv6 routing-table

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display ipv6 routing-table
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-cb2aef71aa105a81 · display arp

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display arp
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-83784a63ed9b8273 · display mac-address

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display mac-address
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-cec1564e6f095566 · display vlan

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display vlan
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-4946ac8c96bb4a72 · display stp brief

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display stp brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-fa96ac3ac85edd9f · display lldp neighbor brief

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display lldp neighbor brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-4cd0b810fa8bc010 · display ospf peer

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display ospf peer
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-06c7928b7533d19f · display bgp peer

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display bgp peer
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-460eb7df9f60c8d4 · display acl all

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display acl all
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-f1c3440d201e1ad8 · display logbuffer

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display logbuffer
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-2250ab8af9f04282 · display clock

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display clock
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-3727855da3349b24 · display device

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display device
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-22eb1ae5fc5ca6af · display esn

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display esn
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-7114a15125ebe6bd · display saved-configuration

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display saved-configuration
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-90e1635a8595cd0d · display interface

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-8a9cefaddf11c2e8 · display ip interface

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display ip interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-2b432b1b3556c28c · display eth-trunk

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display eth-trunk
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-60c98eb16199f089 · display ssh server status

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 5 · 自动化只读试验。

```text
display ssh server status
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp5-1ed8ae5767c929fd · 进入系统视图

视图与保存 / 用户视图 / interactive。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
system-view
```

具体产品可能采用即时或候选配置模式。

依据：开源驱动行为参考；官方版本正文待核对，未实机认证；[来源](https://github.com/ktbyers/netmiko/blob/v4.6.0/netmiko/huawei/huawei.py)

### vrp5-6484be9b9673b4c1 · 返回用户视图

视图与保存 / 配置视图 / interactive。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
return
```

不等同于提交或保存；关注未提交变更提示。

依据：开源驱动行为参考；官方版本正文待核对，未实机认证；[来源](https://github.com/ktbyers/netmiko/blob/v4.6.0/netmiko/huawei/huawei.py)

### vrp5-7743950f83fbf391 · 临时取消分页

视图与保存 / 用户视图 / interactive。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
screen-length 0 temporary
```

只改变当前会话；不同产品的分页命令需核对。

依据：开源驱动行为参考；官方版本正文待核对，未实机认证；[来源](https://github.com/ktbyers/netmiko/blob/v4.6.0/netmiko/huawei/huawei.py)

### vrp5-5ccfc8392960b80d · 保存配置

视图与保存 / 用户视图 / interactive。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
save
```

按设备提示核对文件名并作答；只保存已生效配置。

依据：开源驱动行为参考；官方版本正文待核对，未实机认证；[来源](https://github.com/ktbyers/netmiko/blob/v4.6.0/netmiko/huawei/huawei.py)

### vrp5-a8cdf82d7dc7d523 · 退回上一级

视图与保存 / 当前视图 / interactive。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
quit
```

用户视图下可能退出登录。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-f34402130e307f4d · 查看当前视图配置

视图与保存 / 配置视图 / read。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
display this
```

仅当前视图；不能替代整机备份。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-7a17586f60f7da1f · 查看当前会话命令历史

视图与保存 / 用户视图 / read。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
display history-command
```

当前用户历史缓冲区的候选查询；先核对该产品权限与保存范围，不等同于工作台历史或设备配置保存状态。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-494da17292fbe9be · 查看在线用户

用户与权限 / 用户视图 / read。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
display users
```

核对当前登录线路；不主动断开用户，不由该输出推断 SSH 服务完整配置。VRP 5/8 产品及版本正文仍待核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-e0e54ffa8a5ac6cf · 修改设备名称

设备管理 / 系统视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
sysname <设备名称>
```

提示符随名称改变；按设备配置模式决定何时生效。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-826d9653bd693a8b · 进入已有接口

接口 / 系统视图 / interactive。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
interface <接口类型及编号>
```

从 display interface 核对槽位、速率与编号。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-0898e95364894f74 · 设置接口描述

接口 / 接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
description <接口描述>
```

使用单行文本。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-7ee2dbcb61dc23e6 · 清除接口描述

接口 / 接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo description
```

仅清除当前接口描述；产品缺省显示内容、接口类型及候选提交模式按精确版本核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-81bd3aa2c81696eb · 关闭接口

接口 / 接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
shutdown
```

先核对上联及管理路径，可能中断当前连接。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-e9b6fbe4498ef6a2 · 开启接口

接口 / 接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo shutdown
```

行政开启不代表链路正常。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-3bfa007bb0336b7f · 建立或进入 VLAN

VLAN 与交换 / 系统视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
vlan <VLAN_ID>
```

仅支持该 VLAN 功能的交换产品/接口；检查保留 VLAN。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-ae42f4dcb2c0cadf · VLAN 名称

VLAN 与交换 / VLAN 视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
name <VLAN名称>
```

VRP 5/8 产品语法候选；名称长度、字符范围及动态 VLAN 约束需核对精确型号/版本。名称与 description 字段不同，不能互相替代。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-7191c65814cbec98 · 恢复 VLAN 缺省名称

VLAN 与交换 / VLAN 视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo name
```

只恢复名称；产品缺省名称规则及提交模式待官方正文核对，不能由 H3C/RGOS 的补零规则推定华为行为。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-effaa01428fd3c10 · 删除指定 VLAN

VLAN 与交换 / 系统视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo vlan <VLAN_ID>
```

候选命令；先核对保留 VLAN、VLANIF、端口、业务引用与管理路径。删除 VLAN 不等于已清理所有 PVID/允许列表；默认 VLAN 的限制和候选提交模式按产品核对，不使用 all 扩大范围。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-7469799622dab6a6 · 查看指定 VLAN

VLAN 与交换 / 用户视图 / read。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
display vlan <VLAN_ID>
```

按产品核对名称、成员及端口标签信息；不由 VLAN 存在推定 VLANIF 或业务可达。VRP 5/8 正文待分别核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-5b9219876b448a74 · 查看端口 VLAN 信息

VLAN 与交换 / 用户视图 / read。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
display port vlan
```

候选查询用于核对二层端口类型、PVID 与允许列表；输出字段、权限和型号支持需按精确版本确认，不套用 H3C display port trunk。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-8a63ccd789251755 · Access 端口

VLAN 与交换 / 二层以太网接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
port link-type access
port default vlan <VLAN_ID>
```

先创建 VLAN；华为使用 default vlan，不能套用 Comware 的 port access vlan。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-63be08198c47deb9 · 恢复端口缺省链路类型

VLAN 与交换 / 支持链路类型切换的二层接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port link-type
```

VRP 5/8 产品语法候选；不同产品缺省可能为 Hybrid 或其他类型，不能从 H3C/RGOS 推定恢复为 Access。切换前核对当前 VLAN、恢复前置条件及管理路径，VRP 8 另核对提交模式；该命令不等于清空全部接口配置。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-c76ff898e963aeb4 · 恢复 Access 缺省 VLAN

VLAN 与交换 / Access 接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port default vlan
```

VRP 5/8 产品语法候选；核对精确型号的缺省 VLAN、管理路径和提交模式。不能套用 H3C undo port access vlan；不删除 VLAN。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-e9ee00046c2940a5 · Trunk 增加允许 VLAN

VLAN 与交换 / 二层以太网接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
port link-type trunk
port trunk allow-pass vlan <VLAN列表>
```

列表为空格或 to 范围；核对增量行为、缺省允许列表与单条范围数量，不能套用 permit vlan 或直接继承 H3C 的 10 组上限。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-08910225d4f2852e · Trunk 移除指定 VLAN

VLAN 与交换 / Trunk 接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port trunk allow-pass vlan <VLAN列表>
```

核对管理 VLAN、PVID 和对端允许列表。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-602d0c1f940bbe1c · Trunk PVID

VLAN 与交换 / Trunk 接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
port trunk pvid vlan <VLAN_ID>
```

PVID 和允许列表需一起核对；两端配置应匹配。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-12a15a437940cbfb · 恢复 Trunk 缺省 PVID

VLAN 与交换 / Trunk 接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port trunk pvid vlan
```

候选撤销形式保留 vlan 关键字、不附编号；不能照搬 H3C undo port trunk pvid。缺省值及提交模式按产品版本核对，不等于恢复 allow-pass 列表。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-ee8fcf078ee16802 · Hybrid 增加带标签 VLAN

VLAN 与交换 / 支持 Hybrid 的二层以太网接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
port link-type hybrid
port hybrid tagged vlan <VLAN列表>
```

华为候选语法中 tagged 在 vlan 和列表之前，与 Comware 不同；先核对该产品是否支持 Hybrid、已有成员和管理路径。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-22bfac2cf2c0b55b · Hybrid 增加无标签 VLAN

VLAN 与交换 / 支持 Hybrid 的接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
port hybrid untagged vlan <VLAN列表>
```

出方向去标签，不等同于设置入方向 PVID；列表为空格或 to 范围，按精确型号/版本核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-f6bc4ae8f7c0caa6 · Hybrid 移除带标签 VLAN

VLAN 与交换 / 支持 Hybrid 的接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port hybrid tagged vlan <VLAN列表>
```

仅针对已核对的 tagged 成员；不自动修改 untagged 成员或 PVID。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-bbb5274cf36dd1bf · Hybrid 移除无标签 VLAN

VLAN 与交换 / 支持 Hybrid 的接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port hybrid untagged vlan <VLAN列表>
```

核对无标签业务、管理 VLAN 和对端，避免与 tagged 的撤销命令混用。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-5c19eb943830baa2 · Hybrid PVID

VLAN 与交换 / 支持 Hybrid 的接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
port hybrid pvid vlan <VLAN_ID>
```

PVID、tagged 与 untagged 成员表分别核对；不因 VRP 主版本相同就推断产品默认值。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-df41f7aa232b3dc3 · 恢复 Hybrid 缺省 PVID

VLAN 与交换 / 支持 Hybrid 的接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port hybrid pvid vlan
```

候选语法保留 vlan 关键字；缺省值、接口能力与配置提交按确切型号核对。恢复 PVID 不替代 tagged/untagged 成员配置，不能继承 Comware 7 的 Access 转换规则。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-a34c2af957515b52 · 进入 VLAN 三层接口

IP 地址 / 系统视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
interface Vlanif <VLAN_ID>
```

仅支持 VLANIF 的产品；对应 VLAN 和成员状态影响协议状态。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-909ce61c2b7f8a65 · 接口 IPv4 地址

IP 地址 / 三层接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
ip address <IPv4地址> <子网掩码>
```

先核对原地址、接口能力和管理路径；不自动执行 undo portswitch。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-d5998e8d8e259e8e · 删除指定主 IPv4 地址

IP 地址 / 三层接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo ip address <IPv4地址> <子网掩码>
```

VRP 5/8 候选；先核对主从关系、精确版本的删除顺序及管理通道。不要省略地址/掩码扩大删除范围，VRP 8 另核对提交模式。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-22cf1dcedb7df9df · 添加从 IPv4 地址

IP 地址 / 支持主从地址的三层接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
ip address <IPv4地址> <子网掩码> sub
```

产品/版本候选，使用 sub；主从网段关系、数量、掩码及接口限制待正文核对，不继承 H3C 同网段规则。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-cbcb787e04eb4476 · 删除指定从 IPv4 地址

IP 地址 / 支持主从地址的三层接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo ip address <IPv4地址> <子网掩码> sub
```

候选形式显式保留 sub；主地址、动态获取和提交模式按精确产品核对，工作台不自动执行。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-1b03d2f691621dc1 · 查看指定接口 IP 状态

IP 地址 / 用户视图 / read。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
display ip interface <接口类型> <接口编号>
```

核对实际接口、主从地址和协议状态；VRP 5/8 字段及产品支持待正文核对，不以链路 UP 推定业务可达。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-52cf406c04bbb2e5 · 接口通过 DHCP 获取地址

DHCP / 支持 DHCP 客户端的三层接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
ip address dhcp-alloc
```

VRP 5/8 产品语法候选，官方正文待核对；接口类型、与静态地址的互斥及提交模式不能从 H3C 推定。配置客户端，不是 dhcp select global/interface 服务器模式，也不代表租约已取得。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-007d66a8b908e520 · 取消接口 DHCP 地址获取

DHCP / 支持 DHCP 客户端的三层接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo ip address dhcp-alloc
```

候选撤销形式；核对精确产品、租约释放和地址恢复行为，不能推定恢复原静态地址。VRP 8 另核对候选提交模式，管理地址可能中断。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-534ee5b022d08967 · 添加静态路由

静态路由 / 系统视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
ip route-static <目的网段> <子网掩码> <下一跳IPv4>
```

仅普通 IPv4 单下一跳；VPN、Track、Preference 另行核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-2959dd0e9c3b7d06 · 删除指定静态路由

静态路由 / 系统视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo ip route-static <目的网段> <子网掩码> <下一跳IPv4>
```

指定完整目标，保留其他路由。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-4f508ed603e9c553 · 设置单条静态路由优先级

静态路由 / 系统视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
ip route-static <目的网段> <子网掩码> <下一跳IPv4> preference <优先级>
```

VRP 5/8 的产品/版本语法候选；数值越小越优先，但值域、缺省策略、递归与提交模式须按确切型号核对。不能由 Comware 的 1–255/60 推定华为取值。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-59341ecca6941680 · 删除指定优先级静态路由

静态路由 / 系统视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo ip route-static <目的网段> <子网掩码> <下一跳IPv4> preference <优先级>
```

候选语法，先核对完整运行配置、目标前缀、下一跳及设备是否接受 preference 匹配；VPN/Track/BFD 不在本模板范围内。VRP 8 另核对提交模式。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-5db8233d7d995381 · 进入聚合接口

链路聚合 / 系统视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
interface Eth-Trunk <聚合编号>
```

仅支持 Eth-Trunk 的产品；LACP 模式命令随产品不同，需单独核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-36d4521cb2a6944f · 加入聚合接口

链路聚合 / 成员以太网接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
eth-trunk <聚合编号>
```

先建立聚合，核对成员速率、二三层模式和对端配置。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-e1162b5a7bca4d48 · 查看指定聚合接口

链路聚合 / 用户视图 / read。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
display eth-trunk <聚合编号>
```

核对成员选中状态、聚合模式及对端信息；字段与产品能力需按精确版本确认。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-457b688b2ec4ce70 · 移出当前聚合接口

链路聚合 / 成员以太网接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo eth-trunk
```

候选语法不附加编号；移出后核对端口独立配置与管理路径，可能中断转发。VRP 5/8 正文待分别核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-b5eb2583d8ac2d96 · 配置静态 LACP 模式

链路聚合 / 支持该模式的 Eth-Trunk 接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
mode lacp-static
```

仅为产品专属候选；华为“静态 LACP”仍运行 LACP，与 H3C 缺省静态聚合及 RGOS 无 mode 的 port-group 不同。不得仅按 VRP 主版本判定可用，先核对成员移除要求和提交模式。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-2a282fe0aca3edc7 · 配置手工负载分担模式

链路聚合 / 支持该模式的 Eth-Trunk 接口视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
mode manual load-balance
```

此候选不使用 LACP 协商；可能改变成员选择和转发，需核对对端及精确型号的模式切换条件，不套用 H3C undo link-aggregation mode。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-4c543b67b0a3b116 · 开启 STelnet 服务

SSH / 系统视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
stelnet server enable
```

仅服务开关；密钥、AAA、SSH 用户及 VTY 仍需配置，不能当作完整安全开局。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-07e15c3a6985b2b9 · 进入指定 VTY 范围

SSH / 系统视图 / interactive。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
user-interface vty <起始编号> <结束编号>
```

先核对设备 VTY 数量、现有认证和管理路径；不假定所有产品均为 0–4。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-d9f44c7e7b76bebc · VTY 使用 AAA 认证

SSH / VTY 用户界面视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
authentication-mode aaa
```

仅认证方式；必须先核对可用 AAA 方案、本地/远端账号、权限和备用管理通道。不能套用 Comware 的 scheme。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-9caa47cfca57c46a · VTY 仅允许 SSH

SSH / VTY 用户界面视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
protocol inbound ssh
```

限制所选 VTY 的入站协议，可能切断 Telnet 管理；先从独立连接验证 SSH。VRP 8 产品需核对候选提交模式。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-014286d8295ffd9c · 进入 AAA 视图

用户与权限 / 系统视图 / interactive。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
aaa
```

本地用户在 AAA 视图管理，不采用 Comware local-user class manage 模板。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp5-107dfd01211a85ef · 允许本地用户使用 SSH

用户与权限 / AAA 视图 / write。适用研究范围：华为 VRP 5；S/AR 候选，确切型号及 V/R/C/SPC 待核对。

```text
local-user <用户名> service-type ssh
```

密码格式与权限级别随型号/版本变化，需另行核对，不提供通用密码模板。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

## 华为 VRP 8 · 自动化只读试验 · 82 项

### vrp8-c10d8e2d56f2790a · display version

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display version
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-ad4a3dfca1d24dca · display current-configuration

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display current-configuration
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-6510ee61fececcc9 · display startup

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display startup
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-b5b577c4e95f247a · display interface brief

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display interface brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-3e0bc651567cd943 · display ip interface brief

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display ip interface brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-8678290c42a59b07 · display ip routing-table

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display ip routing-table
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-241c03e22cebb519 · display ipv6 routing-table

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display ipv6 routing-table
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-4a43cfae19a2a00a · display arp

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display arp
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-c24956a9bc3b3263 · display mac-address

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display mac-address
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-04967a401fadba24 · display vlan

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display vlan
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-8f8c0b7d736d1257 · display stp brief

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display stp brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-31103923e3e74d6d · display lldp neighbor brief

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display lldp neighbor brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-89a1b403319d7abf · display ospf peer

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display ospf peer
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-0ce4822573f2e55a · display bgp peer

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display bgp peer
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-4852e5c850762bc5 · display acl all

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display acl all
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-9f7f3e93a154065b · display logbuffer

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display logbuffer
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-7cdf325f62520a47 · display clock

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display clock
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-6296a99e0815b3a7 · display device

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display device
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-288db7b0e966feda · display esn

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display esn
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-61784fdb14f723d2 · display saved-configuration

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display saved-configuration
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-14c446c58c37a3a5 · display interface

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-5f98b5f3885f413c · display ip interface

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display ip interface
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-9681a2c0a4c9b9db · display eth-trunk

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display eth-trunk
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-dc22f08c07b3e417 · display ssh server status

查询 / 用户/特权视图 / read。适用研究范围：华为 VRP 8 · 自动化只读试验。

```text
display ssh server status
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### vrp8-acad7cf2093d6f4e · 进入系统视图

视图与保存 / 用户视图 / interactive。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
system-view
```

具体产品可能采用即时或候选配置模式。

依据：开源驱动行为参考；官方版本正文待核对，未实机认证；[来源](https://github.com/ktbyers/netmiko/blob/v4.6.0/netmiko/huawei/huawei.py)

### vrp8-46b1c1084adecead · 返回用户视图

视图与保存 / 配置视图 / interactive。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
return
```

不等同于提交或保存；关注未提交变更提示。

依据：开源驱动行为参考；官方版本正文待核对，未实机认证；[来源](https://github.com/ktbyers/netmiko/blob/v4.6.0/netmiko/huawei/huawei.py)

### vrp8-de71b9b9573170c6 · 临时取消分页

视图与保存 / 用户视图 / interactive。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
screen-length 0 temporary
```

只改变当前会话；不同产品的分页命令需核对。

依据：开源驱动行为参考；官方版本正文待核对，未实机认证；[来源](https://github.com/ktbyers/netmiko/blob/v4.6.0/netmiko/huawei/huawei.py)

### vrp8-7f2f93631d535a4c · 保存配置

视图与保存 / 用户视图 / interactive。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
save
```

按设备提示核对文件名并作答；只保存已生效配置。

依据：开源驱动行为参考；官方版本正文待核对，未实机认证；[来源](https://github.com/ktbyers/netmiko/blob/v4.6.0/netmiko/huawei/huawei.py)

### vrp8-0d0ec32bafad7b7a · 提交候选配置

视图与保存 / 支持候选配置模式的系统视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
commit
```

仅适用于支持两阶段配置的产品/模式。commit 使候选配置生效，仍须独立保存启动配置；不能只凭 VRP 8 主版本认定需要 commit。

依据：开源驱动行为参考；官方版本正文待核对，未实机认证；[来源](https://github.com/ktbyers/netmiko/blob/v4.6.0/netmiko/huawei/huawei.py)

### vrp8-cd7cf7309b724e03 · 退回上一级

视图与保存 / 当前视图 / interactive。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
quit
```

用户视图下可能退出登录。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-16b650673df3380f · 查看当前视图配置

视图与保存 / 配置视图 / read。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
display this
```

仅当前视图；不能替代整机备份。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-0a658d66e51938f5 · 查看当前会话命令历史

视图与保存 / 用户视图 / read。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
display history-command
```

当前用户历史缓冲区的候选查询；先核对该产品权限与保存范围，不等同于工作台历史或设备配置保存状态。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-8c6d7660058a5378 · 查看在线用户

用户与权限 / 用户视图 / read。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
display users
```

核对当前登录线路；不主动断开用户，不由该输出推断 SSH 服务完整配置。VRP 5/8 产品及版本正文仍待核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-133f9e79eaf785f2 · 修改设备名称

设备管理 / 系统视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
sysname <设备名称>
```

提示符随名称改变；按设备配置模式决定何时生效。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-c5df9040e02a7082 · 进入已有接口

接口 / 系统视图 / interactive。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
interface <接口类型及编号>
```

从 display interface 核对槽位、速率与编号。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-bfe5194bfa0e5b60 · 设置接口描述

接口 / 接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
description <接口描述>
```

使用单行文本。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-3c26b79a6c20c3b9 · 清除接口描述

接口 / 接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo description
```

仅清除当前接口描述；产品缺省显示内容、接口类型及候选提交模式按精确版本核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-89f4847c9a309880 · 关闭接口

接口 / 接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
shutdown
```

先核对上联及管理路径，可能中断当前连接。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-d00646755d10f1db · 开启接口

接口 / 接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo shutdown
```

行政开启不代表链路正常。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-4858dc02876af541 · 建立或进入 VLAN

VLAN 与交换 / 系统视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
vlan <VLAN_ID>
```

仅支持该 VLAN 功能的交换产品/接口；检查保留 VLAN。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-756b28ac1e466af7 · VLAN 名称

VLAN 与交换 / VLAN 视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
name <VLAN名称>
```

VRP 5/8 产品语法候选；名称长度、字符范围及动态 VLAN 约束需核对精确型号/版本。名称与 description 字段不同，不能互相替代。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-789f9d8da30290c5 · 恢复 VLAN 缺省名称

VLAN 与交换 / VLAN 视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo name
```

只恢复名称；产品缺省名称规则及提交模式待官方正文核对，不能由 H3C/RGOS 的补零规则推定华为行为。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-8f48efe6e8e6d10b · 删除指定 VLAN

VLAN 与交换 / 系统视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo vlan <VLAN_ID>
```

候选命令；先核对保留 VLAN、VLANIF、端口、业务引用与管理路径。删除 VLAN 不等于已清理所有 PVID/允许列表；默认 VLAN 的限制和候选提交模式按产品核对，不使用 all 扩大范围。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-6e5a0b1b18721992 · 查看指定 VLAN

VLAN 与交换 / 用户视图 / read。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
display vlan <VLAN_ID>
```

按产品核对名称、成员及端口标签信息；不由 VLAN 存在推定 VLANIF 或业务可达。VRP 5/8 正文待分别核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-7dbeffa89f5955a6 · 查看端口 VLAN 信息

VLAN 与交换 / 用户视图 / read。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
display port vlan
```

候选查询用于核对二层端口类型、PVID 与允许列表；输出字段、权限和型号支持需按精确版本确认，不套用 H3C display port trunk。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-d3e812115b19f804 · Access 端口

VLAN 与交换 / 二层以太网接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
port link-type access
port default vlan <VLAN_ID>
```

先创建 VLAN；华为使用 default vlan，不能套用 Comware 的 port access vlan。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-f1b5adfbbd0e9e8b · 恢复端口缺省链路类型

VLAN 与交换 / 支持链路类型切换的二层接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port link-type
```

VRP 5/8 产品语法候选；不同产品缺省可能为 Hybrid 或其他类型，不能从 H3C/RGOS 推定恢复为 Access。切换前核对当前 VLAN、恢复前置条件及管理路径，VRP 8 另核对提交模式；该命令不等于清空全部接口配置。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-974857d1c59fc2ba · 恢复 Access 缺省 VLAN

VLAN 与交换 / Access 接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port default vlan
```

VRP 5/8 产品语法候选；核对精确型号的缺省 VLAN、管理路径和提交模式。不能套用 H3C undo port access vlan；不删除 VLAN。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-7ab351000e8c4009 · Trunk 增加允许 VLAN

VLAN 与交换 / 二层以太网接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
port link-type trunk
port trunk allow-pass vlan <VLAN列表>
```

列表为空格或 to 范围；核对增量行为、缺省允许列表与单条范围数量，不能套用 permit vlan 或直接继承 H3C 的 10 组上限。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-7bc2f76dbe2be40f · Trunk 移除指定 VLAN

VLAN 与交换 / Trunk 接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port trunk allow-pass vlan <VLAN列表>
```

核对管理 VLAN、PVID 和对端允许列表。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-f952da8d5790c1fa · Trunk PVID

VLAN 与交换 / Trunk 接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
port trunk pvid vlan <VLAN_ID>
```

PVID 和允许列表需一起核对；两端配置应匹配。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-786da785fd1d2750 · 恢复 Trunk 缺省 PVID

VLAN 与交换 / Trunk 接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port trunk pvid vlan
```

候选撤销形式保留 vlan 关键字、不附编号；不能照搬 H3C undo port trunk pvid。缺省值及提交模式按产品版本核对，不等于恢复 allow-pass 列表。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-6147eb09a2de9b5d · Hybrid 增加带标签 VLAN

VLAN 与交换 / 支持 Hybrid 的二层以太网接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
port link-type hybrid
port hybrid tagged vlan <VLAN列表>
```

华为候选语法中 tagged 在 vlan 和列表之前，与 Comware 不同；先核对该产品是否支持 Hybrid、已有成员和管理路径。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-9274367f2897f4f9 · Hybrid 增加无标签 VLAN

VLAN 与交换 / 支持 Hybrid 的接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
port hybrid untagged vlan <VLAN列表>
```

出方向去标签，不等同于设置入方向 PVID；列表为空格或 to 范围，按精确型号/版本核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-fd11288611d6a622 · Hybrid 移除带标签 VLAN

VLAN 与交换 / 支持 Hybrid 的接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port hybrid tagged vlan <VLAN列表>
```

仅针对已核对的 tagged 成员；不自动修改 untagged 成员或 PVID。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-282e4d74580ad990 · Hybrid 移除无标签 VLAN

VLAN 与交换 / 支持 Hybrid 的接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port hybrid untagged vlan <VLAN列表>
```

核对无标签业务、管理 VLAN 和对端，避免与 tagged 的撤销命令混用。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-6c9fa11e07f2f51d · Hybrid PVID

VLAN 与交换 / 支持 Hybrid 的接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
port hybrid pvid vlan <VLAN_ID>
```

PVID、tagged 与 untagged 成员表分别核对；不因 VRP 主版本相同就推断产品默认值。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-240352c8b5f46407 · 恢复 Hybrid 缺省 PVID

VLAN 与交换 / 支持 Hybrid 的接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo port hybrid pvid vlan
```

候选语法保留 vlan 关键字；缺省值、接口能力与配置提交按确切型号核对。恢复 PVID 不替代 tagged/untagged 成员配置，不能继承 Comware 7 的 Access 转换规则。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-493d8afa24f97e0f · 进入 VLAN 三层接口

IP 地址 / 系统视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
interface Vlanif <VLAN_ID>
```

仅支持 VLANIF 的产品；对应 VLAN 和成员状态影响协议状态。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-e88f81b5a962caa3 · 接口 IPv4 地址

IP 地址 / 三层接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
ip address <IPv4地址> <子网掩码>
```

先核对原地址、接口能力和管理路径；不自动执行 undo portswitch。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-2dc918a264f21be4 · 删除指定主 IPv4 地址

IP 地址 / 三层接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo ip address <IPv4地址> <子网掩码>
```

VRP 5/8 候选；先核对主从关系、精确版本的删除顺序及管理通道。不要省略地址/掩码扩大删除范围，VRP 8 另核对提交模式。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-6e7f1dc9319f1b39 · 添加从 IPv4 地址

IP 地址 / 支持主从地址的三层接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
ip address <IPv4地址> <子网掩码> sub
```

产品/版本候选，使用 sub；主从网段关系、数量、掩码及接口限制待正文核对，不继承 H3C 同网段规则。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-02f105e40d8a8735 · 删除指定从 IPv4 地址

IP 地址 / 支持主从地址的三层接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo ip address <IPv4地址> <子网掩码> sub
```

候选形式显式保留 sub；主地址、动态获取和提交模式按精确产品核对，工作台不自动执行。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-388255d3b7b45f68 · 查看指定接口 IP 状态

IP 地址 / 用户视图 / read。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
display ip interface <接口类型> <接口编号>
```

核对实际接口、主从地址和协议状态；VRP 5/8 字段及产品支持待正文核对，不以链路 UP 推定业务可达。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-040e238f4be7c52e · 接口通过 DHCP 获取地址

DHCP / 支持 DHCP 客户端的三层接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
ip address dhcp-alloc
```

VRP 5/8 产品语法候选，官方正文待核对；接口类型、与静态地址的互斥及提交模式不能从 H3C 推定。配置客户端，不是 dhcp select global/interface 服务器模式，也不代表租约已取得。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-2ed889b32bbb8793 · 取消接口 DHCP 地址获取

DHCP / 支持 DHCP 客户端的三层接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo ip address dhcp-alloc
```

候选撤销形式；核对精确产品、租约释放和地址恢复行为，不能推定恢复原静态地址。VRP 8 另核对候选提交模式，管理地址可能中断。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-88e68f0b4af22402 · 添加静态路由

静态路由 / 系统视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
ip route-static <目的网段> <子网掩码> <下一跳IPv4>
```

仅普通 IPv4 单下一跳；VPN、Track、Preference 另行核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-32c76bdddbe83a37 · 删除指定静态路由

静态路由 / 系统视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo ip route-static <目的网段> <子网掩码> <下一跳IPv4>
```

指定完整目标，保留其他路由。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-46e97df9f73a4238 · 设置单条静态路由优先级

静态路由 / 系统视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
ip route-static <目的网段> <子网掩码> <下一跳IPv4> preference <优先级>
```

VRP 5/8 的产品/版本语法候选；数值越小越优先，但值域、缺省策略、递归与提交模式须按确切型号核对。不能由 Comware 的 1–255/60 推定华为取值。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-c45b1bf33bce4974 · 删除指定优先级静态路由

静态路由 / 系统视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo ip route-static <目的网段> <子网掩码> <下一跳IPv4> preference <优先级>
```

候选语法，先核对完整运行配置、目标前缀、下一跳及设备是否接受 preference 匹配；VPN/Track/BFD 不在本模板范围内。VRP 8 另核对提交模式。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-907c8fca4580eb2a · 进入聚合接口

链路聚合 / 系统视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
interface Eth-Trunk <聚合编号>
```

仅支持 Eth-Trunk 的产品；LACP 模式命令随产品不同，需单独核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-86c72022e13a8590 · 加入聚合接口

链路聚合 / 成员以太网接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
eth-trunk <聚合编号>
```

先建立聚合，核对成员速率、二三层模式和对端配置。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-80acc75a280ae291 · 查看指定聚合接口

链路聚合 / 用户视图 / read。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
display eth-trunk <聚合编号>
```

核对成员选中状态、聚合模式及对端信息；字段与产品能力需按精确版本确认。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-6719aae0f13e1b67 · 移出当前聚合接口

链路聚合 / 成员以太网接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
undo eth-trunk
```

候选语法不附加编号；移出后核对端口独立配置与管理路径，可能中断转发。VRP 5/8 正文待分别核对。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-a57db59353a1859a · 配置静态 LACP 模式

链路聚合 / 支持该模式的 Eth-Trunk 接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
mode lacp-static
```

仅为产品专属候选；华为“静态 LACP”仍运行 LACP，与 H3C 缺省静态聚合及 RGOS 无 mode 的 port-group 不同。不得仅按 VRP 主版本判定可用，先核对成员移除要求和提交模式。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-bd049f767fdbd9f0 · 配置手工负载分担模式

链路聚合 / 支持该模式的 Eth-Trunk 接口视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
mode manual load-balance
```

此候选不使用 LACP 协商；可能改变成员选择和转发，需核对对端及精确型号的模式切换条件，不套用 H3C undo link-aggregation mode。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-babcce8c465bb93c · 开启 STelnet 服务

SSH / 系统视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
stelnet server enable
```

仅服务开关；密钥、AAA、SSH 用户及 VTY 仍需配置，不能当作完整安全开局。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-2cfc433687cf371b · 进入指定 VTY 范围

SSH / 系统视图 / interactive。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
user-interface vty <起始编号> <结束编号>
```

先核对设备 VTY 数量、现有认证和管理路径；不假定所有产品均为 0–4。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-e5608422821f3c60 · VTY 使用 AAA 认证

SSH / VTY 用户界面视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
authentication-mode aaa
```

仅认证方式；必须先核对可用 AAA 方案、本地/远端账号、权限和备用管理通道。不能套用 Comware 的 scheme。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-9bad8388e2bc6edf · VTY 仅允许 SSH

SSH / VTY 用户界面视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
protocol inbound ssh
```

限制所选 VTY 的入站协议，可能切断 Telnet 管理；先从独立连接验证 SSH。VRP 8 产品需核对候选提交模式。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-73d81e91e580dcf0 · 进入 AAA 视图

用户与权限 / 系统视图 / interactive。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
aaa
```

本地用户在 AAA 视图管理，不采用 Comware local-user class manage 模板。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

### vrp8-9a595b4f2d2de535 · 允许本地用户使用 SSH

用户与权限 / AAA 视图 / write。适用研究范围：华为 VRP 8；CE/NE 候选，确切型号及 V/R/C/SPC 待核对。

```text
local-user <用户名> service-type ssh
```

密码格式与权限级别随型号/版本变化，需另行核对，不提供通用密码模板。

依据：语法候选；官方型号/版本正文待核对，未实机认证；[来源](https://support.huawei.com/enterprise/zh/index.html)

## 锐捷 RGOS 11 · 自动化只读试验 · 86 项

### rgos11-85baee078a8c5f85 · show version

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show version
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-8b0ad5a3b03925ff · show running-config

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show running-config
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-f911e35e632992f3 · show startup-config

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show startup-config
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-773dcdaf4f0bf193 · show interfaces

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show interfaces
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-4f1add872f652e3e · show ip interface brief

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show ip interface brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-1f74d65c34c2aecf · show ip route

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show ip route
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-4112a7b73d89a5d7 · show ipv6 route

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show ipv6 route
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-2e3dad519b431992 · show arp

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show arp
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-34b674b05e812fd4 · show mac-address-table

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show mac-address-table
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-1eecb983f6ae1b12 · show vlan

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show vlan
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-6ebd79de687d8133 · show spanning-tree

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show spanning-tree
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-bbd6f55b709be993 · show lldp neighbors

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show lldp neighbors
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-79011f2e71fcc7e2 · show ip ospf neighbor

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show ip ospf neighbor
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-5057404ab20bf33f · show ip bgp summary

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show ip bgp summary
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-86c47390cd3025de · show access-lists

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show access-lists
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-7e04a71acaa5a42c · show logging

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show logging
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-4445d140c520c07b · show clock

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show clock
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-669dfb3a47be99b3 · show interfaces description

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show interfaces description
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-25d44df0f0a2cb79 · show interfaces status

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show interfaces status
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-3186ad979eb9c15d · show interfaces trunk

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show interfaces trunk
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-5252bd4de420bedc · show interfaces switchport

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show interfaces switchport
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-814b1aa276e76c5a · show lacp summary

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show lacp summary
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-5425e7081b28d626 · show lldp neighbors detail

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show lldp neighbors detail
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-217d2cdbacd34186 · show mac-address-table count

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show mac-address-table count
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-32d9739e01e596ca · show users

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 11 · 自动化只读试验。

```text
show users
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos11-2b0c6fa83ced9c3a · 进入特权模式

视图与保存 / 用户 EXEC / interactive。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
enable
```

可能要求 enable 密码；权限级别由设备控制。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-73860d4745136eac · 进入配置模式

视图与保存 / 特权 EXEC / interactive。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
configure terminal
```

进入全局配置模式。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-3c7ac908025e1e05 · 退回上一级

视图与保存 / 当前配置模式 / interactive。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
exit
```

在 EXEC 模式下可能退出连接。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-0240f62926946914 · 返回特权模式

视图与保存 / 配置模式 / interactive。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
end
```

返回 EXEC 不会自动保存。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-df5aa84977d9778a · 临时取消分页

视图与保存 / 特权 EXEC / interactive。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
terminal length 0
```

当前终端取消分页；关闭会话后核对是否恢复。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-2b1636b35f587ddc · 恢复终端分页

视图与保存 / 特权 EXEC / interactive。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
terminal no length
```

对应 RGOS 11 手册的恢复命令中 no 位于 terminal 后；不要照搬其他厂商的 no terminal length。RGOS 12 需单独核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-ac98cc4b4c0de778 · 设置当前终端行宽

视图与保存 / 特权 EXEC / interactive。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
terminal width <列数>
```

RGOS 11 本手册取值 0–256、缺省 79 列；这是设备 CLI 行宽，不是工作台字体或 SSH PTY 尺寸。RGOS 12 范围和行为仍待独立核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-62d0e665fb907ff1 · 恢复当前终端行宽

视图与保存 / 特权 EXEC / interactive。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
terminal no width
```

no 位于 terminal 后，恢复当前终端缺省行宽；不是 LINE 配置模式的 no width。RGOS 12 仍为候选。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-e6e5d4077d6f7878 · 查看当前线路命令历史

视图与保存 / 特权 EXEC / read。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
show history
```

仅当前 line 的命令记录；不等同于工作台作业历史，不能据此证明配置生效或保存。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-dc69929002cdc171 · 保存运行配置

配置与保存 / 特权 EXEC / interactive。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
write memory
```

保存整个运行配置。write terminal 仅显示配置，不能当作保存；按提示核对结果。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-94cd9e5245f72b4d · 查看指定接口配置

配置与保存 / 特权 EXEC / read。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
show running-config interface <接口类型及编号>
```

只读指定接口的运行配置；不能替代全机运行和启动配置备份。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-ca8fab7938cb8773 · 进入指定 VTY 范围

SSH / 全局配置模式 / interactive。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
line vty <起始编号> <结束编号>
```

先核对产品支持的 VTY 范围和现有管理连接；不照搬其他型号的线路数量。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-2fdd20572242c8a7 · VTY 本地认证（未启用 AAA）

SSH / LINE 配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
login local
```

RGOS 11 本手册限定 AAA 未开启时使用；必须已有可登录本地用户。已启用 AAA 应核对 login authentication 方案，不能为套用示例关闭 AAA。RGOS 12 另行核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-49e7b0b2bfc3f45c · VTY 仅允许 SSH

SSH / LINE 配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
transport input ssh
```

限制所选线路协议；先验证 SSH 密钥、服务及账号。官方正文的示例说明误写为 Telnet，命令语法及 ssh 参数说明表示仅允许 SSH。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-751e17895e7164b0 · 设置线路空闲超时

视图与保存 / LINE 配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
exec-timeout <分钟> <秒>
```

修改所选线路的空闲超时；值域按精确型号/版本核对，避免用 0 关闭超时。此项是设备配置，不是工作台 30 分钟无输入关闭策略。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-d1de7dd3c1df6a99 · 修改设备名称

设备管理 / 全局配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
hostname <设备名称>
```

使用 hostname，不是 sysname；修改后提示符改变。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos11-3835102f4656bb49 · 进入已有以太网接口

接口 / 全局配置模式 / interactive。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
interface <接口类型及编号>
```

用 show interfaces 核对真实编号。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-8426635f02695a01 · 设置接口描述

接口 / 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
description <接口描述>
```

使用单行文本。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-aac7e4cc6d3f39fd · 清除接口描述

接口 / 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no description
```

恢复该接口描述的缺省值；不清除其他接口配置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-614ddcbf31826459 · 查看接口错误计数

接口 / 特权 EXEC / read。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
show interfaces <接口类型及编号> counters error
```

核对接口名称和板卡支持；只读取计数，不清零，也不以瞬时值判断链路故障。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-825989ac8b5e4fa6 · 查看光模块诊断

接口 / 特权 EXEC / read。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
show interfaces <接口类型及编号> transceiver diagnosis
```

需要光口及模块支持诊断；不支持该能力时可能拒绝或无数据。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-19eb32e58316a01d · 关闭接口

接口 / 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
shutdown
```

核对上联和管理路径，可能断线。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-a6666fd90b5cbb57 · 开启接口

接口 / 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no shutdown
```

RGOS 使用 no 取消；不是 undo shutdown。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-6808def23e8241b9 · 建立或进入 VLAN

VLAN 与交换 / 全局配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
vlan <VLAN_ID>
```

检查设备保留项与端口二层能力。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-6fca40ae12b3533d · VLAN 名称

VLAN 与交换 / VLAN 配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
name <VLAN名称>
```

只修改 VLAN 名称。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-5c47c90b50c4d132 · 恢复 VLAN 缺省名称

VLAN 与交换 / VLAN 配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no name
```

只恢复名称，不删除 VLAN 或成员。RGOS 12 缺省名称规则仍需独立核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-e3d9264729e14ec2 · 删除指定 VLAN

VLAN 与交换 / 全局配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no vlan <VLAN_ID>
```

RGOS 11 本手册禁止删除 VLAN 1；先核对三层接口、成员、Native VLAN 与业务引用。default vlan 是把 VLAN 恢复成普通静态 VLAN，不是删除；不能以 no name 替代删除。RGOS 12 语法与约束仍待独立核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-e4d7188e2541c32a · 查看指定 VLAN

VLAN 与交换 / 特权 EXEC / read。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
show vlan id <VLAN_ID>
```

用 id 指定 VLAN，核对名称和成员；不是 H3C/Huawei 的 display vlan 语法。RGOS 12 为待核对候选。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-df1c49759c15e819 · Access 端口

VLAN 与交换 / 二层接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
switchport mode access
switchport access vlan <VLAN_ID>
```

先创建 VLAN，核对已有 trunk/hybrid 配置。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-a20b3e1aac80e583 · 恢复端口缺省交换模式

VLAN 与交换 / 二层接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no switchport mode
```

RGOS 11 本分册 1.38/4.7 恢复缺省 Access；不是 no switchport，后者涉及二三层属性。先核对业务 VLAN 和管理路径，读回接口配置；接口视图提示符可含类型与编号之间的空格，如 Ruijie(config-if-GigabitEthernet 1/1)#。RGOS 12 的缺省值与前置条件仍待独立核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-daa2752980a2abf3 · 恢复 Access 缺省 VLAN

VLAN 与交换 / Access 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no switchport access vlan
```

RGOS 11 本手册恢复为仅加入 VLAN 1，不删除原 VLAN；可能影响无标签业务及管理路径。RGOS 12 语法及缺省值仍待独立核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-d5b6af6296b4e367 · Trunk 增加允许 VLAN

VLAN 与交换 / 二层接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
switchport mode trunk
switchport trunk allowed vlan add <VLAN列表>
```

列表使用逗号和连字符，例如 10,20-30；add 保留原列表。本 RGOS 11 手册的 Trunk 缺省允许所有 VLAN，因此 add 不会将范围收窄为所填列表；RGOS 12 默认行为需独立核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-c9d8240c69ad2939 · Trunk 移除指定 VLAN

VLAN 与交换 / Trunk 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
switchport trunk allowed vlan remove <VLAN列表>
```

remove 只移除指定项；注意管理 VLAN，不用 no 整体恢复默认。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-347c771076778a2c · Trunk 替换完整允许列表

VLAN 与交换 / Trunk 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
switchport trunk allowed vlan only <VLAN列表>
```

only 将端口退出列表以外的全部 VLAN；必须列全业务和管理 VLAN，可能立即断开上联或当前会话。与增量 add 不同，执行后用 show interfaces 核对。RGOS 12 仍需版本正文确认。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-aef2d0957eb720c6 · Trunk 恢复缺省允许列表

VLAN 与交换 / Trunk 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no switchport trunk allowed vlan
```

本 RGOS 11 手册恢复为允许所有 VLAN，不是清空列表；可能扩大转发范围。RGOS 12 的默认值不能由此推定。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-6d9c0e0b51f39caf · Trunk Native VLAN

VLAN 与交换 / Trunk 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
switchport trunk native vlan <VLAN_ID>
```

核对无标签流量及两端 native VLAN，并核对 allowed 列表。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-1eb0e4d945fa1e89 · 恢复 Trunk Native VLAN

VLAN 与交换 / Trunk 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no switchport trunk native vlan
```

RGOS 11 本手册恢复 Native VLAN 1；不改变 allowed 列表。与 no switchport trunk allowed vlan 的恢复全部允许行为不同，RGOS 12 仍为待核对候选。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-613b4ca5144ef246 · Hybrid 增加带标签 VLAN

VLAN 与交换 / 支持 Hybrid 的二层接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
switchport mode hybrid
switchport hybrid allowed vlan add tagged <VLAN列表>
```

列表使用逗号和连字符；显式 add，tagged 在列表前。only 会替换其他成员，本示例不用 only；先核对模式切换和默认允许范围。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-363038d83e900332 · Hybrid 增加无标签 VLAN

VLAN 与交换 / Hybrid 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
switchport hybrid allowed vlan add untagged <VLAN列表>
```

显式 add 保留已有成员；出方向无标签与 native VLAN 分开配置，不能用 H3C/Huawei 模板。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-b05fecaefc799ddd · Hybrid 移除指定 VLAN

VLAN 与交换 / Hybrid 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
switchport hybrid allowed vlan remove <VLAN列表>
```

只移除指定成员；no switchport hybrid allowed vlan 会恢复整项默认值，不等同于移除指定 VLAN。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-e336ae226d0ad64e · Hybrid Native VLAN

VLAN 与交换 / Hybrid 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
switchport hybrid native vlan <VLAN_ID>
```

需该产品支持 Hybrid；同时检查 allowed、tagged/untagged 成员及对端配置，不能把默认 native VLAN 视为整个允许列表。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-370ff6f93d704a14 · 恢复 Hybrid Native VLAN

VLAN 与交换 / Hybrid 接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no switchport hybrid native vlan
```

RGOS 11 本手册恢复 Native VLAN 1；成员的带标签/无标签配置仍需分别核对，不据此重置全部 allowed 成员。RGOS 12 默认值和接口支持需独立确认。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-7a3e5fe48a60549d · 进入 VLAN 三层接口

IP 地址 / 全局配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
interface vlan <VLAN_ID>
```

不是 Vlanif 或 Vlan-interface；需设备支持且 VLAN 存在。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-f47e7ea160df09cd · 接口 IPv4 地址

IP 地址 / 三层接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
ip address <IPv4地址> <子网掩码>
```

修改管理地址可能断线；不自动切换二三层。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos11-e58efe057fa2d45c · 删除指定主 IPv4 地址

IP 地址 / 三层接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no ip address <IPv4地址> <子网掩码>
```

RGOS 11 手册要求先删除所有次地址再删除主地址；显式填写地址与掩码，避免无参数 no ip address 扩大删除范围。RGOS 12 的顺序及语法仍待核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos11-9d3435a3b5beba98 · 添加次 IPv4 地址

IP 地址 / 三层接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
ip address <IPv4地址> <子网掩码> secondary
```

RGOS 11 使用 secondary，必须先配置主地址，主次及次地址之间须属于不同网络；与 H3C sub 及同网段规则不同。普通接口不能用全零/全一掩码，Loopback 可用 /32；RGOS 12 待独立核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos11-18ace0aee36addeb · 删除指定次 IPv4 地址

IP 地址 / 三层接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no ip address <IPv4地址> <子网掩码> secondary
```

保留 secondary 精确选择次地址；不把其他厂商的 undo/sub 套入 RGOS。RGOS 12 仍为待核对候选。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos11-d368b4106b53395e · 查看指定接口 IP 状态

IP 地址 / 特权 EXEC / read。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
show ip interface <接口类型> <接口编号>
```

RGOS 11 手册用类型和编号指定接口，查看主次地址与协议状态；RGOS 12 候选，不能以物理 UP 推定协议或业务正常。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos11-428487971dfbac79 · 接口通过 DHCP 获取地址

DHCP / 支持 DHCP 客户端的三层接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
ip address dhcp
```

RGOS 11 本分册 4.17 的客户端命令，缺省未开启；不使用 H3C/VRP 的 dhcp-alloc。二层口不适用，服务器可提供地址、掩码、网关和 DNS 等参数，需核对管理路径；RGOS 12 仍待独立核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos11-cd464e2135419585 · 取消接口 DHCP 地址获取

DHCP / 支持 DHCP 客户端的三层接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no ip address dhcp
```

RGOS 11 本分册的 no 形式取消客户端配置；不关闭整机 DHCP 服务器，也不保证恢复旧静态地址。RGOS 12 撤销和租约行为仍为待核对候选。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos11-1216df394bdb390b · 添加静态路由

静态路由 / 全局配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
ip route <目的网段> <子网掩码> <下一跳IPv4>
```

普通 IPv4 单下一跳；不是 ip route-static。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=03-03)

### rgos11-ffc04f03c9afccb2 · 删除指定静态路由

静态路由 / 全局配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no ip route <目的网段> <子网掩码> <下一跳IPv4>
```

指定完整路由，避免影响其他条目。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=03-03)

### rgos11-76591702e836cb0f · 设置单条静态路由管理距离

静态路由 / 全局配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
ip route <目的网段> <子网掩码> <下一跳IPv4> <管理距离>
```

RGOS 11 本手册静态路由缺省管理距离为 1，数值越小越优先；这里直接填写数值，没有 preference 或 distance 关键字。浮动路由需核对现有动态路由管理距离及下一跳可达性；RGOS 12 缺省与语法需独立核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=03-03)

### rgos11-4bb157d3c52bc37f · 删除指定管理距离静态路由

静态路由 / 全局配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no ip route <目的网段> <子网掩码> <下一跳IPv4> <管理距离>
```

按完整前缀、下一跳和管理距离核对目标；不能套用 H3C/Huawei 的 undo 或 preference。删除后验证实际路由和备用路径，RGOS 12 仍为候选。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=03-03)

### rgos11-68a0ac6dde2202fd · 创建二层聚合接口

链路聚合 / 全局配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
interface aggregateport <聚合编号>
```

需对端协同及产品支持，核对成员和聚合口 VLAN。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-3291e3a233635f6d · 加入 LACP 动态聚合

链路聚合 / 成员以太网接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
port-group <聚合编号> mode active
```

核对组号、成员速率及二层属性；不是 Cisco channel-group 模板。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-0f153682a43e3e3e · 加入静态聚合

链路聚合 / 成员以太网接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
port-group <聚合编号>
```

不带 mode 的 RGOS 11 命令是静态 AP，缺少对应 AP 时会自动创建；成员与 AP 的二三层必须一致。不能当作 LACP active 的缩写，RGOS 12 仍待独立核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-c006567c67b8d0d3 · 加入被动 LACP 聚合

链路聚合 / 成员以太网接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
port-group <聚合编号> mode passive
```

passive 收到对端 LACP 报文后才参与协商；两端均 passive 不会主动发起。RGOS 12 的语法与行为待核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-73bde7692112004f · 移出当前聚合

链路聚合 / 成员以太网接口配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
no port-group
```

不附加聚合编号；删除当前物理端口的成员属性，不等于删除 AP 接口，核对恢复独立后的 VLAN 与管理路径。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-c880fef6f15761c9 · 查看指定聚合摘要

链路聚合 / 各模式（需相应权限） / read。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
show aggregateport <聚合编号> summary
```

对应 RGOS 11 正文和示例；核对成员、二层模式和负载分担，不以聚合接口存在判定 LACP 成功。RGOS 12 为候选。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos11-6af99e4726c4d271 · 开启 SSH 服务

SSH / 全局配置模式 / write。适用研究范围：RG-S5750V2-L / RGOS 11.4(1)B74P22 / 命令参考 V1.0。

```text
enable service ssh-server
```

仅服务开关；认证、本地用户、密钥和 VTY 仍需核对。

依据：对应手册语法/示例核对；未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

## 锐捷 RGOS 12 · 自动化只读试验 · 82 项

### rgos12-3dc51bc7afc61dba · show version

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show version
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-5aaa71402113c175 · show running-config

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show running-config
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-c51e4ac45bda0782 · show startup-config

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show startup-config
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-b5c34ceb996a40a4 · show interfaces

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show interfaces
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-76b6c55991dd9b2d · show ip interface brief

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show ip interface brief
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-65c34a74144ea724 · show ip route

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show ip route
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-f091cf18f631c2a9 · show ipv6 route

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show ipv6 route
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-3f88bcd7ef27e8a2 · show arp

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show arp
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-894811fade260dff · show mac-address-table

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show mac-address-table
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-5c6bb7ba121e48fa · show vlan

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show vlan
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-101cbad60011cb4d · show spanning-tree

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show spanning-tree
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-7ae7417156bc4da3 · show lldp neighbors

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show lldp neighbors
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-20b57f3241b85c77 · show ip ospf neighbor

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show ip ospf neighbor
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-6b340de87bbd720c · show ip bgp summary

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show ip bgp summary
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-3330b0b98e9927e6 · show access-lists

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show access-lists
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-f3c79de89b9141b6 · show logging

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show logging
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-288d6347504ef3bc · show clock

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show clock
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-e5a3aed6d7e167a4 · show interfaces description

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show interfaces description
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-a1bf7395318d6bb3 · show interfaces status

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show interfaces status
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-54bbfd03a4b4067a · show interfaces trunk

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show interfaces trunk
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-7ae40e837ddb7182 · show users

查询 / 用户/特权视图 / read。适用研究范围：锐捷 RGOS 12 · 自动化只读试验。

```text
show users
```

固定查询候选；需核对型号、Release、权限与产品能力。

依据：候选，未实机认证；[查询目录](command-catalog.md)

### rgos12-2881bcc3834675bc · 进入特权模式

视图与保存 / 用户 EXEC / interactive。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
enable
```

可能要求 enable 密码；权限级别由设备控制。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-57c0e14e1ddbbbe0 · 进入配置模式

视图与保存 / 特权 EXEC / interactive。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
configure terminal
```

进入全局配置模式。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-fa0addf037d24da6 · 退回上一级

视图与保存 / 当前配置模式 / interactive。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
exit
```

在 EXEC 模式下可能退出连接。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-e646bd363a176ddc · 返回特权模式

视图与保存 / 配置模式 / interactive。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
end
```

返回 EXEC 不会自动保存。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-e6351a6fea2980e4 · 临时取消分页

视图与保存 / 特权 EXEC / interactive。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
terminal length 0
```

当前终端取消分页；关闭会话后核对是否恢复。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-90150b6241dad040 · 恢复终端分页

视图与保存 / 特权 EXEC / interactive。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
terminal no length
```

对应 RGOS 11 手册的恢复命令中 no 位于 terminal 后；不要照搬其他厂商的 no terminal length。RGOS 12 需单独核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-a95bf79b16974c77 · 设置当前终端行宽

视图与保存 / 特权 EXEC / interactive。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
terminal width <列数>
```

RGOS 11 本手册取值 0–256、缺省 79 列；这是设备 CLI 行宽，不是工作台字体或 SSH PTY 尺寸。RGOS 12 范围和行为仍待独立核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-b3c072721123d043 · 恢复当前终端行宽

视图与保存 / 特权 EXEC / interactive。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
terminal no width
```

no 位于 terminal 后，恢复当前终端缺省行宽；不是 LINE 配置模式的 no width。RGOS 12 仍为候选。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-ecaa6b1e9283491a · 查看当前线路命令历史

视图与保存 / 特权 EXEC / read。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
show history
```

仅当前 line 的命令记录；不等同于工作台作业历史，不能据此证明配置生效或保存。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-4147e8b6d1287f92 · 保存运行配置

配置与保存 / 特权 EXEC / interactive。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
write memory
```

保存整个运行配置。write terminal 仅显示配置，不能当作保存；按提示核对结果。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-4f7c3fa3150511ed · 查看指定接口配置

配置与保存 / 特权 EXEC / read。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
show running-config interface <接口类型及编号>
```

只读指定接口的运行配置；不能替代全机运行和启动配置备份。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-05ee9985261e49da · 进入指定 VTY 范围

SSH / 全局配置模式 / interactive。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
line vty <起始编号> <结束编号>
```

先核对产品支持的 VTY 范围和现有管理连接；不照搬其他型号的线路数量。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-ac77cd7bf3f42932 · VTY 本地认证（未启用 AAA）

SSH / LINE 配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
login local
```

RGOS 11 本手册限定 AAA 未开启时使用；必须已有可登录本地用户。已启用 AAA 应核对 login authentication 方案，不能为套用示例关闭 AAA。RGOS 12 另行核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-913c219c8c7ee81c · VTY 仅允许 SSH

SSH / LINE 配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
transport input ssh
```

限制所选线路协议；先验证 SSH 密钥、服务及账号。官方正文的示例说明误写为 Telnet，命令语法及 ssh 参数说明表示仅允许 SSH。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-81d8e0b8c0eb0364 · 设置线路空闲超时

视图与保存 / LINE 配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
exec-timeout <分钟> <秒>
```

修改所选线路的空闲超时；值域按精确型号/版本核对，避免用 0 关闭超时。此项是设备配置，不是工作台 30 分钟无输入关闭策略。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-3d1a278e13ddbd05 · 修改设备名称

设备管理 / 全局配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
hostname <设备名称>
```

使用 hostname，不是 sysname；修改后提示符改变。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)

### rgos12-430b07d9e95ffb3b · 进入已有以太网接口

接口 / 全局配置模式 / interactive。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
interface <接口类型及编号>
```

用 show interfaces 核对真实编号。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-850c19d88fa7c16f · 设置接口描述

接口 / 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
description <接口描述>
```

使用单行文本。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-af520567985e4776 · 清除接口描述

接口 / 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no description
```

恢复该接口描述的缺省值；不清除其他接口配置。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-56eb9a7ae86f4a61 · 查看接口错误计数

接口 / 特权 EXEC / read。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
show interfaces <接口类型及编号> counters error
```

核对接口名称和板卡支持；只读取计数，不清零，也不以瞬时值判断链路故障。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-e808bcce77d24a81 · 查看光模块诊断

接口 / 特权 EXEC / read。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
show interfaces <接口类型及编号> transceiver diagnosis
```

需要光口及模块支持诊断；不支持该能力时可能拒绝或无数据。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-7956020a74cd5e65 · 关闭接口

接口 / 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
shutdown
```

核对上联和管理路径，可能断线。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-ca68023e90a13d56 · 开启接口

接口 / 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no shutdown
```

RGOS 使用 no 取消；不是 undo shutdown。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-c7e363be47eb2b03 · 建立或进入 VLAN

VLAN 与交换 / 全局配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
vlan <VLAN_ID>
```

检查设备保留项与端口二层能力。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-553386f539f8f62c · VLAN 名称

VLAN 与交换 / VLAN 配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
name <VLAN名称>
```

只修改 VLAN 名称。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-279ad09c2f0e9bac · 恢复 VLAN 缺省名称

VLAN 与交换 / VLAN 配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no name
```

只恢复名称，不删除 VLAN 或成员。RGOS 12 缺省名称规则仍需独立核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-b868953a4076853b · 删除指定 VLAN

VLAN 与交换 / 全局配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no vlan <VLAN_ID>
```

RGOS 11 本手册禁止删除 VLAN 1；先核对三层接口、成员、Native VLAN 与业务引用。default vlan 是把 VLAN 恢复成普通静态 VLAN，不是删除；不能以 no name 替代删除。RGOS 12 语法与约束仍待独立核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-407cc249556acbbd · 查看指定 VLAN

VLAN 与交换 / 特权 EXEC / read。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
show vlan id <VLAN_ID>
```

用 id 指定 VLAN，核对名称和成员；不是 H3C/Huawei 的 display vlan 语法。RGOS 12 为待核对候选。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-4b79d73f515f45c5 · Access 端口

VLAN 与交换 / 二层接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
switchport mode access
switchport access vlan <VLAN_ID>
```

先创建 VLAN，核对已有 trunk/hybrid 配置。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-1d613103d7e7dd73 · 恢复端口缺省交换模式

VLAN 与交换 / 二层接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no switchport mode
```

RGOS 11 本分册 1.38/4.7 恢复缺省 Access；不是 no switchport，后者涉及二三层属性。先核对业务 VLAN 和管理路径，读回接口配置；接口视图提示符可含类型与编号之间的空格，如 Ruijie(config-if-GigabitEthernet 1/1)#。RGOS 12 的缺省值与前置条件仍待独立核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-d389690aefccb2a7 · 恢复 Access 缺省 VLAN

VLAN 与交换 / Access 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no switchport access vlan
```

RGOS 11 本手册恢复为仅加入 VLAN 1，不删除原 VLAN；可能影响无标签业务及管理路径。RGOS 12 语法及缺省值仍待独立核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-eaeb46cb03c3e5d2 · Trunk 增加允许 VLAN

VLAN 与交换 / 二层接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
switchport mode trunk
switchport trunk allowed vlan add <VLAN列表>
```

列表使用逗号和连字符，例如 10,20-30；add 保留原列表。本 RGOS 11 手册的 Trunk 缺省允许所有 VLAN，因此 add 不会将范围收窄为所填列表；RGOS 12 默认行为需独立核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-b426d4baf7dc90fe · Trunk 移除指定 VLAN

VLAN 与交换 / Trunk 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
switchport trunk allowed vlan remove <VLAN列表>
```

remove 只移除指定项；注意管理 VLAN，不用 no 整体恢复默认。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-fcf54c1af0ad5cee · Trunk 替换完整允许列表

VLAN 与交换 / Trunk 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
switchport trunk allowed vlan only <VLAN列表>
```

only 将端口退出列表以外的全部 VLAN；必须列全业务和管理 VLAN，可能立即断开上联或当前会话。与增量 add 不同，执行后用 show interfaces 核对。RGOS 12 仍需版本正文确认。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-4f9bf83753dd2dd1 · Trunk 恢复缺省允许列表

VLAN 与交换 / Trunk 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no switchport trunk allowed vlan
```

本 RGOS 11 手册恢复为允许所有 VLAN，不是清空列表；可能扩大转发范围。RGOS 12 的默认值不能由此推定。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-dbaa2f1d02da3f11 · Trunk Native VLAN

VLAN 与交换 / Trunk 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
switchport trunk native vlan <VLAN_ID>
```

核对无标签流量及两端 native VLAN，并核对 allowed 列表。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-c23094d80889f515 · 恢复 Trunk Native VLAN

VLAN 与交换 / Trunk 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no switchport trunk native vlan
```

RGOS 11 本手册恢复 Native VLAN 1；不改变 allowed 列表。与 no switchport trunk allowed vlan 的恢复全部允许行为不同，RGOS 12 仍为待核对候选。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-5a39efeafe6940f7 · Hybrid 增加带标签 VLAN

VLAN 与交换 / 支持 Hybrid 的二层接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
switchport mode hybrid
switchport hybrid allowed vlan add tagged <VLAN列表>
```

列表使用逗号和连字符；显式 add，tagged 在列表前。only 会替换其他成员，本示例不用 only；先核对模式切换和默认允许范围。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-aceb41f44576f6ca · Hybrid 增加无标签 VLAN

VLAN 与交换 / Hybrid 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
switchport hybrid allowed vlan add untagged <VLAN列表>
```

显式 add 保留已有成员；出方向无标签与 native VLAN 分开配置，不能用 H3C/Huawei 模板。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-562b63d8d190fd81 · Hybrid 移除指定 VLAN

VLAN 与交换 / Hybrid 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
switchport hybrid allowed vlan remove <VLAN列表>
```

只移除指定成员；no switchport hybrid allowed vlan 会恢复整项默认值，不等同于移除指定 VLAN。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-7d06a1f48306db0c · Hybrid Native VLAN

VLAN 与交换 / Hybrid 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
switchport hybrid native vlan <VLAN_ID>
```

需该产品支持 Hybrid；同时检查 allowed、tagged/untagged 成员及对端配置，不能把默认 native VLAN 视为整个允许列表。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-aa2758d1fbd30bec · 恢复 Hybrid Native VLAN

VLAN 与交换 / Hybrid 接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no switchport hybrid native vlan
```

RGOS 11 本手册恢复 Native VLAN 1；成员的带标签/无标签配置仍需分别核对，不据此重置全部 allowed 成员。RGOS 12 默认值和接口支持需独立确认。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-25bb30d20489b045 · 进入 VLAN 三层接口

IP 地址 / 全局配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
interface vlan <VLAN_ID>
```

不是 Vlanif 或 Vlan-interface；需设备支持且 VLAN 存在。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-b9aaf89631a29bba · 接口 IPv4 地址

IP 地址 / 三层接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
ip address <IPv4地址> <子网掩码>
```

修改管理地址可能断线；不自动切换二三层。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos12-bb5ade5f3301db07 · 删除指定主 IPv4 地址

IP 地址 / 三层接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no ip address <IPv4地址> <子网掩码>
```

RGOS 11 手册要求先删除所有次地址再删除主地址；显式填写地址与掩码，避免无参数 no ip address 扩大删除范围。RGOS 12 的顺序及语法仍待核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos12-faf426478c4ba3cf · 添加次 IPv4 地址

IP 地址 / 三层接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
ip address <IPv4地址> <子网掩码> secondary
```

RGOS 11 使用 secondary，必须先配置主地址，主次及次地址之间须属于不同网络；与 H3C sub 及同网段规则不同。普通接口不能用全零/全一掩码，Loopback 可用 /32；RGOS 12 待独立核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos12-2352da046b54bd1e · 删除指定次 IPv4 地址

IP 地址 / 三层接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no ip address <IPv4地址> <子网掩码> secondary
```

保留 secondary 精确选择次地址；不把其他厂商的 undo/sub 套入 RGOS。RGOS 12 仍为待核对候选。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos12-1798a3d02e664d7b · 查看指定接口 IP 状态

IP 地址 / 特权 EXEC / read。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
show ip interface <接口类型> <接口编号>
```

RGOS 11 手册用类型和编号指定接口，查看主次地址与协议状态；RGOS 12 候选，不能以物理 UP 推定协议或业务正常。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos12-6b6f13b4952397af · 接口通过 DHCP 获取地址

DHCP / 支持 DHCP 客户端的三层接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
ip address dhcp
```

RGOS 11 本分册 4.17 的客户端命令，缺省未开启；不使用 H3C/VRP 的 dhcp-alloc。二层口不适用，服务器可提供地址、掩码、网关和 DNS 等参数，需核对管理路径；RGOS 12 仍待独立核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos12-491b6636d1ff45b4 · 取消接口 DHCP 地址获取

DHCP / 支持 DHCP 客户端的三层接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no ip address dhcp
```

RGOS 11 本分册的 no 形式取消客户端配置；不关闭整机 DHCP 服务器，也不保证恢复旧静态地址。RGOS 12 撤销和租约行为仍为待核对候选。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=04-04)

### rgos12-8779ee14e24f612e · 添加静态路由

静态路由 / 全局配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
ip route <目的网段> <子网掩码> <下一跳IPv4>
```

普通 IPv4 单下一跳；不是 ip route-static。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=03-03)

### rgos12-c33c272b059ae005 · 删除指定静态路由

静态路由 / 全局配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no ip route <目的网段> <子网掩码> <下一跳IPv4>
```

指定完整路由，避免影响其他条目。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=03-03)

### rgos12-9ccf711b8151d251 · 设置单条静态路由管理距离

静态路由 / 全局配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
ip route <目的网段> <子网掩码> <下一跳IPv4> <管理距离>
```

RGOS 11 本手册静态路由缺省管理距离为 1，数值越小越优先；这里直接填写数值，没有 preference 或 distance 关键字。浮动路由需核对现有动态路由管理距离及下一跳可达性；RGOS 12 缺省与语法需独立核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=03-03)

### rgos12-f4beeec82e99fd67 · 删除指定管理距离静态路由

静态路由 / 全局配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no ip route <目的网段> <子网掩码> <下一跳IPv4> <管理距离>
```

按完整前缀、下一跳和管理距离核对目标；不能套用 H3C/Huawei 的 undo 或 preference。删除后验证实际路由和备用路径，RGOS 12 仍为候选。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=03-03)

### rgos12-f8bda73884537e8c · 创建二层聚合接口

链路聚合 / 全局配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
interface aggregateport <聚合编号>
```

需对端协同及产品支持，核对成员和聚合口 VLAN。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-854672a84692c546 · 加入 LACP 动态聚合

链路聚合 / 成员以太网接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
port-group <聚合编号> mode active
```

核对组号、成员速率及二层属性；不是 Cisco channel-group 模板。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-ede07be90a37cb5c · 加入静态聚合

链路聚合 / 成员以太网接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
port-group <聚合编号>
```

不带 mode 的 RGOS 11 命令是静态 AP，缺少对应 AP 时会自动创建；成员与 AP 的二三层必须一致。不能当作 LACP active 的缩写，RGOS 12 仍待独立核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-71e8d62f0ff0760b · 加入被动 LACP 聚合

链路聚合 / 成员以太网接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
port-group <聚合编号> mode passive
```

passive 收到对端 LACP 报文后才参与协商；两端均 passive 不会主动发起。RGOS 12 的语法与行为待核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-314e77a3e43b87ba · 移出当前聚合

链路聚合 / 成员以太网接口配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
no port-group
```

不附加聚合编号；删除当前物理端口的成员属性，不等于删除 AP 接口，核对恢复独立后的 VLAN 与管理路径。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-8a25a7edecf18905 · 查看指定聚合摘要

链路聚合 / 各模式（需相应权限） / read。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
show aggregateport <聚合编号> summary
```

对应 RGOS 11 正文和示例；核对成员、二层模式和负载分担，不以聚合接口存在判定 LACP 成功。RGOS 12 为候选。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=02-02)

### rgos12-8b40b19a1f1bd09a · 开启 SSH 服务

SSH / 全局配置模式 / write。适用研究范围：RGOS 12 候选；型号及完整 Release/Patch 待核对。

```text
enable service ssh-server
```

仅服务开关；认证、本地用户、密钥和 VTY 仍需核对。

依据：由 RGOS 11 资料提出的语法候选；RGOS 12 正文待核对，未实机认证；[来源](https://www.ruijie.com.cn/fw/wd/931006/?page=01-01)
