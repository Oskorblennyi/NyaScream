"""Build Windows x64 binaries and embed the addon into the installer.
Requires Python 3 and Go 1.23+ on the build machine, not on the user's PC.
Uses the supplied Windows manifest resources. No external Python packages.
"""
from pathlib import Path
import hashlib, os, subprocess, zipfile
root = Path(__file__).resolve().parent
out = root / 'dist'
out.mkdir(exist_ok=True)
env = dict(os.environ, GOOS='windows', GOARCH='amd64', CGO_ENABLED='0')
def build(directory, target, flags):
    subprocess.run(['go', 'build', '-trimpath', '-ldflags', flags, '-o', str(target), '.'], cwd=root/directory, env=env, check=True)
flags = '-H=windowsgui -s -w'
worker = out/'NyaScream.exe'
watcher = out/'NyaScreamWatcher.exe'
build('WorkerSource', worker, flags)
build('WorkerSource', watcher, flags+' -X main.defaultMode=watcher')
files = [(p,p.relative_to(root).as_posix()) for folder in ('Interface/AddOns/NyaScream','NyaScream/Sounds') for p in (root/folder).rglob('*') if p.is_file() and p.name not in ('Custom.wav','Custom.ogg')]
files += [(worker,'NyaScream/NyaScream.exe'), (watcher,'NyaScream/NyaScreamWatcher.exe')]
with zipfile.ZipFile(root/'Installer/payload.zip','w',zipfile.ZIP_DEFLATED) as z:
    for p,n in sorted(files,key=lambda x:x[1]): z.write(p,n)
setup = out/'NyaScreamSetup.exe'
build('Installer', setup, flags)
(out/'SHA256SUMS.txt').write_text(''.join(f'{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.name}\n' for p in (setup,worker,watcher)),encoding='utf-8')
print('Built:',setup)
