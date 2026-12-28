"""Generate the public build marker and checksums; never contacts a registry."""
import argparse
import datetime as dt
import hashlib
import json
from pathlib import Path
import re


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--revision', required=True)
    parser.add_argument('--number', type=int, required=True)
    parser.add_argument('--time', required=True, help='UTC: YYYY-MM-DDTHH:MM:SSZ')
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('artifacts', nargs='+', type=Path)
    args = parser.parse_args()
    if not re.fullmatch('[0-9a-f]{40}', args.revision) or not 0 < args.number < 2**63:
        parser.error('Expected a Git commit SHA and a positive 63-bit build number')
    parsed = dt.datetime.strptime(args.time, '%Y-%m-%dT%H:%M:%SZ')
    if parsed.strftime('%Y-%m-%dT%H:%M:%SZ') != args.time:
        parser.error('Use a canonical UTC timestamp')
    sums = {}
    for path in args.artifacts:
        if not re.fullmatch('[a-zA-Z0-9][a-zA-Z0-9._-]*', path.name) or path.name in sums or path.name in ('SHA256SUMS', 'build.md'):
            parser.error('Invalid or duplicate attachment name')
        with path.open('rb') as f:
            sums[path.name] = hashlib.file_digest(f, 'sha256').hexdigest()
    args.output.mkdir(parents=True, exist_ok=True)
    info = dict(number=str(args.number), revision=args.revision, time=args.time)
    with (args.output / 'build.md').open('x', encoding='utf-8', newline='\n') as f:
        f.write('<!-- wzxjdssh-build:' + json.dumps(info, separators=(',', ':')) + ' -->\n')
    with (args.output / 'SHA256SUMS').open('x', encoding='utf-8', newline='\n') as f:
        for name, value in sorted(sums.items()):
            f.write(f'{value}  {name}\n')


if __name__ == '__main__':
    main()
