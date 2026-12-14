"""Collect licenses from the actual Go toolchain for linked vendored dependencies."""
from pathlib import Path
import sys, shutil

def collect(package_file, destination, goroot):
    packages = Path(package_file).read_text().splitlines()
    dest = Path(destination)
    vendor = Path(goroot) / 'src' / 'vendor'
    for pkg in sorted(set(packages)):
        if not pkg.startswith('vendor/'):
            continue
        parts = pkg.split('/')[1:]
        if any(p in ('', '.', '..') for p in parts):
            raise ValueError(pkg)
        path = vendor.joinpath(*parts)
        found = False
        while path != vendor:
            for name in ('LICENSE', 'COPYING', 'NOTICE', 'PATENTS'):
                item = path / name
                if item.is_file():
                    shutil.copyfile(item, dest / ('Go-' + '-'.join(path.relative_to(vendor).parts) + '-' + name + '.txt'))
                    if name in ('LICENSE', 'COPYING'):
                        found = True
            path = path.parent
        if not found:
            raise RuntimeError('Missing license for ' + pkg)

if __name__ == '__main__':
    collect(*sys.argv[1:])
