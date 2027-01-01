"""Linux process integration. Simulated USB and user manager, real Studio and service process."""
import hashlib
import json
import os
from pathlib import Path
import signal
import subprocess
import tempfile
import time
import urllib.request
from urllib.parse import urlsplit


def run(root):
    tool = root / "trofeo-display"
    tool.write_text('#!/bin/sh\necho READY\nwhile read -r row; do echo "RATE 23.8"; done\n')
    tool.chmod(0o755)
    exe = root / "trofeo-studio"
    digest = hashlib.sha256(tool.read_bytes()).hexdigest()
    subprocess.run(["go", "build", "-buildvcs=false", "-ldflags=-X main.displayHash=" + digest, "-o", exe, "."], check=True)
    (root / ".studio-install").write_text("1\n")
    for item in json.loads(Path("templates/atlas/catalog.json").read_text()):
        art = root / "BG/Atlas" / item["name"]
        art.mkdir(parents=True)
        for orientation in ("portrait","landscape"):
            (art / (orientation+".gif")).write_bytes(b"GIF89a")
    pid = root / "manager.pid"
    ctl = root / "systemctl"
    ctl.write_text("""#!/bin/sh
case "$2" in
show) cat "$XDG_RUNTIME_DIR/manager.pid" 2>/dev/null || echo 0;;
stop) kill -TERM "$(cat "$XDG_RUNTIME_DIR/manager.pid")" && rm "$XDG_RUNTIME_DIR/manager.pid"
      for i in $(seq 1 50);do test -e "$XDG_RUNTIME_DIR/trofeo-display-stats.json" || break; sleep .1;done;;
*) exit 1;;
esac
""")
    ctl.chmod(0o755)
    runner = root / "systemd-run"
    runner.write_text("""#!/usr/bin/env python3
import sys,os,subprocess
from pathlib import Path
worker=subprocess.Popen(sys.argv[sys.argv.index("--")+1:],env=dict(os.environ,INVOCATION_ID="mock"),stdin=subprocess.DEVNULL,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,start_new_session=True)
Path(os.environ["XDG_RUNTIME_DIR"]+"/manager.pid").write_text(str(worker.pid))
""")
    runner.chmod(0o755)
    data = root / "data"
    (data / "BG/Atlas/Duel").mkdir(parents=True)
    (data / "BG/Atlas/Duel/portrait.gif").write_bytes(b"GIF89a")
    env = dict(os.environ, PATH=str(root)+":"+os.environ["PATH"], XDG_RUNTIME_DIR=str(root), HOME=str(root))
    proc = None
    try:
        for i in range(4):
            proc = subprocess.Popen([exe,"--no-browser","--data-dir",data],stdout=subprocess.PIPE,text=True,env=env)
            url = proc.stdout.readline().strip()
            def api(op, **kw):
                request=urllib.request.Request(url+"api/"+op,data=json.dumps(kw).encode(),headers={"Origin":"http://"+urlsplit(url).netloc,"X-Studio":"1","Content-Type":"application/json"})
                try:
                    return json.load(urllib.request.urlopen(request,timeout=25))
                except urllib.error.HTTPError as error:
                    raise RuntimeError(error.read().decode()) from error
            state=api("state")
            assert state["NativeDisplay"]["Service"]
            if i==0:
                api("displayStart",Mode="duel/portrait/30/422",P={"C":{"lhm":"false"}},Version=state["DB"]["Version"])
                worker=int(pid.read_text())
                p=state["DB"]["Profiles"][1]
                assert p["ID"]=="atlas-apex"
                bad=dict(p, Layout=p["Layout"]+"\n# custom")
                try:
                    api("apply",P=bad,Version=state["DB"]["Version"])
                    raise AssertionError("invalid layout")
                except RuntimeError as err:
                    assert "Unsupported" in str(err)
                assert worker==int(pid.read_text())
                api("apply",P=p,Version=state["DB"]["Version"])
                assert worker!=int(pid.read_text())
                worker=int(pid.read_text())
                assert "Apex" in api("displayStatus")["Label"]
                assert "30 FPS" in api("displayStatus")["Label"]
                state=api("state")
                refreshed=api("displayStart",Mode="current/keep/24/420",P={},Version=state["DB"]["Version"])
                assert "Apex" in refreshed["Label"] and "24 FPS" in refreshed["Label"], refreshed
                assert refreshed["Output"]["Chroma"]=="420"
                worker=int(pid.read_text())
            elif i==1:
                assert state["NativeDisplay"]["Running"] and worker==int(pid.read_text())
            elif i==2:
                assert state["NativeDisplay"]["Running"] and worker!=int(pid.read_text())
                assert "Apex" in state["NativeDisplay"]["Label"]
                api("displayStop")
            else:
                assert not state["NativeDisplay"]["Running"] and not pid.exists()
            api("quit")
            assert proc.wait(timeout=10)==0
            status=root/"trofeo-display-stats.json"
            if i==0:
                time.sleep(2)
                assert json.loads(status.read_text())["Rate"]=="23.8"
            if i==1:
                subprocess.run([ctl,"--user","stop"],env=env,check=True)
            if i>=1:
                assert not status.exists()
    finally:
        if proc and proc.poll() is None:
            proc.terminate()
        if pid.exists():
            os.kill(int(pid.read_text()),signal.SIGTERM)
    print("Display service · start, editor exit, telemetry, reconnect, stop PASS")


with tempfile.TemporaryDirectory() as temp:
    run(Path(temp))
