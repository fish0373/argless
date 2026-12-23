"""Update the Argless tap using the binary archives published by this build."""

import hashlib
import re
import sys
from pathlib import Path

tag, dist, formula = sys.argv[1:]
pattern = r"v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)"


def version(value):
    match = re.fullmatch(pattern, value)
    if not match:
        raise SystemExit(f"Invalid release tag: {value}")
    return tuple(map(int, match.groups()))


path = Path(formula)
text = path.read_text()
versions = re.findall(r'^  version "([^"]+)"$', text, re.M)
if len(versions) != 1:
    sys.exit("Expected one formula version")
old = "v" + versions[0]
if version(tag) < version(old):
    sys.exit("Refusing to downgrade the tap")

for system in ("darwin", "linux"):
    for arch in ("amd64", "arm64"):
        name = f"argless_{system}_{arch}.tar.gz"
        digest = hashlib.sha256((Path(dist) / name).read_bytes()).hexdigest()
        url = "https://github.com/fish0373/argless/releases/download/v#{version}/" + name
        block = r'^(      url "' + re.escape(url) + r'"\n      sha256 ")[0-9a-f]{64}"$'
        text, count = re.subn(block, rf'\g<1>{digest}"', text, flags=re.M)
        if count != 1:
            sys.exit(f"Expected one URL and SHA-256 for {name}")

if tag == old:
    if text != path.read_text():
        sys.exit("The published checksums changed for the same version")
else:
    text = text.replace(f'  version "{old[1:]}"', f'  version "{tag[1:]}"')
    text = re.sub(r"^  revision [0-9]+\n", "", text, flags=re.M)
    path.write_text(text)
