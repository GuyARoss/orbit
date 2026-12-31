# Copyright (c) 2021 Guy A. Ross
# This source code is licensed under the GNU GPLv3 found in the
# license file in the root directory of this source tree.

from pathlib import Path
import re
import subprocess


EXAMPLES = Path(__file__).resolve().parents[2] / "examples"


def build(example, audit_path, *flags):
    subprocess.run(
        ["./orbit", "build", f"--audit_path={audit_path}", *flags],
        cwd=example,
        check=True,
    )
    header, *pages = audit_path.read_text().splitlines()
    assert header == "audit: components"
    assert pages, "expected at least one page"
    return [page.split()[1] for page in pages]


def test_react_build(tmp_path):
    example = EXAMPLES / "basic-react"
    bundles = build(example, tmp_path / "page.audit", "--package_name=orbitgen")
    for bundle in bundles:
        assert (example / ".orbit" / "dist" / f"{bundle}.js").is_file()

    subprocess.run(
        ["go", "build", "-o", tmp_path / "server", "main.go"],
        cwd=example,
        check=True,
    )


def test_spa_build(tmp_path):
    dist = tmp_path / "dist"
    (bundle,) = build(
        EXAMPLES / "spa",
        tmp_path / "page.audit",
        "--spa_entry_path=./pages/app.jsx",
        f"--spa_out_dir={dist}",
    )
    assert (dist / f"{bundle}.js").is_file()
    assert (dist / "index.html").is_file()


def test_css_modules_across_client_and_static_builds(tmp_path):
    example = EXAMPLES / "basic-react"
    (tmp_path / "node_modules").symlink_to(example / "node_modules", target_is_directory=True)
    (tmp_path / "pages").mkdir()
    pages = {"Left": "11px", "Right": "22px"}
    for name, size in pages.items():
        (tmp_path / name).mkdir()
        (tmp_path / name / "styles.css").write_text(f".title {{ font-size: {size} }}")
        (tmp_path / "pages" / f"{name}.jsx").write_text(
            f'import styles from "../{name}/styles.css"\n'
            f'const {name} = () => <h1 className={{styles.title}}>{name}</h1>\n'
            f'export default {name}\n'
        )

    cli = example / "orbit"
    subprocess.run([cli, "build", "--audit_path=pages.audit"], cwd=tmp_path, check=True)
    audit = (tmp_path / "pages.audit").read_text().splitlines()[1:]
    keys = dict(line.split() for line in audit)
    dist = tmp_path / ".orbit/dist"
    client = {name: (dist / f"{key}.js").read_text() for name, key in keys.items()}

    subprocess.run([cli, "deploy"], cwd=tmp_path, check=True, timeout=30)
    classes = set()
    for name, size in pages.items():
        html = (tmp_path / "static" / f"{name}.html").read_text()
        head, body = html.split("</head>")
        match = re.search(r'<h1 class="([^"]+)"', body)
        assert match and "<script" not in html
        css_class = match.group(1)
        assert css_class not in classes
        classes.add(css_class)
        rule = f".{css_class}{{font-size:{size}}}"
        assert rule in "".join(head.split())
        assert rule in client[name]
        assert all(other not in head for other in pages.values() if other != size)
        # Node renders all pages in one bundle. Each client builds independently.
        hydration = (dist / f"{keys[name]}.js").read_text()
        assert f'"{css_class}"' in hydration
