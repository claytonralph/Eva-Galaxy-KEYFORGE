"""Local SDK example; disposable use only. No output bytes printed."""
import sys, tempfile
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from nexus.client import Keyforge, EngineError
k=Keyforge()
assert k.check() == '0.12.0-experimental'
assert k.quantum_diagnostics(2)['secret_entropy_credit_bits']==0
with tempfile.TemporaryDirectory(prefix='kf-sdk-') as d:
    for bits in (256,512,1024):
        p=Path(d)/f'{bits}.bin'
        r=k.generate_disposable(bits,p,acknowledge=True)
        assert r['bytes']==p.stat().st_size==bits//8
        try: k.generate_disposable(bits,p,acknowledge=True)
        except EngineError: pass
        else: raise RuntimeError('overwrite accepted')
print('PASS: Python SDK version, public diagnostics, three sizes and no-overwrite')
