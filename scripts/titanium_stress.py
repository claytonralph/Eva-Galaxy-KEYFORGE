"""Disposable Linux CLI stress. No material printed or retained."""
import concurrent.futures, json, os, pathlib, stat, subprocess, tempfile, time
root=pathlib.Path(__file__).resolve().parents[1]
exe=root/'bin/linux-amd64/keyforge'
start=time.monotonic()
def invoke(*args):
    return subprocess.run([exe,*map(str,args)],capture_output=True,timeout=12)
with tempfile.TemporaryDirectory() as td:
    d=pathlib.Path(td)
    def generate(i):
        bits=(256,512,1024)[i%3];p=d/f'out{i}'
        r=invoke('generate','--mode','os','--bits',bits,'--out',p)
        assert r.returncode==0, r.stderr.decode(errors='replace')
        raw=p.read_bytes();assert len(raw)==bits//8 and stat.S_IMODE(p.stat().st_mode)==0o600
        assert raw not in r.stdout+r.stderr and raw.hex().encode() not in r.stdout+r.stderr
        p.unlink()
    with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:list(pool.map(generate,range(384)))
    p=d/'contended'
    with concurrent.futures.ThreadPoolExecutor(max_workers=12) as pool:
        results=list(pool.map(lambda _:invoke('generate','--mode','os','--bits',512,'--out',p),range(48)))
    assert sum(r.returncode==0 for r in results)==1
    assert p.stat().st_size==64;p.unlink()
    fifo=d/'fifo';os.mkfifo(fifo)
    assert invoke('analyse','--public-file',fifo).returncode!=0;fifo.unlink()
    assert invoke('analyse','--public-file','/dev/zero').returncode!=0
    assert not list(d.iterdir())
    for _ in range(8):
        r=invoke('monitor','--rounds',64,'--fault','normal');assert r.returncode==0
        reports=json.loads(r.stdout);assert len(reports)==64 and all(x['secret_entropy_credit_bits']==0 for x in reports)
print(f'PASS: 384 independent outputs; 48 competing writers (one success); 2 special-file rejections; 512 monitored public batches; elapsed {time.monotonic()-start:.3f}s')
