"""Focused regression for private material accidentally entering source bundles."""
import tempfile
import unittest
from pathlib import Path

from source_manifest import is_public_source, public_source_files


class SourceManifestTests(unittest.TestCase):
    def test_rejects_private_and_generated_paths(self):
        for name in [
            'local-only/site/plan.md', 'docs/deployments/site.md',
            'docs/evidence/report.json', 'scripts/build_unit_handbooks.py',
            'runtime-data/review/metadata.db', 'build/release/old.zip',
            'frontend/node_modules/package/index.ts', 'scripts/__pycache__/tool.pyc',
            'docs/export.db', 'docs/screenshot.png', '../README.md',
        ]:
            with self.subTest(name=name):
                self.assertFalse(is_public_source(name))

    def test_package_selection_uses_same_boundary(self):
        public = ['README.md', 'internal/domain/model.go', 'frontend/src/App.vue',
                  'docs/architecture.md', 'scripts/check_docs.py']
        private = ['docs/deployments/site.md', 'docs/evidence/check.json',
                   'local-only/site/generator.py', 'scripts/__pycache__/old.py']
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory).resolve()
            for name in public + private:
                path = root / name
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text('fixture', encoding='utf-8')
            selected = [p.relative_to(root).as_posix() for p in public_source_files(root)]
            self.assertEqual(sorted(public), sorted(selected))


if __name__ == '__main__':
    unittest.main()
