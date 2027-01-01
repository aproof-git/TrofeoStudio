"""CI package-to-package integration check. Never run Setup on a developer machine."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile

REPO = "aproof-git/TrofeoStudio"


def run(*args, **kwargs):
    return subprocess.run(args, check=True, **kwargs)


def overlay(folder):
    src = Path("cmd/pulse-update/install.go").resolve()
    old = b" -Verb RunAs -Wait -PassThru"
    silent = b" -Verb RunAs -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /REPLACEOLD=1 /TASKS=desktopicon' -Wait -PassThru"
    code = src.read_bytes()
    if code.count(old) != 1:
        raise SystemExit("Check Setup invocation")
    replacement = folder / "test_install.go"
    replacement.write_bytes(code.replace(old, silent))
    config = folder / "overlay.json"
    config.write_text(json.dumps({"Replace": {str(src): str(replacement)}}), encoding="utf-8")
    return "-overlay=" + str(config)


VERSIONS = ("1.8.0", "1.8.1", "1.8.2", "1.8.3")


def check_package(version, suffix, test, portable):
    name = f"TrofeoStudio-{version}-{suffix}"
    print(f"::group::{version} -> CI / {suffix}", flush=True)
    new, = Path("dist").glob("TrofeoStudio-*-" + suffix)
    with tempfile.TemporaryDirectory() as td:
        folder = Path(td).resolve()
        old = folder / name
        meta = run("gh", "api", f"repos/{REPO}/releases/tags/v{version}", stdout=subprocess.PIPE)
        asset, = [a for a in json.loads(meta.stdout)["assets"] if a["name"] == name]
        run("gh", "release", "download", "v" + version, "-R", REPO, "-p", name, "-O", str(old))
        h = hashlib.sha256()
        with old.open("rb") as f:
            for chunk in iter(lambda: f.read(1024 * 1024), b""):
                h.update(chunk)
        if asset.get("digest") != "sha256:" + h.hexdigest() or old.stat().st_size != asset["size"]:
            raise SystemExit("Missing or mismatched release digest / Prüfsumme fehlt oder weicht ab")
        print("Verified", version, h.hexdigest(), "->", new, flush=True)
        env = dict(os.environ, PULSE_TEST_VERSION=version)
        if portable:
            env.update(PULSE_TEST_BASE_ZIP=str(old), PULSE_TEST_NEW_ZIP=str(new.resolve()))
        else:
            env.update(PULSE_OLD_INSTALLER=str(old), PULSE_NEW_INSTALLER=str(new.resolve()),
                       PULSE_EXPECTED_DIR=str(Path("dist/TrofeoStudio").resolve()))
        for key in ("GH_TOKEN", "GITHUB_TOKEN"):
            env.pop(key, None)
        opts = []
        if os.name == "nt" and not portable:
            opts.append(overlay(folder))
            env["PULSE_SETUP_TEST"] = "silent-overlay"
        cmd = ["go", "test", *opts, "-count=1", "-timeout", "10m", "-v", "-run",
               f"^{test}$", "./cmd/pulse-update"]
        out = subprocess.run(cmd, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        print(out.stdout.decode(errors="replace"))
        out.check_returncode()
        if f"--- PASS: {test} ".encode() not in out.stdout:
            raise SystemExit("Integration test did not run")


def matrix(portable=False):
    if os.getenv("GITHUB_ACTIONS") != "true" or os.getenv("RUNNER_ENVIRONMENT") != "github-hosted":
        raise SystemExit("GitHub-hosted CI only")
    if portable:
        suffix, test = "Windows-x64.zip", "TestPulsePortablePackages"
    else:
        suffix = "Windows-x64-Setup.exe" if os.name == "nt" else "Linux-x86_64.tar.gz"
        test = "TestPulseInstalledPackages"
    failed = []
    for version in VERSIONS:
        try:
            check_package(version, suffix, test, portable)
            print(f"PASS {version} -> CI / {suffix}", flush=True)
        except (Exception, SystemExit) as exc:
            failed.append(version)
            print(f"::error::{version} / {suffix} / {exc}", flush=True)
        finally:
            print("::endgroup::", flush=True)
    if failed:
        raise SystemExit(f"{suffix} failed / fehlgeschlagen: {failed}")
    print(f"PASS 4/4 / {suffix}", flush=True)


if __name__ == "__main__":
    matrix()
