"""Start the shipped Linux executable and exercise the real renderer without USB."""
import base64, json, os, struct, subprocess, sys, tempfile, urllib.request, urllib.error
from pathlib import Path
from urllib.parse import urlsplit
from selectors import DefaultSelector, EVENT_READ

def run(root, exe):
    proc = subprocess.Popen([exe,'--no-browser','--data-dir',str(root)],stdout=subprocess.PIPE,text=True)
    try:
        with DefaultSelector() as sel:
            sel.register(proc.stdout,EVENT_READ)
            assert sel.select(timeout=15), "startup timeout"
        url=proc.stdout.readline().strip()
        assert url.startswith("http://127.0.0.1:")
        def api(method,**kw):
            req=urllib.request.Request(url+'api/'+method,data=json.dumps(kw).encode(),
                 headers={'Origin':'http://'+urlsplit(url).netloc,'X-Studio':'1','Content-Type':'application/json'})
            try:
                with urllib.request.urlopen(req,timeout=40) as r:
                    return r.read() if method=='preview' else json.load(r)
            except urllib.error.HTTPError as ex:
                raise RuntimeError(ex.read().decode()) from ex
        state=api('state')
        assert state['Platform']=='linux' and not state['Offline']
        assert len(state['Factory'])==13 and len(state['Classic'])==7
        assert subprocess.check_output([exe,'--no-browser','--data-dir',str(root)],text=True,timeout=10).strip()==url
        assert api("scan",P=state['Factory'][0]) is not None
        original=(root/'trofeo.conf').read_bytes()
        (root/'BG'/'test.gif').write_bytes(base64.b64decode("R0lGODlhAQABAIAAAAAAAP///ywAAAAAAQABAAACAUwAOw=="))
        for p in state['Factory'] + state['Classic']:
            assert p['C']['lhm_url']=='hwmon'
            if p['ID']=='mood-game':
                p["C"]["background"]="BG/test.gif"
            for wide in (False,True):
                if wide:
                    p['C'].update(p['Other']['C'])
                    p['Layout']=p['Other']['Layout']
                api("validate",P=p)
                b=api('preview',P=p,Mode='idle')
                size=struct.unpack('>II',b[16:24])
                assert size==((1920,462) if wide else (462,1920)),size
                assert len(b)>1000 and b.startswith(b'\x89PNG')
                print(p['Name'],size,len(b))
                if os.getenv("STUDIO_TEST_OUTPUT"):
                    (Path(os.environ["STUDIO_TEST_OUTPUT"])/(p['ID']+'-'+p["C"]["orientation"]+'.png')).write_bytes(b)
        assert original==(root/'trofeo.conf').read_bytes()
        api('quit')
        assert proc.wait(timeout=10)==0
        assert not (root/'StudioData/session').exists()
    finally:
        if proc.poll() is None:
            proc.terminate()
            proc.wait(timeout=10)
if __name__=="__main__":
    with tempfile.TemporaryDirectory(prefix="trofeo linux ") as t:
        run(Path(t),str(Path(sys.argv[1]).resolve()))
