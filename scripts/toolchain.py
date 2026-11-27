"""Resolve the pinned Go compiler without a duplicate workspace installation."""
import os
import re
import shutil
from pathlib import Path


def find_go(root: Path) -> str:
    installed = shutil.which('go')
    if installed:
        return installed
    version = re.search(r'(?m)^toolchain (go\S+)', (root / 'go.mod').read_text(encoding='utf-8'))
    if version and os.name == 'nt':
        cache = Path(os.environ.get('GOPATH', str(Path.home() / 'go')).split(os.pathsep)[0])
        candidate = cache / 'pkg/mod/golang.org' / f'toolchain@v0.0.1-{version[1]}.windows-amd64/bin/go.exe'
        if candidate.is_file():
            return str(candidate)
    return 'go'
