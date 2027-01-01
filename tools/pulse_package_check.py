"""Run only on the Windows CI runner after packaging. No Studio process is started."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile

repo = "aproof-git/TrofeoStudio"
name = "TrofeoStudio-1.8.3-Windows-x64.zip"

def run(*args, **kwargs):
    return subprocess.run(args, check=True, **kwargs)

def main():
    new, = Path("dist").glob("TrofeoStudio-*-Windows-x64.zip")
    with tempfile.TemporaryDirectory() as td:
        old = Path(td).resolve() / name
        meta = run("gh", "api", f"repos/{repo}/releases/tags/v1.8.3",
                   stdout=subprocess.PIPE)
        asset, = [a for a in json.loads(meta.stdout)["assets"] if a["name"] == name]
        run("gh", "release", "download", "v1.8.3", "-R", repo, "-p", name, "-O", str(old))
        with old.open("rb") as f:
            h = hashlib.sha256()
            for chunk in iter(lambda: f.read(1024 * 1024), b""):
                h.update(chunk)
        if asset.get("digest") != "sha256:" + h.hexdigest() or old.stat().st_size != asset["size"]:
            raise SystemExit("Missing or mismatched release digest / Prüfsumme fehlt oder weicht ab")
        print("Verified 1.8.3", h.hexdigest(), "->", new, flush=True)
        env = dict(os.environ, PULSE_TEST_BASE_ZIP=str(old), PULSE_TEST_NEW_ZIP=str(new.resolve()))
        env.pop("GH_TOKEN", None)
        run("go", "test", "-count=1", "-timeout", "8m", "-v", "-run",
            "^TestPulsePortablePackages$", "./cmd/pulse-update", env=env)

if __name__ == "__main__":
    main()
