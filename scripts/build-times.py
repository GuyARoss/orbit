# Copyright (c) 2021 Guy A. Ross
# This source code is licensed under the GNU GPLv3 found in the
# license file in the root directory of this source tree.

"""Compare development build times for the basic React example across Orbit revisions."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
from typing import List, Tuple

import matplotlib.pyplot as plt

SAMPLES = 5


def main(revisions: List[str]) -> None:
    labels = []
    durations = []
    for revision in revisions:
        with tempfile.TemporaryDirectory() as tmpdir:
            example, commit = setup_repo(Path(tmpdir), revision)
            duration = profile_build_cmd(revision, example)
            labels.append(commit if revision.startswith("commit@") else f"{revision}\n{commit}")
            durations.append(duration)
            print(f"{revision} ({commit}): {duration:.3f}s average over {SAMPLES} builds")

    fig, ax = plt.subplots(constrained_layout=True)
    bars = ax.bar(labels, durations, width=0.55)
    ax.set_title("Orbit development build times")
    ax.set_ylabel(f"Mean of {SAMPLES} builds (seconds)")
    ax.margins(y=0.15, x=0.2)
    ax.bar_label(bars, fmt="%.3f s", padding=4)
    fig.savefig("build-times.png")
    plt.close(fig)


def profile_build_cmd(tag: str, example: Path) -> float:
    # Older releases used --pacname. Probe once outside the timed builds.
    flags = subprocess.check_output(
        ["./orbit", "build", "--help"], cwd=example, text=True
    ).split()
    if "--package_name" in flags:
        package_flag = "--package_name"
    elif "--pacname" in flags:
        package_flag = "--pacname"
    else:
        raise RuntimeError(f"{tag} has no recognized build package flag")

    subprocess.run(["npm", "install", "--no-audit", "--no-fund"], cwd=example, check=True)
    env = os.environ.copy()
    webpack = example / "node_modules/webpack/package.json"
    if webpack.is_file() and json.loads(webpack.read_text())["version"].startswith("4."):
        # Webpack 4 needs the legacy provider for its build hashes on Node 18+.
        openssl = subprocess.check_output(["node", "-p", "process.versions.openssl"], text=True)
        if openssl.startswith("3."):
            env["NODE_OPTIONS"] = (env.get("NODE_OPTIONS", "") + " --openssl-legacy-provider").strip()

    command = ["./orbit", "build", f"{package_flag}=orbitgen", "--mode=development"]
    sum_of_times = 0.0
    for _ in range(SAMPLES):
        start_time = time.perf_counter()
        output = subprocess.check_output(command, cwd=example, env=env, text=True)
        sum_of_times += time.perf_counter() - start_time

        # Some Webpack versions of the CLI report failed builds with exit code 0.
        if "failed to bundle" in output or not any((example / ".orbit/dist").glob("*.js")):
            raise RuntimeError(f"{tag} did not produce a successful build.\n{output}")

    return sum_of_times / SAMPLES


def setup_repo(tmpdir: Path, tag: str) -> Tuple[Path, str]:
    repo = tmpdir / "orbit"
    clone = ["git", "clone"]
    if not tag.startswith("commit@"):
        clone.extend(["--depth", "1"])
        if tag != "latest":
            clone.extend(["--branch", tag])
    subprocess.run([*clone, "https://github.com/GuyARoss/orbit.git", repo], check=True)
    if tag.startswith("commit@"):
        subprocess.run(["git", "checkout", "--detach", tag[7:]], cwd=repo, check=True)
    revision = subprocess.check_output(
        ["git", "rev-parse", "--short", "HEAD"], cwd=repo, text=True
    ).strip()
    print(f"Benchmarking {tag} ({revision})", flush=True)
    example = repo / "examples/basic-react"
    subprocess.run(["go", "build", "-o", example / "orbit", "."], cwd=repo, check=True)
    return example, revision


if __name__ == "__main__":
    main(["master", "feat/esbuild"])
