"""Public source boundaries shared by packaging, docs and the Git index check.

Deployment material belongs in local-only/. Adding a new source tree or file
type requires updating this manifest; arbitrary workspace files are not shipped.
"""
from pathlib import Path, PurePosixPath

SOURCE_FILES = frozenset({
    '.gitignore', '.gitattributes', 'README.md', 'THIRD_PARTY_NOTICES.md',
    'Build-Portable.cmd', 'go.mod', 'go.sum', 'wails.json', 'main_windows.go',
    'frontend/assets.go', 'frontend/index.html', 'frontend/package.json',
    'frontend/package-lock.json', 'frontend/tsconfig.json', 'frontend/tsconfig.tests.json',
    'frontend/vite.config.ts', 'frontend/playwright.config.ts',
    'build/appicon.png', 'build/windows/icon.ico', 'build/windows/info.json',
    'build/windows/wails.exe.manifest', 'profiles/catalog.json',
})
SOURCE_TREES = {
    'internal': {'.go'},
    'cmd': {'.go'},
    'frontend/src': {'.vue', '.ts', '.css'},
    'frontend/tests': {'.ts'},
    'scripts': {'.py', '.ps1'},
    '.github/workflows': {'.yml', '.yaml'},
    'docs': {'.md', '.json'},
}
EXCLUDED_TREES = ('docs/deployments', 'docs/evidence')
EXCLUDED_FILES = {'scripts/build_unit_handbooks.py'}
EXCLUDED_PARTS = {'__pycache__', 'node_modules', '.git'}


def is_public_source(name: str) -> bool:
    path = PurePosixPath(name.replace('\\', '/'))
    if path.is_absolute() or '..' in path.parts or EXCLUDED_PARTS.intersection(path.parts):
        return False
    name = path.as_posix()
    if name in EXCLUDED_FILES or any(path.is_relative_to(tree) for tree in EXCLUDED_TREES):
        return False
    return name in SOURCE_FILES or any(
        path.is_relative_to(tree) and path.suffix in suffixes
        for tree, suffixes in SOURCE_TREES.items()
    )


def public_source_files(root: Path) -> list[Path]:
    root = root.resolve()
    paths = {root / name for name in SOURCE_FILES}
    for tree in SOURCE_TREES:
        paths.update((root / tree).rglob('*'))
    result = []
    for path in sorted(paths):
        if not is_public_source(path.relative_to(root).as_posix()):
            continue
        # Never follow a source file or a parent junction into local/private data.
        if path.resolve() != path.absolute() or path.is_symlink():
            raise ValueError(f'Source path must not be a link: {path.relative_to(root)}')
        if path.is_file():
            result.append(path)
    return result
