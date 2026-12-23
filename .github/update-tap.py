"""Update the Argless tap using the source archive published by this build."""

import hashlib
import re
import sys
from pathlib import Path

tag, archive, formula = sys.argv[1:]
pattern = r"v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)"


def version(value):
    match = re.fullmatch(pattern, value)
    if not match:
        raise SystemExit(f"Invalid release tag: {value}")
    return tuple(map(int, match.groups()))


path = Path(formula)
text = path.read_text()
base = "https://github.com/fish0373/argless/releases/download/"
source = "argless_source.tar.gz"
urls = re.findall(r'^  url "' + re.escape(base) + r'([^/]+)/' + re.escape(source) + r'"$', text, re.M)
hashes = re.findall(r'^  sha256 "([0-9a-f]{64})"$', text, re.M)
if len(urls) != 1 or len(hashes) != 1:
    raise SystemExit("Expected one Argless release URL and SHA-256")
old = urls[0]
digest = hashlib.sha256(Path(archive).read_bytes()).hexdigest()
if version(tag) < version(old):
    sys.exit("Refusing to downgrade the tap")
if tag == old and digest != hashes[0]:
    sys.exit("The published checksum changed for the same version")
if tag != old:
    text = text.replace(base + old + "/", base + tag + "/")
    path.write_text(text.replace(hashes[0], digest))
