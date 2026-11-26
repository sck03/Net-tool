"""Reject private/runtime/generated files in the Git index before commit or CI."""
import json
import subprocess
from pathlib import Path

from source_manifest import is_public_source


def main() -> int:
    root = Path(__file__).resolve().parents[1]
    entries = subprocess.check_output(['git', 'ls-files', '--stage', '-z'], cwd=root)
    failures = []
    count = 0
    for entry in entries.decode('utf-8').split('\0'):
        if not entry:
            continue
        metadata, name = entry.split('\t', 1)
        mode, _, stage = metadata.split()
        count += 1
        if stage != '0' or mode not in {'100644', '100755'}:
            failures.append(f'Unmerged or linked entry: {name}')
        if not is_public_source(name):
            failures.append(f'Not a public source path: {name}')
    print(json.dumps({'indexed_files': count, 'failures': failures}, ensure_ascii=False, indent=2))
    return int(bool(failures))


if __name__ == '__main__':
    raise SystemExit(main())
