"""Native Linux CLI integration. All generated material is disposable and never printed."""
import pathlib,subprocess,tempfile,json,os,stat,decimal
root=pathlib.Path(__file__).resolve().parents[1]
exe=root/'bin/linux-amd64/keyforge'
checks=0
def call(*a,ok=True):
    global checks
    p=subprocess.run([exe,*map(str,a)],capture_output=True,timeout=12)
    assert (p.returncode==0)==ok,(a,p.returncode,p.stderr.decode(errors='replace'))
    checks+=1
    return p
with tempfile.TemporaryDirectory() as d:
    d=pathlib.Path(d)
    for bits in (256,512,1024):
        path=d/f'key{bits}'
        p=call('generate','--mode','os','--bits',bits,'--out',path)
        raw=path.read_bytes();assert len(raw)==bits//8 and stat.S_IMODE(path.stat().st_mode)==0o600
        assert raw not in p.stdout+p.stderr and raw.hex().encode() not in p.stdout+p.stderr
        call('generate','--mode','os','--bits',bits,'--out',path,ok=False);assert path.read_bytes()==raw
        path.unlink()
        p=call('extract-test','--bits',bits);j=json.loads(p.stdout);assert len(bytes.fromhex(j['test_vector_hex']))==bits//8 and 'TEST ONLY' in j['label']
    for fault in ('dead','biased','repeat','short','copied','inverted','failure','timeout'):
        call('simulate','--fault',fault,ok=False);call('extract-test','--fault',fault,ok=False)
    call('simulate','--fault','normal');call('generate','--mode','hybrid-experimental','--bits',256,'--out',d/'hybrid',ok=False)
    call('generate','--bits',256,'--out',d/'no-mode',ok=False);call('extract-test','--out',d/'lab',ok=False)
    call('generate','--mode','os','--bits',255,'--out',d/'invalid',ok=False)
    call('bound',ok=False);call('analyse','--public-file',d/'missing',ok=False)
    assert not list(d.iterdir())
    # The legacy one-epsilon API must fail closed even with a complete v1 request.
    call('bound','--bits',256,'--h2',512,'--hmin',512,'--log-epsilon',-80,'--log-bad-event',-300,'--delta2',20,'--delta-min',25,'--assume-model',ok=False)
    for fault in ('normal','replay','cross-replay','shifted','shifted-inverted','dead','timeout'):
        p=call('monitor','--rounds',16,'--fault',fault,ok=fault=='normal');r=json.loads(p.stdout)
        assert len(r)==(16 if fault=='normal' else 2) and all(x['secret_entropy_credit_bits']==0 for x in r)
        assert r[-1]['status']==('diagnostic pass' if fault=='normal' else 'rejected')
    call('monitor','--rounds',65,ok=False)
    call('version'); call('--help')
print(f'PASS: {checks} native CLI invocations, including legacy model rejection. No key material logged or retained.')
