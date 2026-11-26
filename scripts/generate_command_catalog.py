"""Generate/check review documentation from runtime queries and model candidates."""
import argparse
import json
import shutil
import subprocess
from pathlib import Path

root = Path(__file__).resolve().parents[1]
parser = argparse.ArgumentParser()
parser.add_argument('--check', action='store_true')
parser.add_argument('--go', default=shutil.which('go') or str(root/'work/toolchain/go/bin/go.exe'))
args = parser.parse_args()
result = subprocess.run([args.go, 'run', './cmd/catalog'], cwd=root, check=True, capture_output=True)
families = json.loads(result.stdout)
catalog = json.loads((root/'profiles/catalog.json').read_text(encoding='utf-8'))
ids = {f['id'] for f in families}
versions = {f['id']: f['driverVersion'] for f in families}
assert len(ids) == len(families)
seen = set()
for p in catalog['profiles']:
    assert p['id'] not in seen and p['os'] in ids
    assert p['driver_version'] == versions[p['os']], f"Driver version drift: {p['id']}"
    seen.add(p['id'])
    assert not p['certifications'] and not p['exact_software_allowlist']
    assert p['evidence_status'] in {'manual_candidate', 'metadata_only', 'research_pending'}
lines = ['# 多厂商命令与型号候选目录', '',
         '由 `scripts/generate_command_catalog.py` 从运行时查询注册表和 `profiles/catalog.json` 生成。修改源数据后重新生成；`--check` 检查漂移。', '',
         '**所有条目均未获得实机认证。** 系列与系统关联仅用于研究，不构成型号匹配规则；不能把同系列、同主版本或候选 Release 当成全版本支持。', '',
         '真实设备默认自动读取版本并识别这六个分支，也可手动指定后校验。自动识别是连接偏好，不是第七个系统；未知或冲突版本会停止采集。详见 [识别与性能审阅](20-performance-discovery-review.md)。', '',
         '## 系统分支', '', '| 分支 | 驱动版本 | 查询数 | 配置操作 |', '|---|---|---|---|']
for f in families:
    lines.append(f"| {f['label']} (`{f['id']}`) | `{f['driverVersion']}` | {len(f['queries'])} | " + ('自动化仅原文采集；可独立手工输入' if f['readOnly'] else 'Comware 自动化模拟闭环；实机可独立手工输入') + ' |')
lines += ['', '## 型号与发行线候选', '', '| 型号/系列 | 类型 | 候选系统 | 候选发行线 | 资料状态 |', '|---|---|---|---|---|']
statuses = {'manual_candidate':'已有部分手册候选', 'metadata_only':'仅目录元数据', 'research_pending':'资料待补'}
for p in catalog['profiles']:
    refs = ' '.join(f"[{r}](references.md#{r.lower()})" for r in p['evidence'])
    lines.append(f"| {p['model']} | {p['device_class']} | {p['os']} | {', '.join(p['software_candidates']) or '待采集完整 version/patch'} | {statuses[p['evidence_status']]} {refs} |")
lines += ['', 'RGOS 12 已有只读试验分支，但型号对应关系待补。型号后缀、板卡、授权、堆叠/IRF/CSS/VSU、完整软件和补丁均需单独记录。', '', '## 查询清单', '',
          '下列为固定、无参数的只读候选命令；命令存在于目录不表示每台设备都支持。权限、授权、二三层能力和版本差异可能使设备拒绝查询，程序不会回退到其他命令或回答未知确认。新增命令正文核对尚未全部完成；已有官方资料状态见上表。', '']
for f in families:
    lines += [f"### {f['id']}", '', *[f'- `{q}`' for q in f['queries']], '']
lines += ['## 验证与扩展', '',
          '本轮只读回放使用人工合成文本，证明软件分支、互斥、拒绝路径与显示行为，不证明厂商固件行为。真实配置仍需版本专属解析器、启动文件完整性验证和实机测试。', '',
          '配置命令差异与后续步骤见 [多厂商适配审阅说明](15-multivendor-review.md)。扩展顺序：官方正文 → 精确型号/版本/视图/权限 → 脱敏 transcript → 回放 → 实机认证 → 独立开放操作。', '']
content = '\n'.join(lines)
path = root/'docs/command-catalog.md'
if args.check:
    if not path.exists() or path.read_text(encoding='utf-8') != content:
        raise SystemExit('Command catalog drift; run scripts/generate_command_catalog.py')
else:
    path.write_text(content, encoding='utf-8', newline='\n')

reference = ['# 基础手工终端命令参考', '',
             '由 `scripts/generate_command_catalog.py` 从后端 CommandReference 同源生成。手工终端可自由输入，本表仅辅助查找、编辑与审阅，不自动执行。', '',
             'H3C 核对 S5120-EI Release 2220 与 MSR V7 R0821；锐捷核对 RG-S5750V2-L RGOS 11.4(1)B74P22 的相关分册。华为 VRP 5/8 配置参考和 RGOS 12 条目仍为待核对候选；逐条查看依据，不能外推到同主版本全部产品。所有实机认证仍为 0。', '',
             '占位符必须替换。多行文本中的换行会发送命令，最后一行不自动补回车。手工操作的成功与保存由工程师核对。', '']
reference += ['## 分支覆盖', '', '| 分支 | 固定查询 | 手工参考（含查询） |', '|---|---|---|']
for f in families:
    reference.append(f"| {f['id']} | {len(f['queries'])} | {len(f['reference'])} |")
reference += ['', '条目 ID 由系统分支、分类、命令与视图生成，目录排序或新增条目不会改动既有 ID。review.7 首次由序号 ID 切换为此规则；旧 ID 仅用于历史文档，不影响保存的计划或数据库。', '']
for f in families:
    reference += [f"## {f['label']} · {len(f['reference'])} 项", '']
    for r in f['reference']:
        reference += [f"### {r['id']} · {r['title']}", '',
                      f"{r['category']} / {r['view']} / {r['effect']}。适用研究范围：{r['scope']}。", '',
                      '```text', r['command'], '```', '', r['notes'], '',
                      f"依据：{r['evidence']}；" + (f"[来源]({r['source']})" if r['source'].startswith('https://') else '[查询目录](command-catalog.md)'), '']
reference_content = '\n'.join(reference)
reference_path = root/'docs/manual-command-reference.md'
if args.check:
    if not reference_path.exists() or reference_path.read_text(encoding='utf-8') != reference_content:
        raise SystemExit('Manual command reference drift; run scripts/generate_command_catalog.py')
else:
    reference_path.write_text(reference_content, encoding='utf-8', newline='\n')
print(json.dumps({'families':len(families), 'model_candidates':len(seen), 'query_associations':sum(len(f['queries']) for f in families), 'unique_queries':len({q for f in families for q in f['queries']}), 'manual_references':sum(len(f['reference']) for f in families), 'check':args.check}))
