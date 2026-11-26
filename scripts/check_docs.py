"""Validate planning links, source IDs, JSON and fenced-block balance offline.

This checks documentation integrity only, not application or device behavior.
"""
import json
import re
from pathlib import Path
from urllib.parse import unquote, urlsplit
from source_manifest import is_public_source, public_source_files

root = Path(__file__).resolve().parents[1]
documents = [p for p in public_source_files(root) if p.suffix == '.md']
failures = []
link_count = 0

def without_fences(text):
    return re.sub(r'^```[^\n]*\n.*?^```\s*$', '', text, flags=re.M | re.S)

def anchors(path):
    content = without_fences(path.read_text(encoding='utf-8'))
    result = set()
    for heading in re.findall(r'^#{1,6}\s+(.+)$', content, re.M):
        slug = re.sub(r'[^\w\-\s]', '', heading.lower())
        result.add(re.sub(r'\s', '-', slug.strip()))
    result.update(re.findall(r'<a\s+id="([^"]+)"', content))
    return result

for path in documents:
    text = path.read_text(encoding='utf-8')
    if '\ufffd' in text:
        failures.append(f'{path}: Unicode replacement character')
    if len(re.findall(r'^```', text, re.M)) % 2:
        failures.append(f'{path}: unbalanced code fence')
    for match in re.finditer(r'\[[^\]\n]+\]\(([^\n]+?)\)', without_fences(text)):
        target = match.group(1).strip().strip('<>')
        if re.match(r'^[a-z][a-z0-9+.-]*:', target, re.I):
            continue
        parsed = urlsplit(target)
        resolved = (path.parent / unquote(parsed.path)).resolve() if parsed.path else path
        link_count += 1
        if not resolved.is_relative_to(root) or not is_public_source(resolved.relative_to(root).as_posix()):
            failures.append(f'{path.relative_to(root)}: non-public source link {target}')
        elif not resolved.exists():
            failures.append(f'{path.relative_to(root)}: missing {target}')
        elif parsed.fragment and resolved.suffix == '.md' and unquote(parsed.fragment).lower() not in anchors(resolved):
            failures.append(f'{path.relative_to(root)}: missing anchor {target}')

index = json.loads((root / 'docs/research/source-index.json').read_text(encoding='utf-8'))
source_ids = [source['id'] for source in index['sources']]
if len(source_ids) != len(set(source_ids)):
    failures.append('Duplicate source ID')
reference_anchors = anchors(root / 'docs/references.md')
for source in index['sources']:
    if source['reference_id'].lower() not in reference_anchors:
        failures.append(f'Unmapped source {source["id"]}')
    for key in ('sha256', 'extracted_text_sha256'):
        if not re.fullmatch(r'[a-f0-9]{64}', source[key]):
            failures.append(f'Invalid {key} for {source["id"]}')

report = {'documents': len(documents), 'local_links_checked': link_count, 'sources': len(source_ids), 'failures': failures,
          'scope': 'Offline documentation integrity only; remote availability and application behavior are not tested.'}
print(json.dumps(report, ensure_ascii=False, indent=2))
raise SystemExit(bool(failures))
