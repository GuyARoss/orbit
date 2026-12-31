# Copyright (c) 2021 Guy A. Ross
# This source code is licensed under the GNU GPLv3 found in the
# license file in the root directory of this source tree.

"""Preview the static site and rebuild it when documentation sources change."""

from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
import subprocess


def sources():
    return {path: path.stat().st_mtime_ns
            for folder in ("components", "pages", "public")
            for path in Path(folder).glob("*") if path.is_file()}


class Preview(ThreadingHTTPServer):
    def service_actions(self):
        current = sources()
        if current != self.previous:
            self.previous = current
            subprocess.run(["npm", "run", "build"])


if __name__ == "__main__":
    handler = partial(SimpleHTTPRequestHandler, directory="../docs")
    with Preview(("127.0.0.1", 8080), handler) as server:
        server.previous = sources()
        print("Orbit Docs at http://127.0.0.1:8080", flush=True)
        try:
            server.serve_forever()
        except KeyboardInterrupt:
            pass
