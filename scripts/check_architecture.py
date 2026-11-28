"""Check frontend commands and review scope; Go import rules run in go test ./...."""
import json
import re
from pathlib import Path

root = Path(__file__).resolve().parents[1]
failures = []
for path in (root / 'frontend/src').rglob('*'):
    if path.suffix not in ['.ts', '.vue']:
        continue
    # Terminal query choices are read-only; no front-end command compilation is allowed.
    if re.search(r'(?m)["\'`]\s*(?:system-view|reset saved-configuration|ip route-static|port access vlan|save force)\b', path.read_text(encoding='utf-8')):
        failures.append(f'Front-end contains device write command: {path.relative_to(root)}')
catalog = json.loads((root/'profiles/catalog.json').read_text(encoding='utf-8'))
if catalog['driver_api_major'] != 4 or catalog['schema_version'] != 1:
    failures.append('Unsupported profile schema/API')
for profile in catalog['profiles']:
    if profile['certifications'] or profile['exact_software_allowlist']:
        failures.append('Review build cannot claim physical certification without a new reviewed release')
print(json.dumps({'check': 'architecture', 'failures': failures}, ensure_ascii=False, indent=2))
raise SystemExit(bool(failures))
