"""List lines that follow the end of a multi-line statement without a blank line.

Run from the repository root. Prints nothing and exits 0 when the code is clean.
"""
import pathlib
import re
import sys

found = 0
for path in sorted(pathlib.Path('apps/api').rglob('*.go')):
    lines = path.read_text(encoding='utf-8').splitlines()
    for number, (end, following) in enumerate(zip(lines, lines[1:]), start=2):
        indent = len(end) - len(end.lstrip('\t'))
        closes = indent > 0 and re.fullmatch(r'[}\)\]]+(\(\))?', end.strip())
        same_level = following.startswith('\t' * indent) and not following.startswith('\t' * (indent + 1))
        continues = re.match(r'\s*($|[}\)\]]|case |default:|else|defer |t\.Cleanup\()', following)
        # A wrapped call can also end mid-line, followed by a less indented statement.
        next_indent = len(following) - len(following.lstrip('\t'))
        wrapped = end.rstrip().endswith(')') and 0 < next_indent < indent
        if ((closes and same_level) or wrapped) and not continues:
            found += 1
            print(f'{path.as_posix()}:{number}: {following.strip()}')

sys.exit(1 if found else 0)
