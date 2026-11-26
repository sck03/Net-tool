# 多厂商命令与型号候选目录

由 `scripts/generate_command_catalog.py` 从运行时查询注册表和 `profiles/catalog.json` 生成。修改源数据后重新生成；`--check` 检查漂移。

**所有条目均未获得实机认证。** 系列与系统关联仅用于研究，不构成型号匹配规则；不能把同系列、同主版本或候选 Release 当成全版本支持。

真实设备默认自动读取版本并识别这六个分支，也可手动指定后校验。自动识别是连接偏好，不是第七个系统；未知或冲突版本会停止采集。详见 [识别与性能审阅](20-performance-discovery-review.md)。

## 系统分支

| 分支 | 驱动版本 | 查询数 | 配置操作 |
|---|---|---|---|
| H3C Comware 5 (`comware5`) | `comware5/0.3.6` | 35 | Comware 自动化模拟闭环；实机可独立手工输入 |
| H3C Comware 7 (`comware7`) | `comware7/0.3.6` | 45 | Comware 自动化模拟闭环；实机可独立手工输入 |
| 华为 VRP 5 · 自动化只读试验 (`vrp5`) | `vrp5/0.3.0-readonly` | 24 | 自动化仅原文采集；可独立手工输入 |
| 华为 VRP 8 · 自动化只读试验 (`vrp8`) | `vrp8/0.3.0-readonly` | 24 | 自动化仅原文采集；可独立手工输入 |
| 锐捷 RGOS 11 · 自动化只读试验 (`rgos11`) | `rgos11/0.3.0-readonly` | 25 | 自动化仅原文采集；可独立手工输入 |
| 锐捷 RGOS 12 · 自动化只读试验 (`rgos12`) | `rgos12/0.3.0-readonly` | 21 | 自动化仅原文采集；可独立手工输入 |

## 型号与发行线候选

| 型号/系列 | 类型 | 候选系统 | 候选发行线 | 资料状态 |
|---|---|---|---|---|
| S5120-28C-EI | switch | comware5 | R2202, R2208, R2210, R2220 | 已有部分手册候选 [V02](references.md#v02) [V03](references.md#v03) [V04](references.md#v04) |
| MSR3610-X1-DP | router | comware7 | R0821, R6749 | 已有部分手册候选 [V01](references.md#v01) [V05](references.md#v05) [V06](references.md#v06) [V07](references.md#v07) |
| S5560X-EI series | switch | comware7 | 待采集完整 version/patch | 资料待补  |
| S6520X series | switch | comware7 | 待采集完整 version/patch | 资料待补  |
| MSR2600 series | router | comware7 | 待采集完整 version/patch | 资料待补  |
| MSR5600 series | router | comware7 | 待采集完整 version/patch | 资料待补  |
| S5700 series | switch | vrp5 | 待采集完整 version/patch | 资料待补 [V09](references.md#v09) |
| S5720 series | switch | vrp5 | 待采集完整 version/patch | 资料待补 [V09](references.md#v09) |
| AR2200 series | router | vrp5 | 待采集完整 version/patch | 资料待补  |
| AR3200 series | router | vrp5 | 待采集完整 version/patch | 资料待补  |
| CloudEngine 6800 series | switch | vrp8 | 待采集完整 version/patch | 资料待补  |
| NetEngine 40E series | router | vrp8 | 待采集完整 version/patch | 资料待补  |
| RG-S5750V2-L series | switch | rgos11 | 11.4(1)B74P22 | 已有部分手册候选 [V08](references.md#v08) [V10](references.md#v10) |
| RG-S5760 series | switch | rgos11 | 待采集完整 version/patch | 资料待补  |
| RG-RSR20 series | router | rgos11 | 待采集完整 version/patch | 资料待补  |
| RG-RSR30 series | router | rgos11 | 待采集完整 version/patch | 资料待补  |

RGOS 12 已有只读试验分支，但型号对应关系待补。型号后缀、板卡、授权、堆叠/IRF/CSS/VSU、完整软件和补丁均需单独记录。

## 查询清单

下列为固定、无参数的只读候选命令；命令存在于目录不表示每台设备都支持。权限、授权、二三层能力和版本差异可能使设备拒绝查询，程序不会回退到其他命令或回答未知确认。新增命令正文核对尚未全部完成；已有官方资料状态见上表。

### comware5

- `display version`
- `display current-configuration`
- `display startup`
- `display interface brief`
- `display ip interface brief`
- `display ip routing-table`
- `display ipv6 routing-table`
- `display arp`
- `display mac-address`
- `display vlan`
- `display stp brief`
- `display lldp neighbor brief`
- `display ospf peer`
- `display bgp peer`
- `display acl all`
- `display logbuffer`
- `display clock`
- `display device manuinfo`
- `display irf`
- `display saved-configuration`
- `display interface`
- `display ip interface`
- `display link-aggregation summary`
- `display link-aggregation verbose`
- `display ssh server status`
- `display ssh server session`
- `display ssh user-information`
- `display port hybrid`
- `display port trunk`
- `display counters inbound interface`
- `display counters outbound interface`
- `display counters rate inbound interface`
- `display counters rate outbound interface`
- `display dhcp-snooping trust`
- `display dhcp-snooping`

### comware7

- `display version`
- `display current-configuration`
- `display startup`
- `display interface brief`
- `display ip interface brief`
- `display ip routing-table`
- `display ipv6 routing-table`
- `display arp`
- `display mac-address`
- `display vlan`
- `display stp brief`
- `display lldp neighbor brief`
- `display ospf peer`
- `display bgp peer`
- `display acl all`
- `display logbuffer`
- `display clock`
- `display device manuinfo`
- `display irf`
- `display saved-configuration`
- `display interface`
- `display ip interface`
- `display link-aggregation summary`
- `display link-aggregation verbose`
- `display ssh server status`
- `display ssh server session`
- `display ssh user-information`
- `display port hybrid`
- `display port trunk`
- `display counters inbound interface`
- `display counters outbound interface`
- `display counters rate inbound interface`
- `display counters rate outbound interface`
- `display pppoe-client session summary`
- `display ospf`
- `display ospf interface`
- `display ospf lsdb`
- `display ospf routing`
- `display nat all`
- `display nat outbound`
- `display nat session`
- `display nat statistics`
- `display dhcp server pool`
- `display dhcp server ip-in-use`
- `display dhcp server statistics`

### vrp5

- `display version`
- `display current-configuration`
- `display startup`
- `display interface brief`
- `display ip interface brief`
- `display ip routing-table`
- `display ipv6 routing-table`
- `display arp`
- `display mac-address`
- `display vlan`
- `display stp brief`
- `display lldp neighbor brief`
- `display ospf peer`
- `display bgp peer`
- `display acl all`
- `display logbuffer`
- `display clock`
- `display device`
- `display esn`
- `display saved-configuration`
- `display interface`
- `display ip interface`
- `display eth-trunk`
- `display ssh server status`

### vrp8

- `display version`
- `display current-configuration`
- `display startup`
- `display interface brief`
- `display ip interface brief`
- `display ip routing-table`
- `display ipv6 routing-table`
- `display arp`
- `display mac-address`
- `display vlan`
- `display stp brief`
- `display lldp neighbor brief`
- `display ospf peer`
- `display bgp peer`
- `display acl all`
- `display logbuffer`
- `display clock`
- `display device`
- `display esn`
- `display saved-configuration`
- `display interface`
- `display ip interface`
- `display eth-trunk`
- `display ssh server status`

### rgos11

- `show version`
- `show running-config`
- `show startup-config`
- `show interfaces`
- `show ip interface brief`
- `show ip route`
- `show ipv6 route`
- `show arp`
- `show mac-address-table`
- `show vlan`
- `show spanning-tree`
- `show lldp neighbors`
- `show ip ospf neighbor`
- `show ip bgp summary`
- `show access-lists`
- `show logging`
- `show clock`
- `show interfaces description`
- `show interfaces status`
- `show interfaces trunk`
- `show interfaces switchport`
- `show lacp summary`
- `show lldp neighbors detail`
- `show mac-address-table count`
- `show users`

### rgos12

- `show version`
- `show running-config`
- `show startup-config`
- `show interfaces`
- `show ip interface brief`
- `show ip route`
- `show ipv6 route`
- `show arp`
- `show mac-address-table`
- `show vlan`
- `show spanning-tree`
- `show lldp neighbors`
- `show ip ospf neighbor`
- `show ip bgp summary`
- `show access-lists`
- `show logging`
- `show clock`
- `show interfaces description`
- `show interfaces status`
- `show interfaces trunk`
- `show users`

## 验证与扩展

本轮只读回放使用人工合成文本，证明软件分支、互斥、拒绝路径与显示行为，不证明厂商固件行为。真实配置仍需版本专属解析器、启动文件完整性验证和实机测试。

配置命令差异与后续步骤见 [多厂商适配审阅说明](15-multivendor-review.md)。扩展顺序：官方正文 → 精确型号/版本/视图/权限 → 脱敏 transcript → 回放 → 实机认证 → 独立开放操作。
