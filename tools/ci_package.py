"""Build Trofeo Studio release archives from a clean GitHub Actions checkout."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tarfile
import zipfile

OUT = Path("dist/TrofeoStudio")
SOURCE = OUT / "source"
INDEX = Path("web/index.html")
NUMBER = r"(?:0|[1-9][0-9]*)"
TAG = re.compile(rf"v({NUMBER}\.{NUMBER}\.{NUMBER})(-(?:beta|rc)\.[1-9][0-9]*)?")


def channel(tag):
    match = TAG.fullmatch(tag)
    if not match:
        raise ValueError(f"Invalid release tag: {tag!r}")
    return "develop" if match[2] else "main"


def version():
    if os.environ.get("GITHUB_REF_TYPE") == "tag":
        tag = os.environ["GITHUB_REF_NAME"]
        channel(tag)
        return tag[1:]
    return "dev-" + subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip()[:12]


def stamp():
    content = INDEX.read_text(encoding="utf-8")
    old = re.search(r"<title>Trofeo Studio ([^<]+)</title>", content).group(1)
    if content.count(old) != 2 or f"<small>{old}</small>" not in content:
        raise ValueError("Check version markers in web/index.html")
    INDEX.write_text(content.replace(old, version()), encoding="utf-8", newline="\n")


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def licenses(packages, name="crate-licenses.zip"):
    with zipfile.ZipFile(SOURCE / name, "w", zipfile.ZIP_DEFLATED) as z:
        records = []
        for item in sorted(packages, key=lambda p: p["id"]):
            if not item["source"]:
                continue
            root = Path(item["manifest_path"]).parent
            label = item["name"] + "-" + item["version"]
            records.append(f"{label}  {item['license']}  {item['source']}")
            for f in root.iterdir():
                if f.is_file() and f.name.upper().startswith(("LICENSE", "LICENCE", "COPYING", "NOTICE", "COPYRIGHT")):
                    z.writestr(label + "/" + f.name, f.read_bytes())
        if not records:
            raise ValueError("Missing crate metadata")
        z.writestr("dependencies.txt", "\n".join(records) + "\n")


def finish(platform, go_license):
    name = "TrofeoStudio-" + version()
    if f"<small>{version()}</small>" not in INDEX.read_text(encoding="utf-8"):
        raise ValueError("Run stamp before building")
    shutil.copytree("docs", OUT / "docs", dirs_exist_ok=True)
    if platform == "linux":
        shutil.copyfile("web/studio.png", OUT / "studio.png")
        shutil.copyfile("installer/install.py", OUT / "install.py")
        (OUT / "install.py").chmod(0o755)
    # Package only catalog art explicitly tracked in the repository.
    for entry in json.loads(Path("templates/atlas/catalog.json").read_text(encoding="utf-8")):
        stem = entry["file"]
        if not re.fullmatch(r"[a-zA-Z0-9_-]+", stem):
            raise ValueError("Invalid Atlas file name")
        design = entry["name"]
        if not re.fullmatch(r"[a-zA-Z0-9_-]+", design):
            raise ValueError("Invalid Atlas name")
        for orientation in ("portrait", "landscape"):
            asset = Path("artwork", "Atlas", design, orientation + ".gif")
            if asset.is_file() and subprocess.run(["git","ls-files","--error-unmatch","--",asset.as_posix()],
                    capture_output=True).returncode == 0:
                target = OUT / "BG" / "Atlas" / design
                target.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(asset, target / asset.name)
                expected = (462, 1920) if orientation == "portrait" else (1920, 462)
                with (target / asset.name).open("rb") as stream:
                    header = stream.read(10)
                if (header[:6] not in (b"GIF87a", b"GIF89a") or
                        (int.from_bytes(header[6:8], "little"), int.from_bytes(header[8:10], "little")) != expected):
                    raise ValueError(f"Invalid Atlas GIF or dimensions: {asset}")
            else:
                raise ValueError(f"Missing Atlas artwork: {asset}")
        asset = Path("artwork", "Atlas", stem + ".gif")
        if asset.is_file() and subprocess.run(["git","ls-files","--error-unmatch","--",asset.as_posix()],
                capture_output=True).returncode == 0:
            (OUT / "BG" / "Atlas").mkdir(parents=True, exist_ok=True)
            shutil.copyfile(asset, OUT / "BG" / "Atlas" / asset.name)
        for kind in ("portrait", "landscape"):
            if not (OUT / "BG" / "Atlas" / design / (kind+".gif")).is_file():
                raise ValueError("Missing GIF")
    for f in ("Linux.en.md", "Linux.md") if platform == "linux" else ("RELEASE.en.md", "RELEASE.md"):
        text = Path("docs", f).read_text(encoding="utf-8")
        text = re.sub(r"\]\((?!https?://|#|\.\./)([^)]+)\)", r"](docs/\1)", text)
        (OUT / f).write_text(text.replace("](../", "]("), encoding="utf-8")
    for f in ["LICENSE", *Path(".").glob("*.md")]:
        shutil.copyfile(f, OUT / f)
    shutil.copyfile(go_license, SOURCE / "GO-LICENSE.txt")
    src = SOURCE / (name + "-source.zip")
    subprocess.run(["git", "archive", "--format=zip", "-o", str(src), "HEAD", "--", ".", ":(exclude)artwork"], check=True)
    (OUT / "BUILD.txt").write_text(
        f"Trofeo Studio {version()}\nCommit: " + subprocess.check_output(
            ["git", "rev-parse", "HEAD"], text=True).strip() +
        "\nSource archive excludes artwork. Copy BG/Atlas to artwork/Atlas before building. CI stamps web/index.html before compilation.\n",
        encoding="utf-8")
    required = ("trofeo-display.exe", "TrofeoStudio.exe") if platform == "windows" else (
        "trofeo-display", "trofeo-studio", "Linux.md", "70-trofeo-studio.rules", "source/display-licenses.zip")
    if any(p.name.lower() in ("trofeo_lcd.exe", "trofeo_lcd") for p in OUT.rglob("*")):
        raise ValueError("Unexpected second driver")
    for file in required:
        if not (OUT / file).stat().st_size:
            raise ValueError(file)
    sums = OUT / "SHA256SUMS.txt"
    files = sorted(f for f in OUT.rglob("*") if f.is_file() and f != sums)
    sums.write_text("".join(f"{digest(f)}  {f.relative_to(OUT).as_posix()}\n" for f in files),
                    encoding="utf-8", newline="\n")
    if platform == "windows":
        with zipfile.ZipFile(OUT.parent / (name + "-Windows-x64.zip"), "w", zipfile.ZIP_DEFLATED) as z:
            for f in files + [sums]:
                z.write(f, f.relative_to(OUT.parent))
    else:
        with tarfile.open(OUT.parent / (name + "-Linux-x86_64.tar.gz"), "w:gz") as t:
            t.add(OUT, arcname=OUT.name)


def main(action):
    if action == "channel":
        print(channel(os.environ["GITHUB_REF_NAME"]))
    elif action == "test":
        for page in [*Path(".").glob("*.md"), *Path("docs").rglob("*.md"), *Path(".github").rglob("*.md")]:
            body = page.read_text(encoding="utf-8")
            if re.search(r"(?im)\b(?:TODO|FIXME|TBD)\b|^\s*[-*+]\s+\[ \]", body):
                raise ValueError(f"Internal task marker in {page}")
        for folder in (Path("."), Path("docs")):
            for page in folder.glob("*.md"):
                base = page.name.removesuffix(".md").removesuffix(".en")
                peer = base + (".md" if page.name.endswith(".en.md") else ".en.md")
                if not (folder / peer).is_file() or f"]({peer})" not in page.read_text(encoding="utf-8"):
                    raise ValueError(f"Missing language counterpart or switch for {page}")
                # Keep links to local guides and images in the selected language.
                english = page.name.endswith(".en.md")
                for link in re.findall(r"\]\(([^)]+)\)", page.read_text(encoding="utf-8")):
                    path = link.split("#", 1)[0]
                    if "://" in path or not path.endswith((".md", ".png", ".svg")):
                        continue
                    target = page.parent / path
                    if not target.is_file():
                        raise ValueError(f"Broken local link in {page}: {link}")
                    if path.endswith(".md") and path != peer and english != path.endswith(".en.md"):
                        raise ValueError(f"Wrong guide language in {page}: {link}")
                    if "screenshots/" in path and english != path.endswith("-en.png"):
                        raise ValueError(f"Wrong screenshot language in {page}: {link}")
        for tag, branch in [("v1.3.0", "main"), ("v1.3.0-beta.2", "develop"), ("v2.0.0-rc.1", "develop")]:
            assert channel(tag) == branch
        for bad in ["v1", "v1.0", "v01.0.0", "v1.0.0-beta", "v1.0.0-rc.0", "v1.0.0/extra"]:
            assert not TAG.fullmatch(bad)
    elif action == "stamp":
        stamp()
    elif action in ("linux", "windows"):
        SOURCE.mkdir(parents=True, exist_ok=True)
        helper = OUT / ("trofeo-display.exe" if action == "windows" else "trofeo-display")
        if not helper.is_file():
            raise ValueError("Missing native display binary")
        target = "x86_64-pc-windows-msvc" if action == "windows" else "x86_64-unknown-linux-gnu"
        deps = json.loads(subprocess.check_output(
            ["cargo", "metadata", "--locked", "--format-version=1", "--filter-platform", target],
            cwd="display"))["packages"]
        licenses(deps, "display-licenses.zip")
        shutil.copyfile("display/assets/OFL.txt", SOURCE / "display-Poppins-OFL.txt")
        goroot = subprocess.check_output(["go", "env", "GOROOT"], text=True).strip()
        finish(action, Path(goroot) / "LICENSE")
    else:
        raise ValueError(action)


if __name__ == "__main__":
    main(sys.argv[1])
