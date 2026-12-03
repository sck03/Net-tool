"""Create an offline review ZIP, version inventory, license texts and checksums."""
import argparse
import hashlib
import json
import re
import subprocess
import zipfile
from datetime import datetime, timezone
from pathlib import Path
from source_manifest import public_source_files
from toolchain import find_go

root = Path(__file__).resolve().parents[1]
parser = argparse.ArgumentParser()
parser.add_argument('--go', default=find_go(root))
parser.add_argument('--bin-dir', default='build/bin')
args = parser.parse_args()
binary_directory = (root / args.bin_dir).resolve()
if not binary_directory.is_relative_to((root / 'build').resolve()):
    raise ValueError('Binary directory must be inside this project build directory')
version = re.search(r'const Version = "([^"]+)"', (root/'internal/domain/model.go').read_text(encoding='utf-8')).group(1)
release = root/'build/release'
release.mkdir(parents=True, exist_ok=True)

def json_stream(text):
    decoder = json.JSONDecoder()
    index = 0
    while index < len(text):
        if text[index].isspace():
            index += 1
            continue
        value, index = decoder.raw_decode(text, index)
        yield value

packages = list(json_stream(subprocess.check_output([args.go, 'list', '-deps', '-json', '-tags', 'desktop,production', '.', './cmd/review'], cwd=root, text=True, encoding='utf-8')))
modules = list({p['Module']['Path']:p['Module'] for p in packages if p.get('Module')}.values())
components = []
licenses = {}
missing = []
for module in modules:
    if module.get('Main'):
        continue
    name, ver = module['Path'], module.get('Version', '')
    components.append({'type':'library', 'name':name, 'version':ver, 'purl':f'pkg:golang/{name}@{ver}', 'scope':'required'})
    folder = Path(module.get('Dir', ''))
    selected = [p for p in folder.glob('*') if p.is_file() and re.match(r'(?i)^(license|copying|notice|copyright)', p.name)] if folder.is_dir() else []
    if not selected:
        missing.append(name+'@'+ver)
    for file in selected:
        licenses['third-party/go/'+name.replace('/', '__')+'/'+file.name] = file.read_bytes()

lock = json.loads((root/'frontend/package-lock.json').read_text(encoding='utf-8'))
for key, package in lock['packages'].items():
    if not key or not key.startswith('node_modules/'):
        continue
    name = key.split('node_modules/')[-1]
    ver = package.get('version', '')
    component = {'type':'library', 'name':name, 'version':ver, 'purl':f'pkg:npm/{name}@{ver}', 'scope':'optional' if package.get('dev') or package.get('optional') else 'required'}
    if isinstance(package.get('license'),str):
        component['licenses'] = [{'expression':package['license']}]
    components.append(component)
    folder = (root/'frontend'/key).resolve()
    if not folder.is_relative_to((root/'frontend/node_modules').resolve()):
        raise ValueError('Dependency path escapes node_modules')
    for file in folder.glob('*'):
        if file.is_file() and re.match(r'(?i)^(license|copying|notice|copyright)',file.name):
            licenses['third-party/npm/'+name.replace('/','__')+'/'+file.name] = file.read_bytes()

sbom = {'bomFormat':'CycloneDX','specVersion':'1.5','version':1,'metadata':{'timestamp':datetime.now(timezone.utc).isoformat(),'component':{'type':'application','name':'NetWorkbench','version':version}},'components':components}
goroot = Path(subprocess.check_output([args.go,'env','GOROOT'],cwd=root,text=True,encoding='utf-8').strip())
licenses['third-party/toolchains/Go-LICENSE']=(goroot/'LICENSE').read_bytes()
inventory = {'version':version, 'scope':'Modules used by production Go packages plus locked frontend dependencies; optional includes build/test tooling not all shipped in EXE', 'missing_go_license_files':missing, 'license_file_count':len(licenses)}
if missing:
    raise RuntimeError('Resolve missing license texts before packaging: '+', '.join(missing))
entries = {}
for path in [binary_directory/'NetWorkbench.exe', binary_directory/'NetWorkbench-review.exe']:
    if not path.is_file():
        raise FileNotFoundError(path)
    entries[path.name]=path.read_bytes()
for path in public_source_files(root):
    entries[path.relative_to(root).as_posix()]=path.read_bytes()
entries.update(licenses)
entries['sbom.cdx.json']=(json.dumps(sbom,ensure_ascii=False,indent=2)+'\n').encode()
entries['third-party/inventory.json']=(json.dumps(inventory,ensure_ascii=False,indent=2)+'\n').encode()
entries['START-HERE.txt']=('NetWorkbench '+version+'\r\n\r\nRun NetWorkbench.exe on Windows x64 with Microsoft WebView2 installed.\r\nRead docs/13-user-guide.md. Automatic physical device writes are disabled pending certification.\r\nFor a browser-only simulator, run NetWorkbench-review.exe, then open http://127.0.0.1:47831.\r\nNo Go, Node or Python runtime is needed.\r\n').encode()
entries['SHA256SUMS.txt']=''.join(hashlib.sha256(body).hexdigest()+'  '+name+'\n' for name,body in sorted(entries.items())).encode()
archive=release/f'NetWorkbench-{version}-windows-amd64.zip'
with zipfile.ZipFile(archive,'w',zipfile.ZIP_DEFLATED,compresslevel=9) as z:
    for name,body in sorted(entries.items()):
        z.writestr(name,body)
digest=hashlib.sha256(archive.read_bytes()).hexdigest()
(release/'SHA256SUMS.txt').write_text(digest+'  '+archive.name+'\n',encoding='utf-8')
(release/'sbom.cdx.json').write_bytes(entries['sbom.cdx.json'])
print(json.dumps({'archive':str(archive),'bytes':archive.stat().st_size,'sha256':digest,'components':len(components),'license_files':len(licenses)},ensure_ascii=False,indent=2))

# Runtime-only green/portable distribution; no source, development caches or user data.
portable = {name: body for name, body in entries.items()
            if name in ['NetWorkbench.exe', 'THIRD_PARTY_NOTICES.md', 'sbom.cdx.json']
            or name.startswith('third-party/')}
# Runtime users need a standalone guide; architecture, research and historical
# validation summaries remain in the source review archive. Strip local links from
# the derived guide so the portable package never ships broken review links.
guide = (root/'docs/13-user-guide.md').read_text(encoding='utf-8')
guide = re.sub(r'\[([^\]\n]+)\]\(([^)]+)\)',
               lambda m: m.group(0) if re.match(r'^[a-z][a-z0-9+.-]*:', m[2], re.I) else m[1], guide)
portable['docs/13-user-guide.md'] = (guide + '\n架构、版本记录、命令完整参考和验证证据请查阅源码仓库或同版本源码审阅 ZIP；便携包仅包含本使用指南。\n').encode('utf-8')
portable['portable.txt'] = b'NetWorkbench portable mode: data and WebView2 cache are stored in ./data.\r\n'
portable['START-HERE.txt'] = (f'NetWorkbench {version} Windows x64 绿色便携版\r\n\r\n'
    '解压到可写目录，双击 NetWorkbench.exe；无需安装本程序，无需管理员权限。\r\n'
    '需要已安装 Microsoft Edge WebView2 Runtime；本包不捆绑或自动下载运行时。\r\n'
    'portable.txt 启用便携模式：数据库、密钥和浏览器缓存位于 EXE 旁 data 目录。\r\n'
    '退出后可移动整个目录；密钥绑定当前 Windows 用户，跨电脑/用户请用加密备份导出导入。\r\n'
    '本版使用 SQLite v13 / NWBK10，不迁移旧应用数据库，恢复仅接受 NWBK10；首次使用选择新空 data 目录，已有旧数据不会自动删除。\r\n'
    '真实设备自动写入、保存和清空保持关闭；可使用模拟实验室演练。\r\n'
    '使用说明：docs/13-user-guide.md；架构、版本与证据位于源码仓库或同版本源码审阅 ZIP。\r\n').encode('utf-8-sig')
portable['SHA256SUMS.txt'] = ''.join(hashlib.sha256(body).hexdigest()+'  '+name+'\n'
                                  for name, body in sorted(portable.items())).encode()
portable_archive = release/f'NetWorkbench-{version}-windows-amd64-portable.zip'
with zipfile.ZipFile(portable_archive, 'w', zipfile.ZIP_DEFLATED, compresslevel=9) as z:
    for name, body in sorted(portable.items()):
        z.writestr(name, body)
for output in [archive, portable_archive]:
    with zipfile.ZipFile(output) as z:
        if z.testzip() is not None:
            raise RuntimeError('ZIP CRC verification failed: '+str(output))
        for line in z.read('SHA256SUMS.txt').decode().splitlines():
            expected, name = line.split('  ', 1)
            if hashlib.sha256(z.read(name)).hexdigest() != expected:
                raise RuntimeError('Checksum verification failed: '+name)
(release/'SHA256SUMS.txt').write_text(''.join(hashlib.sha256(p.read_bytes()).hexdigest()+'  '+p.name+'\n'
                                           for p in [archive, portable_archive]), encoding='utf-8')
print(json.dumps({'portable_archive': str(portable_archive), 'bytes': portable_archive.stat().st_size,
                  'verified': 'Both archives: CRC and every SHA-256 entry'}, ensure_ascii=False, indent=2))
