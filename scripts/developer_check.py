"""Offline local check. Never writes generated outputs into the source tree."""
import hashlib, json, os, pathlib, subprocess, sys, tempfile
ROOT=pathlib.Path(__file__).resolve().parents[1]
def run(args, env=None, cwd=ROOT):
    print('+', ' '.join(map(str,args)),flush=True)
    subprocess.run(args,check=True,cwd=cwd,env=env)
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
env=os.environ.copy();env.update(GOTOOLCHAIN='local',GOPROXY='off',GOSUMDB='off',CGO_ENABLED='0',GOARCH='amd64')
env.pop('GOOS',None)
run([sys.executable,'-B','scripts/verify_release.py'])
version=subprocess.check_output(['go','env','GOVERSION'],cwd=ROOT,env=env,text=True).strip()
if version!='go1.26.11':raise SystemExit('Requires exactly Go 1.26.11')
ids=json.loads((ROOT/'BUILD-IDENTITIES.json').read_text())
with tempfile.TemporaryDirectory(prefix='kf-dev-build-') as tmp:
    for target,name,expected in [('linux','keyforge',ids['linux_engine']),('windows','keyforge.exe',ids['engine'])]:
        out=pathlib.Path(tmp)/name
        run(['go','build','-trimpath','-buildvcs=false','-o',str(out),'./cmd/keyforge'],dict(env,GOOS=target))
        if sha(out)!=expected:raise SystemExit(target+' binary identity mismatch')
        print(target+' CLI identity PASS',flush=True)
    if (ROOT/'installer/go.mod').is_file():
        out=pathlib.Path(tmp)/'installer.exe'
        run(['go','build','-trimpath','-buildvcs=false','-o',str(out),'.'],dict(env,GOOS='windows'),ROOT/'installer')
        if sha(out)!=ids['installer']:raise SystemExit('installer binary identity mismatch; preserve source CRLF')
        print('installer identity PASS',flush=True)
run(['go','test','-count=1','./...'],env)
run(['go','run','./examples/go_sdk'],env)
run([sys.executable,'-B','examples/python_sdk.py'])
print('PASS: local developer check; no new cross-platform native claim')
