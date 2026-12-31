# Copyright (c) 2021 Guy A. Ross
# This source code is licensed under the GNU GPLv3 found in the
# license file in the root directory of this source tree.

"""Check the static documentation, including local links and search targets."""

from html.parser import HTMLParser
import json
from pathlib import Path
from urllib.parse import urlsplit


ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"


class Page(HTMLParser):
    def __init__(self, path):
        super().__init__()
        self.ids = set()
        self.links = []
        self.headings = 0
        html = path.read_text(encoding="utf-8")
        self.feed(html)
        assert "$title" not in html and "$description" not in html, path
        assert self.headings == 1, f"{path} needs exactly one h1"

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == "h1":
            self.headings += 1
        if "id" in attrs:
            value = attrs["id"]
            assert value not in self.ids, f"Duplicate id {value}"
            self.ids.add(value)
        for attr in ("href", "src"):
            if attr in attrs:
                self.links.append(attrs[attr])


def check_link(source, link, pages):
    url = urlsplit(link)
    if url.scheme or url.netloc:
        return
    target = (DOCS / url.path).resolve() if url.path else source
    assert DOCS in target.parents and target.is_file(), f"{source.name} links to missing {link}"
    if url.fragment:
        assert url.fragment in pages[target].ids, f"{source.name} links to missing {link}"


def main():
    pages = {p: Page(p) for p in DOCS.glob("*.html")}
    expected = {p.stem for p in (ROOT / "web/pages").glob("*.jsx")}
    assert expected and expected == {p.stem for p in pages}, "Rebuild the static docs"
    for path, page in pages.items():
        for link in page.links:
            check_link(path, link, pages)

    index = DOCS / "assets/search.js"
    entries = json.loads(index.read_text(encoding="utf-8").split("=", 1)[1])
    for url, title, section, text in entries:
        check_link(index, url, pages)
        assert title and text and ("#" not in url or section), url
    assert {url for url, *_ in entries if "#" not in url} == {"./" + p.name for p in pages}
    print(f"Verified {len(pages)} pages and {len(entries)} search entries")


if __name__ == "__main__":
    main()
