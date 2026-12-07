#!/usr/bin/env python3
"""Check the static site the way GitHub Pages serves it.

GitHub Pages publishes the repository's ``website/`` directory at
``https://<owner>.github.io/<repo>/``. Root-relative URLs such as
``/assets/styles.css`` therefore break. This script:

1. rejects root-relative ``href``/``src`` values in HTML and ``url("/...")`` in
   CSS;
2. copies ``website/`` under a ``/haven/`` prefix;
3. serves that copy over HTTP and crawls every internal link and asset;
4. fails on any non-200 response.

Run from anywhere: ``python3 scripts/check_site.py``.
"""

from __future__ import annotations

import http.server
import os
import posixpath
import re
import shutil
import sys
import tempfile
import threading
import urllib.error
import urllib.parse
import urllib.request
from html.parser import HTMLParser

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SITE = os.path.join(ROOT, "website")
PREFIX = "/haven/"

ROOT_RELATIVE = re.compile(r'(?:href|src)="(/[^"/][^"]*|/)"')
CSS_ROOT = re.compile(r'url\("/[^"]*"\)')
SKIP_SCHEMES = ("mailto:", "tel:", "data:", "javascript:", "blob:")


class LinkParser(HTMLParser):
    def __init__(self) -> None:
        super().__init__()
        self.links: list[str] = []

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        for key, value in attrs:
            if key in ("href", "src") and value:
                self.links.append(value)


def scan_root_relative() -> list[str]:
    problems: list[str] = []
    for dirpath, _, files in os.walk(SITE):
        for name in files:
            path = os.path.join(dirpath, name)
            rel = os.path.relpath(path, ROOT)
            if name.endswith(".html"):
                with open(path, encoding="utf-8") as handle:
                    for number, line in enumerate(handle, 1):
                        if ROOT_RELATIVE.search(line):
                            problems.append(f"{rel}:{number}: root-relative URL")
            elif name.endswith(".css"):
                with open(path, encoding="utf-8") as handle:
                    for number, line in enumerate(handle, 1):
                        if CSS_ROOT.search(line):
                            problems.append(f"{rel}:{number}: root-relative url()")
    return problems


def crawl(origin: str) -> tuple[int, list[str]]:
    seen: set[str] = set()
    queue = [origin + PREFIX]
    for dirpath, _, files in os.walk(SITE):
        for name in files:
            if name.endswith(".html"):
                rel = os.path.relpath(os.path.join(dirpath, name), SITE).replace(os.sep, "/")
                queue.append(origin + PREFIX + rel)
    errors: list[str] = []
    checked = 0

    while queue:
        url = queue.pop(0)
        if url in seen:
            continue
        seen.add(url)
        checked += 1
        try:
            with urllib.request.urlopen(url, timeout=15) as response:
                status = response.status
                content_type = response.headers.get("content-type", "")
                body = response.read()
        except urllib.error.HTTPError as error:
            errors.append(f"{url}: HTTP {error.code}")
            continue
        except Exception as error:  # noqa: BLE001 - report the URL and keep going
            errors.append(f"{url}: {error}")
            continue

        if status != 200:
            errors.append(f"{url}: HTTP {status}")
            continue

        if not body:
            continue

        if "text/css" in content_type:
            css = body.decode("utf-8", "replace")
            for match in re.finditer(r"url\(\s*['\"]?([^'\")]+)['\"]?\s*\)", css):
                link = match.group(1).strip()
                if link.startswith(SKIP_SCHEMES) or link.startswith("data:"):
                    continue
                target = urllib.parse.urljoin(url, link)
                target = urllib.parse.urldefrag(target)[0]
                if target.startswith(origin + PREFIX) and target not in seen:
                    queue.append(target)
            continue

        if "text/html" not in content_type:
            continue

        parser = LinkParser()
        parser.feed(body.decode("utf-8", "replace"))
        for link in parser.links:
            if link.startswith(SKIP_SCHEMES) or link.startswith("#"):
                continue
            if "://" in link and not link.startswith(origin):
                continue
            target = urllib.parse.urljoin(url, link)
            target = urllib.parse.urldefrag(target)[0]
            if not target.startswith(origin + PREFIX):
                continue
            if target not in seen:
                queue.append(target)

    return checked, errors


def main() -> int:
    if not os.path.isdir(SITE):
        print(f"missing site directory: {SITE}", file=sys.stderr)
        return 1

    problems = scan_root_relative()
    if problems:
        print("Root-relative URLs break the GitHub Pages subpath:", file=sys.stderr)
        for problem in problems:
            print(f"  {problem}", file=sys.stderr)
        return 1

    with tempfile.TemporaryDirectory(prefix="haven-site-") as temp:
        destination = os.path.join(temp, PREFIX.strip("/"))
        shutil.copytree(SITE, destination)

        class QuietHandler(http.server.SimpleHTTPRequestHandler):
            def __init__(self, *args, **kwargs):
                super().__init__(*args, directory=temp, **kwargs)

            def log_message(self, *args):
                pass

        handler = QuietHandler
        server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), handler)
        port = server.server_address[1]
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        origin = f"http://127.0.0.1:{port}"
        try:
            checked, errors = crawl(origin)
        finally:
            server.shutdown()
            server.server_close()

    if errors:
        print("Broken links under the Pages subpath:", file=sys.stderr)
        for error in errors:
            print(f"  {error}", file=sys.stderr)
        return 1

    print(f"Site OK: {checked} URLs checked under {PREFIX}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
