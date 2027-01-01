"""Prepare and verify bilingual Pulse maintenance releases."""
import re
import sys
from pathlib import Path

def prepare(version, notes):
    if not re.fullmatch(r'1\.8\.[1-9][0-9]*', version):
        raise ValueError(version)
    index = Path("web/index.html").read_text(encoding="utf-8")
    old = re.search(r"<title>Trofeo Studio (1\.8\.[0-9]+)</title>", index)[1]
    if notes and (len(notes) != 2 or int(version.split(".")[2]) != int(old.split(".")[2])+1):
        raise ValueError("Expected next patch and DE/EN notes")
    if not notes and old != version:
        raise ValueError("Tag and web version differ")
    changes = {}
    for filename in ["web/index.html","display/Cargo.toml","display/Cargo.lock","README.md","README.en.md","docs/Linux.md","docs/Linux.en.md"]:
        p = Path(filename)
        text = p.read_text(encoding="utf-8")
        if filename.startswith("display/"):
            key = 'name = "trofeo-display"\nversion = "' + old + '"'
            if text.count(key) != 1:
                raise ValueError(filename)
            text = text.replace(key, key.replace(old,version))
        elif filename.startswith("web/"):
            if text.count(old)!=2 or f"<small>{old}</small>" not in text:
                raise ValueError(filename)
            text = text.replace(old,version)
        else:
            text = "".join(line.replace(old,version) if not line.startswith("|") and
                           any(x in line for x in ("# Trofeo Studio","releases/","TrofeoStudio-","shields.io"))
                           else line for line in text.splitlines(True))
        changes[p] = text
    for i, name in enumerate(("CHANGELOG.md","CHANGELOG.en.md")):
        p = Path(name)
        text = p.read_text(encoding="utf-8")
        at = text.index("## ")
        if notes:
            note = notes[i].strip()
            if not note or "\n" in note or "\r" in note:
                raise ValueError("One paragraph per language")
            text = text[:at]+f"## {version} · Pulse\n\n{note}\n\n"+text[at:]
        if not text[at:].startswith(f"## {version} "):
            raise ValueError(name)
        changes[p] = text
    if notes:
        for p, text in changes.items():
            p.write_text(text,encoding="utf-8",newline="\n")

if __name__=="__main__":
    if (len(sys.argv),sys.argv[1:2]) not in [(3,["check"]),(5,["prepare"])]:
        raise SystemExit('check VERSION | prepare VERSION "DE" "EN"')
    prepare(sys.argv[2],sys.argv[3:])
