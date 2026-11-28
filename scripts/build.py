#!/usr/bin/env python3
"""Fixed local build; no install or real device changes."""
import os,sys,platform,subprocess,shutil,tempfile,hashlib
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]; OUT=ROOT/'artifacts/rebuild'
if platform.machine().lower() not in ('x86_64','amd64') or sys.platform not in ('linux','win32'):sys.exit('Linux/Windows x64 required')
OUT.mkdir(parents=True,exist_ok=True)
ENV=dict(os.environ,GOTOOLCHAIN='local',GOPROXY='off',GOSUMDB='off',GOWORK='off',GOENV='off',CGO_ENABLED='0')
for k in ('GOOS','GOARCH','GOFLAGS'):ENV.pop(k,None)
def run(*args,extra=None,timeout=180):
    print('+',*args,flush=True);subprocess.run(args,cwd=ROOT,env=dict(ENV,**(extra or {})),check=True,timeout=timeout)
run('go','version');run(sys.executable,'-V');run('go','test','-count=1','-v','./...');run('go','vet','./...')
if sys.platform=='linux':run('go','test','-race','-count=1','./...',extra={'CGO_ENABLED':'1'})
for system,name in [('linux','PrecisionPad-linux-x86_64'),('windows','PrecisionPad-windows-x64.exe')]:
    target={'GOOS':system,'GOARCH':'amd64'}
    run('go','vet','./...',extra=target);run('go','build','-trimpath','-ldflags=-s -w','-o',str(OUT/name),'.',extra=target)
run(sys.executable,'-B','tools/test_artifact_format.py');run(sys.executable,'-B','tools/test_hybrid_frame.py')
if sys.platform=='linux':
    n=OUT/'native';n.mkdir(exist_ok=True);so=n/'libprecisionpad-drag.so'
    run('cc','-O2','-Wall','-Wextra','-Werror','-fPIC','-fvisibility=hidden','-shared','-Wl,-z,relro,-z,now','-o',str(so),'native/libinput-drag.c','-ldl','-pthread');shutil.copy2(ROOT/'native/install-linux-drag.sh',n)
    run(sys.executable,'-B','tests/http_smoke.py',str(OUT/'PrecisionPad-linux-x86_64'),timeout=30);run(sys.executable,'-B','tests/test_native_uninstall.py');run('bash','-n','native/install-linux-drag.sh')
    with tempfile.TemporaryDirectory() as t:
        run('cc','-shared','-fPIC','-o',t+'/libfakeinput.so','tests/fake-libinput.c');run('cc','-o',t+'/harness','tests/fake-harness.c','-L'+t,'-lfakeinput','-Wl,-rpath,'+t);run(t+'/harness',extra={'LD_PRELOAD':str(so)})
else:print('SKIP Linux-only race/C/HTTP/uninstall/ABI checks on Windows')
if shutil.which('node'):run('node','--check','ui/app.js')
else:print('SKIP node syntax check: node missing')
for f in sorted(OUT.rglob('*')):
    if f.is_file():print(hashlib.sha256(f.read_bytes()).hexdigest(),f.stat().st_size,f.relative_to(ROOT))
print('BUILD_RECIPE_PASS; hardware and signing NOT_RUN')
