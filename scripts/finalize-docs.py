# Copyright (c) 2021 Guy A. Ross
# This source code is licensed under the GNU GPLv3 found in the
# license file in the root directory of this source tree.

"""Add page metadata and an offline search index to Orbit's static export."""

from html import escape
from html.parser import HTMLParser
import json
from pathlib import Path
import shutil


ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"


class Page(HTMLParser):
    def __init__(self, path):
        super().__init__()
        self.url = "./" + path.name
        self.entries = []
        self.capture = None

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == "main":
            self.title = attrs["data-title"]
            self.description = attrs["data-description"]
            self.entries.append([self.url, self.title, "", self.description])
        elif tag == "section":
            self.entries.append([self.url + "#" + attrs["id"], self.title, "", ""])
            self.capture = 3
        elif tag == "h2":
            self.capture = 2

    def handle_endtag(self, tag):
        if tag == "h2":
            self.capture = 3
        elif tag == "section":
            self.capture = None
        elif self.capture and tag in {"p", "li", "td", "th", "h3", "pre", "div"}:
            self.entries[-1][self.capture] += " "

    def handle_data(self, data):
        if self.capture:
            self.entries[-1][self.capture] += data


def main():
    entries = []
    for path in sorted(DOCS.glob("*.html")):
        page = Page(path)
        html = path.read_text(encoding="utf-8")
        page.feed(html)
        if not page.entries:
            raise ValueError(f"Missing documentation content in {path}. Check the SSR output.")
        title = page.title if path.stem == "index" else page.title + " · Orbit Docs"
        html = html.replace("<!doctype html><head>", '<!doctype html><html lang="en"><head>')
        html = html.replace("$title", escape(title)).replace("$description", escape(page.description))
        path.write_text(html, encoding="utf-8")
        for item in page.entries:
            item[3] = " ".join(item[3].split())
            entries.append(item)

    assets = DOCS / "assets"
    # A script also works directly from file://, where fetch is restricted.
    index = json.dumps(entries, ensure_ascii=False, indent=2)
    (assets / "search.js").write_text("window.orbitDocs = " + index + "\n", encoding="utf-8")
    modules = ROOT / "web" / "node_modules"
    for name in ("inter", "jetbrains-mono"):
        font = modules / "@fontsource-variable" / name
        shutil.copyfile(font / "files" / f"{name}-latin-wght-normal.woff2", assets / f"{name}.woff2")
        shutil.copyfile(font / "LICENSE", assets / f"{name}-license.txt")
    shutil.copyfile(modules / "lucide-react" / "LICENSE", assets / "lucide-license.txt")


if __name__ == "__main__":
    main()
