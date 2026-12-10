"""Independent public matrix replay and resource-interface adversarial regression."""
from pathlib import Path
import base64, hashlib, json, os, subprocess, tempfile, copy
root=Path(__file__).resolve().parents[1]
exe=root/('bin/windows-amd64/keyforge.exe' if os.name=='nt' else 'bin/linux-amd64/keyforge')
base=json.loads((root/'fixtures/axiom-resource-hypothetical.json').read_text())
count=0
def call(*args,ok=True):
    global count
    p=subprocess.run([exe,*map(str,args)],capture_output=True,timeout=12);count+=1
    assert (p.returncode==0)==ok,(args,p.stderr)
    if not ok: assert not p.stdout;return
    return json.loads(p.stdout)
# Existing Go PublicFixture algorithm reproduced independently below.
# Parse the public vectors input fixtures instead of using the implementation.
import sys
sys.path.insert(0,str(root/'python'))
import reference
# Independently create the public fixture using the reference module.
fixture=reference.public
x=fixture('a',512)+fixture('b',512)
assert len(x)==1024
for k in (256,512,1024):
    r=call('extract-concat-test','--bits',k)
    seed=base64.b64decode(r['public_seed_base64'],validate=True);v=base64.b64decode(r['public_vector_base64'],validate=True)
    n=len(x)*8;sn=n+k-1
    assert bytes(r['public_commitment_sha256'])==hashlib.sha256(x).digest()
    assert r['seed_bits']==sn and r['saved_seed_bits']==k-1 and not r['generation_authorised'] and r['secret_entropy_credit_bits']==0
    # Independent Python integer parity, with a window of the reversed seed.
    xb=int.from_bytes(x,'big');sb=int.from_bytes(seed,'big')>>(len(seed)*8-sn)
    rev=int(f'{sb:0{sn}b}'[::-1],2);mask=(1<<n)-1
    y=0
    for row in range(k):
        y=(y<<1)|((xb & ((rev>>row)&mask)).bit_count()&1)
    # The window above is oriented MSB-first; compare actual matrix output.
    assert y.to_bytes(k//8,'big')==v, (k,'matrix mismatch')
    print(f'PASS {k} bits: {sn} seed bits, {k-1} saved, independent matrix replay')
call('extract-concat-test','--bits',128,ok=False)
call('extract-concat-test','--bits',256,'--out','never.bin',ok=False)
with tempfile.TemporaryDirectory() as td:
    p=Path(td)/'public.json'
    def assess(obj,ok=True):
        p.write_text(json.dumps(obj));return call('assess-resources','--model',p,ok=ok)
    r=assess(base);assert r['minimum_purification_qubits']==16 and r['minimum_double_run_queries']==201 and r['generation_authorised'] is False
    p.write_text(json.dumps(base['model']));old=call('assess','--model',p);assert r['assessment']==old
    for key,value in [('double_run_advice_qubits',15),('double_run_query_budget',200),('double_run_gate_budget',19999),('side_information_qubits',-1),('resource_status','qualified'),('oracle_coins','reused'),('extraction_reference','mismatch'),('ordinary_nonchallenge_queries',2**62),('ideal_bound_kind','exact'),('advice_class','classical'),('integrity_gate_budget',0)]:
        a=copy.deepcopy(base);a['resources'][key]=value;assess(a,False)
    a=copy.deepcopy(base);del a['resources']['ordinary_advice_qubits'];assess(a,False)
    a=copy.deepcopy(base);a['generation_authorised']=True;assess(a,False)
    a=copy.deepcopy(base);a['resources']['ordinary_advice_qubits']=None;assess(a,False)
    p.write_text(json.dumps(base).replace('"side_information_qubits": 8','"side_information_qubits": 8, "side_information_qubits": 8'));call('assess-resources','--model',p,ok=False)
    # E7: correctly declared double-run bound remains necessary in v3.
    a=copy.deepcopy(base);a['model'].update(h2='255',hmin='255',delta2='1',delta_min='1',log_ideal_attacker='-inf',log_ideal_double_run='-2',log_bad_event='-inf')
    r=assess(a);b=r['assessment']['bounds']['confidentiality'];assert not b['exact_zero'] and 2**(b['log2_upper_ticks']/256)>=0.5
print(f'PASS: {count} native CLI invocations')
