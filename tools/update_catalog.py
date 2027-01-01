"""Build and sign a local Pulse catalog. Never uploads files or receives passwords."""
import argparse
import hashlib
import json
import re
import subprocess
import tempfile
from pathlib import Path

def digest(path):
    h = hashlib.sha256()
    with path.open('rb') as src:
        for chunk in iter(lambda: src.read(1048576), b''):
            h.update(chunk)
    return h.hexdigest()

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('channel', choices=['stable','preview'])
    parser.add_argument('version')
    parser.add_argument('packages', type=Path)
    parser.add_argument('output', type=Path)
    parser.add_argument('--de', required=True)
    parser.add_argument('--en', required=True)
    parser.add_argument('--key', type=Path, default=Path.home()/'.trofeo-signing'/'pulse.pem')
    args = parser.parse_args()
    version = args.version
    if not re.fullmatch(r'1\.8\.[4-9](-beta\.[1-9][0-9]{0,3})?', version) or (args.channel=='stable' and '-' in version):
        parser.error('Invalid Pulse version/channel')
    notes = {'de':args.de.strip(),'en':args.en.strip()}
    if not all(notes.values()):
        parser.error('German and English notes required')
    hashes = {}
    for line in (args.packages/'SHA256SUMS.txt').read_text(encoding='utf-8-sig').splitlines():
        if not line.strip():
            continue
        checksum, name = line.split(maxsplit=1)
        name = name.lstrip('*')
        if name in hashes:
            parser.error('Duplicate checksum')
        hashes[name] = checksum.lower()
    files = {}
    for target, suffix in [('windows','Windows-x64-Setup.exe'),('portable','Windows-x64.zip'),('linux','Linux-x86_64.tar.gz')]:
        name = f'TrofeoStudio-{version}-{suffix}'
        path = args.packages/name
        size = path.stat().st_size
        if not 0 < size <= 2**31 or path.is_symlink() or digest(path) != hashes.get(name):
            parser.error('Check package '+name)
        files[target] = {'sha256':hashes[name],'size':size}
    body = json.dumps(dict(schema=1,channel=args.channel,version=version,files=files,notes=notes),
                      sort_keys=True,ensure_ascii=False,indent=2).encode()+b'\n'
    if len(body)>65536:
        parser.error('Catalog too large')
    public = Path(__file__).resolve().parents[1]/'internal/updates/public.pem'
    args.output.mkdir(parents=True,exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        name = args.channel+'.json'
        data = Path(tmp)/name
        sig = Path(tmp)/(name+'.sig')
        data.write_bytes(body)
        subprocess.run(['openssl','pkeyutl','-sign','-rawin','-inkey',args.key,'-in',data,'-out',sig],check=True)
        subprocess.run(['openssl','pkeyutl','-verify','-rawin','-pubin','-inkey',public,'-in',data,'-sigfile',sig],check=True)
        for f in (data,sig):
            (args.output/f.name).write_bytes(f.read_bytes())
        print('Local only / Nur lokal:',args.output)
if __name__=='__main__':
    main()
