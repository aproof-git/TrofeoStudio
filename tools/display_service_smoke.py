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
    art = root / "BG/Atlas/Duel"
    art.mkdir(parents=True)
    (art / "portrait.gif").write_bytes(b"GIF89a")
    pid = root / "manager.pid"
    ctl = root / "systemctl"
    ctl.write_text("""#!/bin/sh
case "$2" in
show) cat "$XDG_RUNTIME_DIR/manager.pid" 2>/dev/null || echo 0;;
stop) kill -TERM "$(cat "$XDG_RUNTIME_DIR/manager.pid")" && rm "$XDG_RUNTIME_DIR/manager.pid";;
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
        for i in range(2):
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
            if not i:
                api("displayStart",Mode="duel/portrait/24/420",P={"C":{"lhm":"false"}},Version=state["DB"]["Version"])
                worker=int(pid.read_text())
            else:
                assert state["NativeDisplay"]["Running"] and worker==int(pid.read_text())
                api("displayStop")
            api("quit")
            assert proc.wait(timeout=10)==0
            status=root/"trofeo-display-stats.json"
            if not i:
                time.sleep(2)
                assert json.loads(status.read_text())["Rate"]=="23.8"
            else:
                for _ in range(40):
                    if not status.exists():
                        break
                    time.sleep(.1)
                assert not status.exists()
    finally:
        if proc and proc.poll() is None:
            proc.terminate()
        if pid.exists():
            os.kill(int(pid.read_text()),signal.SIGTERM)
    print("Display service · start, editor exit, telemetry, reconnect, stop PASS")


with tempfile.TemporaryDirectory() as temp:
    run(Path(temp))
