"""Verify a quiescent, trusted local package. Integrity, not authenticity."""
from pathlib import Path, PurePosixPath
import hashlib
import os
import re
import stat


def verify(root):
    root = Path(root)
    # Reject an explicitly symlinked root as well as symlinked entries.
    st = root.lstat()
    if not stat.S_ISDIR(st.st_mode) or getattr(st, 'st_file_attributes', 0) & 0x400:
        raise ValueError('root is not a plain directory')
    manifest = root/'SHA256SUMS.txt'
    if not stat.S_ISREG(manifest.lstat().st_mode):
        raise ValueError('manifest is not a regular file')
    expected = {}
    for line in manifest.read_text(encoding='ascii').splitlines():
        h, sep, rel = line.partition('  ')
        p = PurePosixPath(rel)
        if (not sep or not re.fullmatch(r'[0-9a-f]{64}', h) or not rel or p.is_absolute()
                or p.as_posix() != rel or '..' in p.parts or '\\' in rel or ':' in rel
                or any(ord(c) < 32 or ord(c) == 127 for c in rel)
                or rel == 'SHA256SUMS.txt' or rel in expected):
            raise ValueError('invalid manifest')
        expected[rel] = h
    if not expected:
        raise ValueError('empty manifest')
    actual = set()
    def walk_error(exc):
        raise exc
    for directory, dirs, files in os.walk(root, followlinks=False, onerror=walk_error):
        for name in dirs + files:
            path = Path(directory)/name
            st = path.lstat()
            if stat.S_ISLNK(st.st_mode) or getattr(st, 'st_file_attributes', 0) & 0x400:
                raise ValueError('link or reparse point rejected')
            if name in dirs:
                if not stat.S_ISDIR(st.st_mode):
                    raise ValueError('not a directory')
                continue
            if not stat.S_ISREG(st.st_mode):
                raise ValueError('nonregular file rejected')
            if path != manifest:
                actual.add(path.relative_to(root).as_posix())
    if actual != set(expected):
        raise ValueError('manifest coverage mismatch')
    for rel, h in expected.items():
        with (root/rel).open('rb') as f:
            if hashlib.file_digest(f, 'sha256').hexdigest() != h:
                raise ValueError('file digest mismatch: '+rel)
    return len(expected)

if __name__ == '__main__':
    try:
        print(f'PASS: {verify(Path(__file__).resolve().parents[1])} SHA-256 files; complete manifest coverage')
    except (OSError, ValueError) as e:
        raise SystemExit(str(e)) from None
