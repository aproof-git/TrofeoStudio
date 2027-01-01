"""Install, upgrade and remove a real package in a disposable HOME."""
import os
from pathlib import Path
import subprocess
import sys
import tempfile

package = Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory() as temp:
    home = Path(temp) / "Test Home 100%"
    home.mkdir()
    data = home / "xdg"
    cfg = home / ".config"
    env = dict(os.environ, HOME=str(home), XDG_DATA_HOME=str(data), XDG_CONFIG_HOME=str(cfg))
    target = home / ".local/opt/trofeo-studio"
    shortcut = home / "Desktop/trofeo-studio.desktop"
    menu = data / "applications/trofeo-studio.desktop"
    profile = data / "trofeo-studio/StudioData/profiles.json"
    profile.parent.mkdir(parents=True)
    profile.write_text("unchanged")
    auto = cfg / "autostart/trofeo-studio.desktop"
    auto.parent.mkdir(parents=True)
    auto.write_text("unrelated")
    def run(*options, ok=True, source=package):
        p = subprocess.run([sys.executable, source / "install.py", *options], env=env, input=b"n\n", capture_output=True)
        assert (p.returncode == 0) == ok, p.stderr
    run()
    assert not shortcut.exists() and menu.is_file() and "100%%" in menu.read_text()
    assert os.access(target / "trofeo-studio", os.X_OK)
    run("--desktop", ok=False)
    assert not shortcut.exists() and profile.read_text() == "unchanged"
    run("--desktop", "--replace")
    assert shortcut.is_file() and menu.read_bytes() == shortcut.read_bytes()
    (target / "personal").write_text("private")
    run("--uninstall", source=target, ok=False)
    assert (target / "personal").read_text() == "private"
    (target / "personal").unlink()
    run("--uninstall", source=target)
    assert not any(p.exists() for p in (target, shortcut, menu))
    assert profile.read_text() == "unchanged" and auto.read_text() == "unrelated"
    print("Linux installation, update, user files and uninstall PASS")
