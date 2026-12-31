#!/usr/bin/env python3
"""Per-user Trofeo Studio installation, update and removal. No root privileges."""
import argparse
import hashlib
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

HOME = Path.home()
SOURCE = Path(__file__).resolve().parent
TARGET = HOME / ".local/opt/trofeo-studio"
DATA = Path(os.environ.get("XDG_DATA_HOME") or HOME / ".local/share")
CONFIG = Path(os.environ.get("XDG_CONFIG_HOME") or HOME / ".config")
NAME = "trofeo-studio.desktop"
MARK = "X-TrofeoStudio-Managed=true"
MENU = DATA / "applications" / NAME


def check(ok, message):
    if not ok:
        raise SystemExit(message)


def verify(root):
    manifest = root / "SHA256SUMS.txt"
    check(not root.is_symlink() and manifest.is_file() and not manifest.is_symlink(), str(root))
    entries = {}
    for line in manifest.read_text(encoding="utf-8").splitlines():
        digest, sep, rel = line.partition("  ")
        check(sep and rel and not Path(rel).is_absolute() and ".." not in Path(rel).parts
              and rel not in entries and str(Path(rel)) == rel, "Invalid manifest: " + line)
        entries[rel] = digest
    check({"trofeo-studio", "trofeo_lcd", "studio.png", "install.py"} <= entries.keys(), "Incomplete package")
    return entries


def copy_checked(root, dest):
    entries = verify(root)
    for rel, digest in entries.items():
        src = root / rel
        check(src.is_file() and not src.is_symlink() and root in src.resolve().parents, str(src))
        out = dest / rel
        out.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(src, out)
        h = hashlib.sha256()
        with out.open("rb") as f:
            for chunk in iter(lambda: f.read(1024 * 1024), b""):
                h.update(chunk)
        check(h.hexdigest() == digest, "SHA-256 error: " + rel)
        out.chmod(0o755 if rel in ("trofeo-studio", "trofeo_lcd", "trofeo-display", "install.py", "trofeo-power.py") else 0o644)
    shutil.copyfile(root / "SHA256SUMS.txt", dest / "SHA256SUMS.txt")
    (dest / ".studio-install").write_text("1\n")


def managed(root):
    check(not root.is_symlink() and (root / ".studio-install").is_file()
          and (root / ".studio-install").read_text() == "1\n", "Unknown target / Fremder Ordner: " + str(root))
    known = set(verify(root)) | {".studio-install", "SHA256SUMS.txt"}
    for f in root.rglob("*"):
        check(not f.is_symlink() and (f.is_dir() or str(f.relative_to(root)) in known),
              "Keep extra file / Zusätzliche Datei sichern: " + str(f))


def desktop_dir():
    if shutil.which("xdg-user-dir"):
        result = subprocess.run(["xdg-user-dir", "DESKTOP"], text=True, capture_output=True)
        path = Path(result.stdout.strip())
        if result.returncode == 0 and path.is_absolute() and path != HOME:
            return path
    return HOME / "Desktop"


def quoted(path):
    s = str(path)
    check(not any(c in s for c in '\n\r\t'), "Invalid path")
    for c in ('\\', '"', '$', '`'):
        s = s.replace(c, '\\' + c)
    return '"' + s.replace('\\', '\\\\').replace('%', '%%') + '"'


def launcher():
    exe = quoted(TARGET / "trofeo-studio")
    icon = str(TARGET / "studio.png").replace('\\', '\\\\')
    return ("[Desktop Entry]\nType=Application\nName=Trofeo Studio\n"
            "Comment=Edit your LCD dashboard\nComment[de]=LCD-Dashboard bearbeiten\n"
            f"Exec={exe}\nIcon={icon}\nTerminal=false\nCategories=Utility;\n{MARK}\n")


def ours(path):
    return not path.is_symlink() and path.is_file() and MARK in path.read_text().splitlines()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--desktop", action="store_true", help="Desktop icon / Desktop-Symbol")
    parser.add_argument("--uninstall", action="store_true", help="Uninstall / Deinstallieren")
    parser.add_argument("--replace", action="store_true", help="Confirm removal of existing program / Ersetzen bestätigen")
    args = parser.parse_args()
    check(not (args.replace and args.uninstall), "Choose one operation")
    check(os.geteuid() != 0, "Run without sudo / Ohne sudo starten")
    check(DATA.is_absolute() and CONFIG.is_absolute(), "Invalid XDG path")
    os.umask(0o022)
    desktop = desktop_dir() / NAME
    if TARGET.exists() or TARGET.is_symlink():
        managed(TARGET)
        for link in Path("/proc").glob("[0-9]*/exe"):
            try:
                exe = link.resolve(strict=True)
            except (OSError, RuntimeError):
                continue
            check(TARGET not in exe.parents or exe.name not in {"trofeo-studio","trofeo-display","trofeo_lcd"},
                  "Stop LCD output and quit Studio / LCD-Ausgabe stoppen und Studio beenden")
        if not args.uninstall and not args.replace:
            build = TARGET / "BUILD.txt"
            version = build.read_text().splitlines()[0][:80] if build.is_file() and build.stat().st_size else "Trofeo Studio"
            try:
                answer = input(f"{version} – Alte Version entfernen und ersetzen? Daten bleiben erhalten. / Remove and replace? Data is kept. [j/y/N] ")
            except EOFError:
                answer = ""
            check(answer.strip().lower() in {"j","ja","y","yes"}, "Abgebrochen / Cancelled")
    if args.uninstall:
        check(TARGET.exists(), "Not installed / Nicht installiert")
        for path in (MENU, desktop):
            if ours(path):
                path.unlink()
        auto = CONFIG / "autostart" / NAME
        if auto.is_file() and not auto.is_symlink() and any(
                l.startswith("Exec=" + quoted(TARGET / "trofeo-studio") + " --silent --data-dir ")
                for l in auto.read_text().splitlines()):
            auto.unlink()
        shutil.rmtree(TARGET)
        print("Removed. Data preserved / Entfernt. Daten erhalten:", DATA / "trofeo-studio")
        return
    check(SOURCE != TARGET, "Install from extracted package / Aus entpacktem Paket starten")
    links = {MENU}
    if args.desktop or ours(desktop):
        links.add(desktop)
    text = launcher()
    for path in links:
        check(not path.is_symlink() and (not path.exists() or ours(path)), "Existing shortcut: " + str(path))
        path.parent.mkdir(parents=True, exist_ok=True)
    TARGET.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=TARGET.parent) as tmp:
        stage = Path(tmp) / "new"
        previous = Path(tmp) / "old"
        stage.mkdir()
        copy_checked(SOURCE, stage)
        saved = {p: (p.read_bytes(), p.stat().st_mode) if p.exists() else None for p in links}
        if TARGET.exists():
            TARGET.rename(previous)
        try:
            stage.rename(TARGET)
            for path in links:
                path.write_text(text, encoding="utf-8")
                path.chmod(0o755 if path == desktop else 0o644)
        except BaseException:
            if TARGET.exists():
                TARGET.rename(stage)
            if previous.exists():
                previous.rename(TARGET)
            for p, old in saved.items():
                if old:
                    p.write_bytes(old[0])
                    p.chmod(old[1])
                else:
                    p.unlink(missing_ok=True)
            raise
    print("Installed / Installiert:", TARGET)


if __name__ == "__main__":
    main()
