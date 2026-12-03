#!/usr/bin/env python3
"""Shared build, mock server, HTML inspection, and headless Chromium helpers."""

from __future__ import annotations

import atexit
import base64
import contextlib
import functools
import html.parser
import http.server
import json
import os
import re
import shutil
import socket
import struct
import subprocess
import tempfile
import threading
import time
import urllib.parse
import urllib.request
import zlib
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parents[2]
DEFAULT_HUGO = os.environ.get("SYNA_TEST_HUGO_BIN") or shutil.which("hugo") or "hugo"
DEFAULT_CHROMIUM = shutil.which("chromium") or shutil.which("google-chrome") or "/usr/bin/chromium"

_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))

_HUGO_BIN = DEFAULT_HUGO
_THEME_ROOT = Path(os.environ.get("SYNA_TEST_THEME_ROOT") or REPO_ROOT).resolve()
_ARTIFACTS_DIR: Path | None = (
    Path(os.environ["SYNA_TEST_ARTIFACTS_DIR"]).resolve()
    if os.environ.get("SYNA_TEST_ARTIFACTS_DIR")
    else None
)
_ARTIFACT_COUNTER = 0


def set_hugo_bin(path: str) -> None:
    global _HUGO_BIN
    _HUGO_BIN = path
    os.environ["SYNA_TEST_HUGO_BIN"] = path


def get_hugo_bin() -> str:
    return os.environ.get("SYNA_TEST_HUGO_BIN") or _HUGO_BIN


def set_theme_root(path: Path | str) -> None:
    global _THEME_ROOT
    _THEME_ROOT = Path(path).resolve()
    os.environ["SYNA_TEST_THEME_ROOT"] = str(_THEME_ROOT)


def get_theme_root() -> Path:
    env_val = os.environ.get("SYNA_TEST_THEME_ROOT")
    return Path(env_val).resolve() if env_val else _THEME_ROOT


def set_artifacts_dir(path: Path | str | None) -> None:
    global _ARTIFACTS_DIR
    if path is None:
        _ARTIFACTS_DIR = None
        os.environ.pop("SYNA_TEST_ARTIFACTS_DIR", None)
    else:
        _ARTIFACTS_DIR = Path(path).resolve()
        os.environ["SYNA_TEST_ARTIFACTS_DIR"] = str(_ARTIFACTS_DIR)


def get_artifacts_dir() -> Path | None:
    env_val = os.environ.get("SYNA_TEST_ARTIFACTS_DIR")
    if env_val:
        return Path(env_val).resolve()
    return _ARTIFACTS_DIR


def find_dart_sass_dir(theme_root: Path | None = None) -> Path | None:
    base = theme_root or get_theme_root()
    roots = [base] if base == REPO_ROOT else [base, REPO_ROOT]
    for root in roots:
        node_modules = root / "node_modules"
        if not node_modules.is_dir():
            continue
        for candidate in sorted(node_modules.glob("sass-embedded-*/dart-sass")):
            exe = candidate / "sass"
            if exe.is_file() and subprocess.run([str(exe), "--version"], capture_output=True).returncode == 0:
                return candidate
    return None


DART_SASS_DIR = find_dart_sass_dir()


def _make_png_1x1() -> bytes:
    def chunk(ctype: bytes, data: bytes) -> bytes:
        crc = zlib.crc32(ctype + data) & 0xFFFFFFFF
        return struct.pack("!I", len(data)) + ctype + data + struct.pack("!I", crc)

    ihdr = struct.pack("!IIBBBBB", 1, 1, 8, 6, 0, 0, 0)
    idat = zlib.compress(b"\x00\x00\x00\x00\xff")
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", ihdr) + chunk(b"IDAT", idat) + chunk(b"IEND", b"")


# Valid 1x1 RGBA PNG bytes for page-level image resource & resize (.Fill) tests.
PNG_1X1 = _make_png_1x1()

SVG_SAMPLE = (
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16">'
    '<circle cx="8" cy="8" r="6" fill="currentColor"/></svg>\n'
)


def base_config(extra: str = "", base_url: str = "https://example.test/") -> str:
    theme_name = get_theme_root().name
    return (
        f'baseURL = "{base_url}"\n'
        f'title = "Syna Test"\n'
        f'theme = "{theme_name}"\n'
        f'locale = "en-us"\n'
        f'defaultContentLanguage = "en"\n'
        f'disableKinds = ["rss", "taxonomy"]\n'
        f'[params.custom]\n'
        f'  favicon = "favicon.ico"\n'
        f"{extra}"
    )


def write_files(root: Path, files: dict[str, str | bytes]) -> None:
    for rel_path, content in files.items():
        path = root / rel_path
        path.parent.mkdir(parents=True, exist_ok=True)
        if isinstance(content, bytes):
            path.write_bytes(content)
        else:
            path.write_text(content, encoding="utf-8")


def run_hugo(
    site_dir: Path,
    args: list[str] | None = None,
    expect_ok: bool = True,
    extra_env: dict[str, str] | None = None,
    allow_warnings: bool = False,
    timeout: float = 30.0,
    use_theme: bool = True,
    destination: Path | None = None,
) -> subprocess.CompletedProcess[str]:
    theme_root = get_theme_root()
    env = {
        k: v
        for k, v in os.environ.items()
        if not k.startswith("HUGO_") and "PROXY" not in k.upper()
    }
    env["GOMAXPROCS"] = "2"
    env["HUGO_RESOURCEDIR"] = str(site_dir / "resources")
    dart_sass_dir = find_dart_sass_dir(theme_root)
    if dart_sass_dir and dart_sass_dir.is_dir():
        env["PATH"] = f"{dart_sass_dir}:{env.get('PATH', '')}"
    if extra_env:
        env.update(extra_env)

    hugo_raw = get_hugo_bin()
    hugo_path = Path(hugo_raw)
    hugo_bin = str(hugo_path.resolve()) if hugo_path.exists() else (shutil.which(hugo_raw) or hugo_raw)

    cmd = [
        hugo_bin,
        "--source",
        str(site_dir),
    ]
    if destination is not None and (not args or "--destination" not in args):
        cmd.extend(["--destination", str(destination)])
    if use_theme and (not args or "--themesDir" not in args):
        cmd.extend(["--themesDir", str(theme_root.parent)])
    cmd.extend(["--logLevel", "info"])
    if not args or "--cacheDir" not in args:
        cmd.extend(["--cacheDir", str(site_dir / "cache"), "--ignoreCache"])
    if args:
        cmd.extend(args)

    proc = subprocess.run(cmd, env=env, text=True, capture_output=True, timeout=timeout)
    combined = f"{proc.stdout}\n{proc.stderr}"
    if get_artifacts_dir() is not None:
        (site_dir / "command.json").write_text(json.dumps(cmd, indent=2), encoding="utf-8")
        (site_dir / "build.log").write_text(combined, encoding="utf-8")
        (site_dir / "build-result.json").write_text(
            json.dumps(
                {
                    "exit_code": proc.returncode,
                    "expected_success": expect_ok,
                    "environment": {
                        "GOMAXPROCS": env["GOMAXPROCS"],
                        "HUGO_RESOURCEDIR": env["HUGO_RESOURCEDIR"],
                    },
                },
                indent=2,
            ),
            encoding="utf-8",
        )
    if expect_ok:
        if proc.returncode != 0:
            raise AssertionError(f"Hugo failed (exit {proc.returncode}):\n{combined}")
        if not allow_warnings:
            for line in combined.splitlines():
                if re.search(r"^(WARN|ERROR)\b|\bdeprecated\b", line, re.IGNORECASE):
                    raise AssertionError(
                        f"Unexpected Hugo warning/deprecation:\n{line}\nFull output:\n{combined}"
                    )
    return proc


@contextlib.contextmanager
def built_site(
    files: dict[str, str | bytes],
    extra_config: str = "",
    args: list[str] | None = None,
    expect_ok: bool = True,
    extra_env: dict[str, str] | None = None,
    allow_warnings: bool = False,
    base_url: str = "https://example.test/",
    minimal_assets: bool = False,
):
    global _ARTIFACT_COUNTER
    artifacts_dir = get_artifacts_dir()
    if artifacts_dir is not None:
        artifacts_dir.mkdir(parents=True, exist_ok=True)
        _ARTIFACT_COUNTER += 1
        site = artifacts_dir / f"site-{_ARTIFACT_COUNTER:03d}"
        site.mkdir(parents=True, exist_ok=False)
        tmp_cm = contextlib.nullcontext(site)
    else:
        tmp_cm = tempfile.TemporaryDirectory()

    with tmp_cm as tmp:
        site = Path(tmp)
        payload: dict[str, str | bytes] = dict(files)
        if "hugo.toml" not in payload and "config.toml" not in payload:
            payload["hugo.toml"] = base_config(extra=extra_config, base_url=base_url)
        if minimal_assets:
            payload.setdefault("assets/styles/index.scss", ".s{color:#000}\n")
        write_files(site, payload)
        proc = run_hugo(
            site,
            args=args,
            expect_ok=expect_ok,
            extra_env=extra_env,
            allow_warnings=allow_warnings,
        )
        yield site, site / "public", proc


class _FastThreadingHTTPServer(http.server.ThreadingHTTPServer):
    daemon_threads = True
    allow_reuse_address = True


class _MockGitHubHandler(http.server.BaseHTTPRequestHandler):
    def __init__(
        self,
        *args,
        mode: str = "ok",
        payload: Any = None,
        status: int | None = None,
        content_type: str = "application/json",
        **kwargs,
    ):
        self.mode = mode
        self.payload = payload
        self.status = status
        self.content_type = content_type
        super().__init__(*args, **kwargs)

    def log_message(self, format, *args):
        return

    def do_GET(self):
        if self.payload is not None or self.status is not None:
            status = self.status if self.status is not None else 200
            raw = self.payload if self.payload is not None else b""
            if isinstance(raw, bytes):
                body = raw
            elif isinstance(raw, str):
                body = raw.encode("utf-8")
            else:
                body = json.dumps(raw).encode("utf-8")
            self.send_response(status)
            self.send_header("Content-Type", self.content_type)
            self.send_header("Connection", "close")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
            return

        if self.mode == "error":
            body = b"not found"
            self.send_response(404)
            self.send_header("Connection", "close")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
            return

        payload = [
            {
                "name": "syna-core",
                "fork": False,
                "svn_url": "https://example.test/syna-core",
                "stargazers_count": 42,
                "updated_at": "2026-01-15T12:00:00Z",
                "description": "Primary non-fork repo",
            },
            {
                "name": "forked-repo",
                "fork": True,
                "svn_url": "https://example.test/forked-repo",
                "stargazers_count": 999,
                "updated_at": "2026-01-15T12:00:00Z",
                "description": "Should be filtered when display_forks=false",
            },
        ]
        body = json.dumps(payload).encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Connection", "close")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


@contextlib.contextmanager
def mock_http_endpoint(
    body: str | bytes | Any,
    status: int = 200,
    content_type: str = "application/json",
):
    handler = functools.partial(
        _MockGitHubHandler,
        payload=body,
        status=status,
        content_type=content_type,
    )
    server = _FastThreadingHTTPServer(("127.0.0.1", 0), handler)
    thread = threading.Thread(target=server.serve_forever, kwargs={"poll_interval": 0.02}, daemon=True)
    thread.start()
    try:
        yield f"http://127.0.0.1:{server.server_address[1]}"
    finally:
        server.shutdown()
        server.server_close()
        thread.join()


@contextlib.contextmanager
def mock_github_server(
    mode: str = "ok",
    payload: Any = None,
    status: int | None = None,
):
    handler = functools.partial(
        _MockGitHubHandler,
        mode=mode,
        payload=payload,
        status=status,
    )
    server = _FastThreadingHTTPServer(("127.0.0.1", 0), handler)
    thread = threading.Thread(target=server.serve_forever, kwargs={"poll_interval": 0.02}, daemon=True)
    thread.start()
    try:
        yield server.server_address[1]
    finally:
        server.shutdown()
        server.server_close()
        thread.join()


MOCK_STRIPE_JS = """\
(function() {
  window.__stripeCalls = [];
  window.Stripe = function(token) {
    window.__stripeCalls.push({ type: "init", token: token });
    return {
      elements: function() {
        return {
          create: function(kind, options) {
            return {
              mount: function(selector) {
                window.__stripeCalls.push({ type: "mount", kind: kind, selector: selector });
              },
              addEventListener: function() {},
              clear: function() {},
              focus: function() {}
            };
          }
        };
      },
      createToken: function() {
        return Promise.resolve({ token: { id: "tok_test_mock" } });
      }
    };
  };
})();
"""


class LocalTestServer:
    """HTTP static + mock endpoint server for offline Chromium E2E tests."""

    def __init__(self, directory: Path):
        self.directory = directory
        self.captured_posts: list[dict[str, Any]] = []
        self._server: _FastThreadingHTTPServer | None = None
        self._thread: threading.Thread | None = None
        self.port: int = 0

    def start(self) -> int:
        parent = self

        class Handler(http.server.SimpleHTTPRequestHandler):
            def __init__(self, *args, **kwargs):
                super().__init__(*args, directory=str(parent.directory), **kwargs)

            def log_message(self, format, *args):
                return

            def end_headers(self):
                self.send_header("Connection", "close")
                super().end_headers()

            def do_GET(self):
                parsed = urllib.parse.urlparse(self.path)
                if parsed.path == "/__mock__/stripe.js":
                    body = MOCK_STRIPE_JS.encode("utf-8")
                    self.send_response(200)
                    self.send_header("Content-Type", "application/javascript")
                    self.send_header("Content-Length", str(len(body)))
                    self.end_headers()
                    self.wfile.write(body)
                    return
                if parsed.path.startswith("/__mock__/github/"):
                    body = json.dumps(
                        [
                            {
                                "name": "syna",
                                "fork": False,
                                "svn_url": "https://example.test/syna",
                                "stargazers_count": 100,
                                "updated_at": "2026-01-15T12:00:00Z",
                                "description": "Mock repository for E2E build",
                            }
                        ]
                    ).encode("utf-8")
                    self.send_response(200)
                    self.send_header("Content-Type", "application/json")
                    self.send_header("Content-Length", str(len(body)))
                    self.end_headers()
                    self.wfile.write(body)
                    return
                super().do_GET()

            def do_POST(self):
                length = int(self.headers.get("Content-Length", "0"))
                raw = self.rfile.read(length).decode("utf-8", errors="replace")
                parent.captured_posts.append({"path": self.path, "body": raw})
                parsed = urllib.parse.urlparse(self.path)
                if parsed.path.endswith("/fail"):
                    body = b'{"error": "simulated failure"}'
                    self.send_response(500)
                else:
                    body = b'{"ok": true}'
                    self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

        self._server = _FastThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.port = self._server.server_address[1]
        self._thread = threading.Thread(
            target=self._server.serve_forever,
            kwargs={"poll_interval": 0.02},
            daemon=True,
        )
        self._thread.start()
        return self.port

    def url(self, path: str = "/") -> str:
        if not path.startswith("/"):
            path = "/" + path
        return f"http://127.0.0.1:{self.port}{path}"

    def stop(self) -> None:
        if self._server is not None:
            self._server.shutdown()
            self._server.server_close()
            self._server = None
        if self._thread is not None:
            self._thread.join()
            self._thread = None


_SHARED_EXAMPLE_SITES: dict[tuple[Path, str, Path | None], tuple[Path, LocalTestServer, tempfile.TemporaryDirectory[str] | None]] = {}


def build_offline_example_site(
    work_root: Path,
    theme_root: Path | None = None,
) -> tuple[Path, LocalTestServer]:
    """Copy exampleSite to work_root, patch external endpoints to local mocks, and build it."""
    resolved_theme = (theme_root or get_theme_root()).resolve()
    pub_dir = work_root / "public"
    pub_dir.mkdir(parents=True, exist_ok=True)

    server = LocalTestServer(pub_dir)
    port = server.start()
    try:
        site_dir = work_root / "exampleSite"
        shutil.copytree(resolved_theme / "exampleSite", site_dir)

        gh_tpl = (resolved_theme / "layouts/partials/fragments/repositories_github.html").read_text(encoding="utf-8")
        gh_tpl = gh_tpl.replace(
            "https://api.github.com/users/%s/repos",
            f"http://127.0.0.1:{port}/__mock__/github/users/%s/repos",
        )
        stripe_tpl = (resolved_theme / "layouts/partials/fragments/stripe.html").read_text(encoding="utf-8")
        stripe_tpl = stripe_tpl.replace("https://js.stripe.com/v3/", "/__mock__/stripe.js").replace(
            "https://js.stripe.com/v3",
            "/__mock__/stripe.js",
        )

        frag_dir = site_dir / "layouts" / "partials" / "fragments"
        frag_dir.mkdir(parents=True, exist_ok=True)
        (frag_dir / "repositories_github.html").write_text(gh_tpl, encoding="utf-8")
        (frag_dir / "stripe.html").write_text(stripe_tpl, encoding="utf-8")

        override_cfg = work_root / "test-override.toml"
        override_cfg.write_text(
            f'baseURL = "http://127.0.0.1:{port}/"\n'
            f'theme = "{resolved_theme.name}"\n'
            'canonifyURLs = false\n'
            'relativeURLs = false\n'
            'enableGitInfo = false\n'
            '[security.http]\n'
            '  urls = ["^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/"]\n',
            encoding="utf-8",
        )

        run_hugo(
            site_dir,
            args=["--config", f"{site_dir / 'config-dev.toml'},{override_cfg}", "--destination", str(pub_dir)],
            extra_env={"HUGO_DEMO_MODE": "true"},
        )
    except Exception:
        server.stop()
        raise
    return pub_dir, server


def _cleanup_shared_example_sites() -> None:
    for _, server, tmp in list(_SHARED_EXAMPLE_SITES.values()):
        try:
            server.stop()
        except Exception:
            pass
        if tmp is not None:
            try:
                tmp.cleanup()
            except Exception:
                pass
    _SHARED_EXAMPLE_SITES.clear()


atexit.register(_cleanup_shared_example_sites)


def get_shared_offline_example_site() -> tuple[Path, LocalTestServer]:
    """Return a process-cached offline exampleSite build and its running LocalTestServer."""
    theme_root = get_theme_root()
    hugo_raw = get_hugo_bin()
    hugo_path = Path(hugo_raw)
    hugo_key = str(hugo_path.resolve()) if hugo_path.exists() else (shutil.which(hugo_raw) or hugo_raw)
    artifacts_dir = get_artifacts_dir()
    key = (theme_root, hugo_key, artifacts_dir)
    if key in _SHARED_EXAMPLE_SITES:
        pub_dir, server, _ = _SHARED_EXAMPLE_SITES[key]
        return pub_dir, server

    if artifacts_dir is not None:
        work_root = artifacts_dir / "exampleSite-shared"
        work_root.mkdir(parents=True, exist_ok=True)
        tmp: tempfile.TemporaryDirectory[str] | None = None
    else:
        tmp = tempfile.TemporaryDirectory(prefix="syna-example-")
        work_root = Path(tmp.name)

    pub_dir, server = build_offline_example_site(work_root, theme_root=theme_root)
    _SHARED_EXAMPLE_SITES[key] = (pub_dir, server, tmp)
    return pub_dir, server


class TagNode:
    def __init__(self, tag: str, attrs: dict[str, str | None]):
        self.tag = tag
        self.attrs = attrs
        self.children: list[TagNode] = []
        self.text_parts: list[str] = []

    @property
    def id(self) -> str | None:
        return self.attrs.get("id")

    @property
    def classes(self) -> list[str]:
        cls = self.attrs.get("class") or ""
        return cls.split()

    def text(self) -> str:
        parts = list(self.text_parts)
        for ch in self.children:
            parts.append(ch.text())
        return "".join(parts)

    def _matches(
        self,
        tag: str | None = None,
        cls: str | None = None,
        elem_id: str | None = None,
        attrs: dict[str, str | None] | None = None,
    ) -> bool:
        if tag is not None and self.tag != tag:
            return False
        if elem_id is not None and self.id != elem_id:
            return False
        if cls is not None and cls not in self.classes:
            return False
        if attrs is not None:
            for k, v in attrs.items():
                if v is None:
                    if k not in self.attrs:
                        return False
                elif self.attrs.get(k) != v:
                    return False
        return True

    def find_all(
        self,
        tag: str | None = None,
        cls: str | None = None,
        elem_id: str | None = None,
        attrs: dict[str, str | None] | None = None,
        include_self: bool = False,
    ) -> list["TagNode"]:
        out: list[TagNode] = []
        if include_self and self._matches(tag=tag, cls=cls, elem_id=elem_id, attrs=attrs):
            out.append(self)
        for ch in self.children:
            out.extend(ch.find_all(tag=tag, cls=cls, elem_id=elem_id, attrs=attrs, include_self=True))
        return out

    def find_one(
        self,
        tag: str | None = None,
        cls: str | None = None,
        elem_id: str | None = None,
        attrs: dict[str, str | None] | None = None,
    ) -> "TagNode | None":
        matches = self.find_all(tag=tag, cls=cls, elem_id=elem_id, attrs=attrs)
        return matches[0] if matches else None


class _DOMParser(html.parser.HTMLParser):
    VOID_TAGS = {
        "area", "base", "br", "col", "embed", "hr", "img", "input",
        "link", "meta", "param", "source", "track", "wbr",
    }

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.root = TagNode("document", {})
        self.stack: list[TagNode] = [self.root]
        self.all_nodes: list[TagNode] = []

    def handle_starttag(self, tag: str, attrs_list: list[tuple[str, str | None]]):
        attrs = {k: v for k, v in attrs_list}
        node = TagNode(tag.lower(), attrs)
        self.stack[-1].children.append(node)
        self.all_nodes.append(node)
        if tag.lower() not in self.VOID_TAGS:
            self.stack.append(node)

    def handle_startendtag(self, tag: str, attrs_list: list[tuple[str, str | None]]):
        attrs = {k: v for k, v in attrs_list}
        node = TagNode(tag.lower(), attrs)
        self.stack[-1].children.append(node)
        self.all_nodes.append(node)

    def handle_endtag(self, tag: str):
        t = tag.lower()
        for idx in range(len(self.stack) - 1, 0, -1):
            if self.stack[idx].tag == t:
                del self.stack[idx:]
                break

    def handle_data(self, data: str):
        self.stack[-1].text_parts.append(data)


def parse_html(html_text: str) -> _DOMParser:
    parser = _DOMParser()
    parser.feed(html_text)
    parser.close()
    return parser


def find_nodes(
    dom: _DOMParser,
    tag: str | None = None,
    cls: str | None = None,
    elem_id: str | None = None,
    attrs: dict[str, str | None] | None = None,
) -> list[TagNode]:
    return dom.root.find_all(tag=tag, cls=cls, elem_id=elem_id, attrs=attrs)


class _StrictTagChecker(html.parser.HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.stack: list[str] = []
        self.unmatched: list[str] = []

    def handle_starttag(self, tag: str, attrs):
        t = tag.lower()
        if t not in _DOMParser.VOID_TAGS:
            self.stack.append(t)

    def handle_startendtag(self, tag: str, attrs):
        return

    def handle_endtag(self, tag: str):
        t = tag.lower()
        if t in _DOMParser.VOID_TAGS:
            return
        if not self.stack or self.stack[-1] != t:
            self.unmatched.append(f"</{t}> (stack={self.stack[-3:]})")
        else:
            self.stack.pop()


def assert_balanced_html(html_text: str, label: str = "HTML") -> None:
    checker = _StrictTagChecker()
    checker.feed(html_text)
    checker.close()
    if checker.unmatched:
        raise AssertionError(f"Unmatched closing tags in {label}: {checker.unmatched}")
    if checker.stack:
        raise AssertionError(f"Unclosed tags in {label}: {checker.stack}")


class _CDPWebSocket:
    """Minimal RFC 6455 WebSocket client using Python stdlib sockets."""

    def __init__(self, ws_url: str, timeout: float = 15.0):
        parsed = urllib.parse.urlparse(ws_url)
        host = parsed.hostname or "127.0.0.1"
        port = parsed.port or 80
        path = parsed.path or "/"
        if parsed.query:
            path += f"?{parsed.query}"

        self._sock = socket.create_connection((host, port), timeout=timeout)
        self._sock.settimeout(timeout)
        self._buf = bytearray()

        key = base64.b64encode(os.urandom(16)).decode("ascii")
        req = (
            f"GET {path} HTTP/1.1\r\n"
            f"Host: {host}:{port}\r\n"
            f"Upgrade: websocket\r\n"
            f"Connection: Upgrade\r\n"
            f"Sec-WebSocket-Key: {key}\r\n"
            f"Sec-WebSocket-Version: 13\r\n\r\n"
        ).encode("ascii")
        self._sock.sendall(req)

        while b"\r\n\r\n" not in self._buf:
            chunk = self._sock.recv(4096)
            if not chunk:
                raise RuntimeError("WebSocket handshake closed unexpectedly")
            self._buf.extend(chunk)
        header_end = self._buf.index(b"\r\n\r\n") + 4
        headers_raw = bytes(self._buf[:header_end]).decode("latin-1")
        del self._buf[:header_end]
        if "101" not in headers_raw.splitlines()[0]:
            raise RuntimeError(f"Unexpected WebSocket handshake response: {headers_raw}")

    def _read_exact(self, n: int) -> bytes:
        while len(self._buf) < n:
            chunk = self._sock.recv(max(4096, n - len(self._buf)))
            if not chunk:
                raise EOFError("WebSocket closed")
            self._buf.extend(chunk)
        out = bytes(self._buf[:n])
        del self._buf[:n]
        return out

    def send_text(self, text: str) -> None:
        payload = text.encode("utf-8")
        self._send_frame(0x1, payload)

    def _send_frame(self, opcode: int, payload: bytes) -> None:
        header = bytearray()
        header.append(0x80 | (opcode & 0x0F))
        length = len(payload)
        if length < 126:
            header.append(0x80 | length)
        elif length < 65536:
            header.append(0x80 | 126)
            header.extend(struct.pack("!H", length))
        else:
            header.append(0x80 | 127)
            header.extend(struct.pack("!Q", length))
        mask = os.urandom(4)
        header.extend(mask)
        masked = bytes(b ^ mask[i % 4] for i, b in enumerate(payload))
        self._sock.sendall(bytes(header) + masked)

    def recv_text(self) -> str:
        fragments: list[bytes] = []
        while True:
            b1, b2 = self._read_exact(2)
            fin = (b1 & 0x80) != 0
            opcode = b1 & 0x0F
            masked = (b2 & 0x80) != 0
            length = b2 & 0x7F
            if length == 126:
                (length,) = struct.unpack("!H", self._read_exact(2))
            elif length == 127:
                (length,) = struct.unpack("!Q", self._read_exact(8))
            mask_key = self._read_exact(4) if masked else b""
            payload = self._read_exact(length)
            if masked:
                payload = bytes(b ^ mask_key[i % 4] for i, b in enumerate(payload))

            if opcode == 0x8:
                raise EOFError("WebSocket received close frame")
            if opcode == 0x9:
                self._send_frame(0xA, payload)
                continue
            if opcode == 0xA:
                continue

            fragments.append(payload)
            if fin:
                return b"".join(fragments).decode("utf-8")

    def close(self) -> None:
        try:
            self._send_frame(0x8, b"")
        except Exception:
            pass
        try:
            self._sock.close()
        except Exception:
            pass


class ChromiumDriver:
    """Headless Chromium CDP driver with offline external request blocking."""

    def __init__(self, chromium_bin: str = DEFAULT_CHROMIUM):
        self.chromium_bin = chromium_bin
        self._user_data_dir = tempfile.TemporaryDirectory(ignore_cleanup_errors=True)
        self._proc: subprocess.Popen[str] | None = None
        self._ws: _CDPWebSocket | None = None
        self._cmd_id = 0
        self._scripts_disabled = False
        self.exceptions: list[str] = []
        self.console_errors: list[str] = []

    def __enter__(self) -> "ChromiumDriver":
        self.start()
        return self

    def __exit__(self, exc_type, exc_val, exc_tb) -> None:
        self.close()

    def start(self) -> None:
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
            sock.bind(("127.0.0.1", 0))
            debug_port = sock.getsockname()[1]

        cmd = [
            self.chromium_bin,
            "--headless=new",
            "--no-sandbox",
            "--disable-gpu",
            "--disable-dev-shm-usage",
            "--no-proxy-server",
            f"--remote-debugging-port={debug_port}",
            "--remote-allow-origins=*",
            f"--user-data-dir={self._user_data_dir.name}",
            "--window-size=1280,900",
            "about:blank",
        ]
        chromium_env = {k: v for k, v in os.environ.items() if "PROXY" not in k.upper()}
        self._proc = subprocess.Popen(
            cmd,
            env=chromium_env,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
            text=True,
        )

        deadline = time.monotonic() + 15.0
        target_ws: str | None = None
        while time.monotonic() < deadline:
            try:
                with _NO_PROXY_OPENER.open(f"http://127.0.0.1:{debug_port}/json/list", timeout=1.0) as resp:
                    targets = json.loads(resp.read().decode("utf-8"))
                page_targets = [t for t in targets if t.get("type") == "page" and t.get("webSocketDebuggerUrl")]
                if page_targets:
                    target_ws = page_targets[0]["webSocketDebuggerUrl"]
                    break
            except Exception:
                time.sleep(0.1)

        if not target_ws:
            raise RuntimeError("Timed out waiting for Chromium CDP debug endpoint")

        self._ws = _CDPWebSocket(target_ws, timeout=15.0)
        self.send_cmd("Page.enable")
        self.send_cmd("Runtime.enable")
        self.send_cmd("Network.enable")
        self.send_cmd("Emulation.setDeviceMetricsOverride", {
            "width": 1280,
            "height": 900,
            "deviceScaleFactor": 1,
            "mobile": False,
        })
        self.send_cmd("Network.setBlockedURLs", {
            "urls": [
                "https://www.google.com/*",
                "https://js.stripe.com/*",
                "https://fonts.googleapis.com/*",
                "https://fonts.gstatic.com/*",
                "https://use.fontawesome.com/*",
            ]
        })

    def _handle_event(self, msg: dict[str, Any]) -> None:
        method = msg.get("method")
        params = msg.get("params") or {}
        if method == "Runtime.exceptionThrown":
            details = params.get("exceptionDetails") or {}
            exc = details.get("exception") or {}
            desc = exc.get("description") or details.get("text") or json.dumps(details)
            self.exceptions.append(desc)
        elif method == "Runtime.consoleAPICalled":
            if params.get("type") == "error":
                args = [str(a.get("value") or a.get("description") or "") for a in params.get("args") or []]
                self.console_errors.append(" ".join(args))

    def send_cmd(self, method: str, params: dict[str, Any] | None = None) -> dict[str, Any]:
        assert self._ws is not None
        if method == "Emulation.setScriptExecutionDisabled":
            self._scripts_disabled = bool((params or {}).get("value"))
        self._cmd_id += 1
        cid = self._cmd_id
        self._ws.send_text(json.dumps({"id": cid, "method": method, "params": params or {}}))
        while True:
            msg = json.loads(self._ws.recv_text())
            if msg.get("id") == cid:
                if "error" in msg:
                    raise RuntimeError(f"CDP {method} failed: {msg['error']}")
                return msg.get("result") or {}
            self._handle_event(msg)

    def clear_errors(self) -> None:
        self.exceptions.clear()
        self.console_errors.clear()

    def set_viewport(self, width: int, height: int = 900) -> None:
        self.send_cmd("Emulation.setDeviceMetricsOverride", {
            "width": width,
            "height": height,
            "deviceScaleFactor": 1,
            "mobile": False,
        })

    def eval(self, expression: str) -> Any:
        res = self.send_cmd("Runtime.evaluate", {
            "expression": expression,
            "returnByValue": True,
            "awaitPromise": True,
        })
        if "exceptionDetails" in res:
            details = res["exceptionDetails"]
            raise AssertionError(f"JS eval error: {details}")
        result = res.get("result") or {}
        return result.get("value")

    def wait_for(self, predicate_js: str, timeout: float = 8.0, interval: float = 0.05) -> Any:
        deadline = time.monotonic() + timeout
        last_val = None
        while time.monotonic() < deadline:
            last_val = self.eval(predicate_js)
            if last_val:
                return last_val
            time.sleep(interval)
        raise AssertionError(f"Timed out waiting for JS condition: {predicate_js} (last={last_val!r})")

    def navigate(self, url: str, wait_ready: bool = True) -> None:
        self.clear_errors()
        self.send_cmd("Page.navigate", {"url": url})
        if wait_ready:
            self.wait_for("document.readyState === 'complete'")
            if not self._scripts_disabled:
                # Allow queued setTimeout(..., 0) initializers (e.g. modal.js) to settle.
                self.eval("new Promise(r => setTimeout(r, 0))")

    def close(self) -> None:
        if self._ws is not None:
            self._ws.close()
            self._ws = None
        if self._proc is not None:
            self._proc.terminate()
            try:
                self._proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                self._proc.kill()
            self._proc = None
        self._user_data_dir.cleanup()


_SHARED_CHROMIUM_DRIVERS: dict[str, ChromiumDriver] = {}


def _cleanup_shared_chromium_drivers() -> None:
    for driver in list(_SHARED_CHROMIUM_DRIVERS.values()):
        try:
            driver.close()
        except Exception:
            pass
    _SHARED_CHROMIUM_DRIVERS.clear()


atexit.register(_cleanup_shared_chromium_drivers)


def get_shared_chromium_driver(chromium_bin: str = DEFAULT_CHROMIUM) -> ChromiumDriver:
    """Return a process-cached started ChromiumDriver instance."""
    driver = _SHARED_CHROMIUM_DRIVERS.get(chromium_bin)
    if driver is None:
        driver = ChromiumDriver(chromium_bin=chromium_bin)
        driver.start()
        _SHARED_CHROMIUM_DRIVERS[chromium_bin] = driver
    return driver
