"""X11 integration test, using a fresh offline library and no USB access."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import urllib.request
from urllib.parse import urlsplit


def until(check):
    for _ in range(150):
        if check():
            return
        time.sleep(0.1)
    raise RuntimeError("Desktop timeout: " + check.__name__)


def windows():
    tree = subprocess.check_output(["xwininfo", "-root", "-tree"], text=True)
    return [s.strip().split()[0] for s in tree.splitlines() if '"Trofeo Studio":' in s]


def run(root):
    args = [str(Path(sys.argv[1]).resolve()), "--offline", "--data-dir", str(root)]
    marker = root / "opened"
    opener = root / "xdg-open"
    opener.write_text('#!/bin/sh\ntouch "$STUDIO_BROWSER_MARKER"\n')
    opener.chmod(0o700)
    env = dict(os.environ, GDK_BACKEND="x11", LIBGL_ALWAYS_SOFTWARE="1",
               PATH=str(root) + ":" + os.environ["PATH"], STUDIO_BROWSER_MARKER=str(marker))
    session = root / "StudioData/session"
    proc = subprocess.Popen(args + ["--silent"], env=env)
    try:
        until(session.exists)
        time.sleep(2)
        assert not windows() and not marker.exists()
        url = session.read_text().strip()
        subprocess.run(args, env=env, check=True, timeout=12)
        until(windows)
        original = windows()
        assert len(original) == 1
        subprocess.run(args, env=env, check=True, timeout=12)
        time.sleep(2)
        assert windows() == original and not marker.exists()
        assert session.read_text().strip() == url
        subprocess.run(args + ["--browser"], env=env, check=True, timeout=12)
        until(marker.exists)
        assert subprocess.check_output(args + ["--no-browser"], env=env, text=True, timeout=12).strip() == url
        for action in ("state", "quit"):
            req = urllib.request.Request(url + "api/" + action, data=b'{}',
                headers={"Origin": "http://" + urlsplit(url).netloc, "X-Studio": "1"})
            with urllib.request.urlopen(req, timeout=15) as result:
                if action == "state":
                    assert json.load(result)["Offline"]
        assert proc.wait(timeout=10) == 0 and not session.exists()
        print("Desktop smoke PASS")
    finally:
        if proc.poll() is None:
            proc.terminate()
            proc.wait(timeout=10)


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as folder:
        run(Path(folder))
