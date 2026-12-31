# Copyright (c) 2021 Guy A. Ross
# This source code is licensed under the GNU GPLv3 found in the
# license file in the root directory of this source tree.

"""Set the version of the current Orbit release and rebuild the documentation."""

import argparse
from pathlib import Path
import re
import subprocess


ROOT = Path(__file__).resolve().parents[1]
WEB = ROOT / "web"
DOCS = ROOT / "docs"
NUMBER = r"(?:0|[1-9][0-9]*)"
VERSION = rf"{NUMBER}\.{NUMBER}\.{NUMBER}"

# Only the first release in each changelog belongs to the current release.
FIELDS = {
    "cmd/version.go": rf'fmt\.Println\("version ({VERSION})"\)',
    "CHANGELOG.md": rf"^## ({VERSION}) \(",
    "web/components/layout.jsx": rf'className="version"[^>]*>v({VERSION})</a>',
    "web/pages/changes.jsx": rf"^\s*\['({VERSION})',",
}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("version", help="New version, e.g. 0.29.0 or v0.29.0")
    parser.add_argument("--dry-run", action="store_true", help="Preview without writing files")
    args = parser.parse_args()
    if not re.fullmatch(rf"v?{VERSION}", args.version):
        parser.error("expected MAJOR.MINOR.PATCH with an optional v prefix")
    version = args.version.lstrip("v")

    # Validate every field before changing any files.
    updates = {}
    previous = set()
    for name, pattern in FIELDS.items():
        path = ROOT / name
        text = path.read_text(encoding="utf-8")
        matches = list(re.finditer(pattern, text, re.MULTILINE))
        if not matches:
            parser.error(f"could not find the current version in {name}")
        if any(m.group(1) == version for m in matches[1:]):
            parser.error(f"{version} is already in the release history in {name}")
        current = matches[0]
        if current.group(1) != version:
            previous.add(current.group(1))
            updates[path] = text[:current.start(1)] + version + text[current.end(1):]

    if len(previous) > 1:
        parser.error("the CLI and documentation disagree on the current release")
    if updates:
        print(f"Orbit {previous.pop()} -> {version}", flush=True)
        for path in updates:
            print(path.relative_to(ROOT), flush=True)
    if args.dry_run:
        print("Would rebuild docs/ and verify the generated pages and search index.")
        return

    if not (WEB / "node_modules").is_dir():
        subprocess.run(["npm", "ci"], cwd=WEB, check=True)

    # Keep local edits intact if the renderer or the link checker fails.
    outputs = [DOCS / (page.stem + ".html") for page in (WEB / "pages").glob("*.jsx")]
    outputs.append(DOCS / "assets/search.js")
    original = {p: p.read_bytes() if p.exists() else None for p in [*updates, *outputs]}
    try:
        for path, text in updates.items():
            path.write_text(text, encoding="utf-8")
        subprocess.run(["npm", "run", "build"], cwd=WEB, check=True)
    except (OSError, subprocess.CalledProcessError, KeyboardInterrupt):
        for path, data in original.items():
            if data is None:
                path.unlink(missing_ok=True)
            elif not path.exists() or path.read_bytes() != data:
                path.write_bytes(data)
        raise
    print(f"Orbit version set to {version}.")


if __name__ == "__main__":
    main()
