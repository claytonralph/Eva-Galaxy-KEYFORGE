"""Native fixture worker / public-file campaign. No physical input or secret data."""
from pathlib import Path
import subprocess, json, tempfile, time
root=Path(__file__).resolve().parents[1];exe=root/'bin/linux-amd64/keyforge'; count=0

def run(*args,ok=True,report=True):
    global count
    start=time.monotonic(); p=subprocess.run([exe,*map(str,args)],capture_output=True,timeout=4); elapsed=time.monotonic()-start
    assert (p.returncode==0)==ok,(args,p.returncode)
    count+=1
    if not report:return p.stdout
    j=json.loads(p.stdout);assert j['generation_authorised'] is False and j['secret_entropy_credit_bits']==0 and len(j['missing_evidence'])==6
    assert set(j)<=set('schema label provenance requested_batches diagnostic_batches status failure secret_entropy_credit_bits generation_authorised missing_evidence'.split())
    if ok: assert j['status']=='diagnostic pass only' and j['diagnostic_batches']==j['requested_batches']
    else: assert j['status']=='rejected' and 'failure' in j
    return j,elapsed
for n in (2,8,64):run('quantum-test','--rounds',n)
for fault in ('dead','copied','replay','cross-replay','shifted','short','oversize','bad-frame','trailing','hang','failure','unknown'):
    j,elapsed=run('quantum-test','--rounds',4,'--fault',fault,ok=False)
    if fault=='hang': print(f'Noncooperative direct fixture child rejected after {elapsed:.3f}s');assert elapsed<3
    if fault in ('dead','copied','replay','cross-replay','shifted'):assert j['diagnostic_batches']==1
with tempfile.TemporaryDirectory() as d:
    d=Path(d); a,b=d/'a',d/'b';frame=run('quantum-fixture-worker','--rounds',2,'--fault','normal',report=False)
    assert len(frame)==2056;a.write_bytes(frame[8:1032]);b.write_bytes(frame[1032:]);args=('quantum-test','--rounds',2,'--public-a',a,'--public-b')
    j,_=run(*args,b);assert j['provenance']=='public-dataset'
    run(*args,a,ok=False);run(*args,d/'missing',ok=False)
    b.write_bytes(frame[1032:-1]);run(*args,b,ok=False)
    b.write_bytes(bytes(65537));run(*args,b,ok=False)
    run('quantum-test','--public-a',a,ok=False)
    run('generate','--mode','hybrid-experimental','--bits',256,'--out',d/'no-key',ok=False,report=False);assert not (d/'no-key').exists()
print(f'PASS: {count} native QUANTUM CLI invocations; zero physical entropy credit; hybrid locked')
