"""Build and smoke-test the native Pulse helper without contacting the catalog."""
import hashlib
import os
from pathlib import Path
import re
import subprocess
import sys


def main():
    platform = {"win32": "windows", "linux": "linux"}[sys.platform]
    name = "pulse-update.exe" if platform == "windows" else "pulse-update"
    output = Path("dist/update-helper")
    output.mkdir(parents=True, exist_ok=True)
    exe = output / name
    commit = subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip()
    if not re.fullmatch(r"[a-f0-9]{40}(?:[a-f0-9]{24})?", commit):
        raise SystemExit("Unexpected Git revision")
    env = dict(os.environ, GOOS=platform, GOARCH="amd64", CGO_ENABLED="0")
    subprocess.run(["go", "build", "-buildvcs=false", "-trimpath",
                    "-ldflags=-s -w -X main.revision=" + commit,
                    "-o", str(exe), "./cmd/pulse-update"], env=env, check=True)
    actual = subprocess.check_output([str(exe.resolve()), "--version"], text=True, timeout=15).strip()
    expected = f"pulse-update {platform}/amd64 {commit}"
    if actual != expected:
        raise SystemExit(f"Unexpected helper: {actual}")
    print(actual)
    checksum = hashlib.sha256(exe.read_bytes()).hexdigest()
    (output / (name + ".sha256")).write_bytes(f"{checksum}  {name}\n".encode())
    print(checksum, name)


if __name__ == "__main__":
    main()
