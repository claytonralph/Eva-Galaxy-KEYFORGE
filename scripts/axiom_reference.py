"""Independent Decimal comparison, NOT a proof of the outward enclosure."""
from decimal import Decimal as D, localcontext
from pathlib import Path
import json, tempfile, subprocess, random
root=Path(__file__).resolve().parents[1]
exe=root/'bin/linux-amd64/keyforge'
base=json.loads((root/'fixtures/axiom-hypothetical.json').read_text())
rng=random.Random(301)
cases=[(256,'512','512','-80','-300','20','25'),(512,'512','500','-30','-70','0','0'),(1024,'1024','900','0','-300','1','2'),(256,'4096','4096','-4096','-4096','4096','4096'),(256,'0','0','-inf','-inf','0','0'),(256,'512','512','-inf','-4096','0','0'),(1024,'512.125','500.000001','-0.1','-100','0.000001','0.001'),(256,'512','512','-1000','-2000','0.000001','0.000002'),(512,'100.000001','99.999999','-1.000001','-0.000001','0.000001','0.000002')]
for _ in range(40):
 k=rng.choice([256,512,1024]);h=rng.randrange(1,2000);hm=rng.randrange(h+1);d=rng.randrange(300)
 cases.append((k,f'{h}.123456',f'{hm}.012345',f'-{rng.randrange(1000)}.123456',f'-{rng.randrange(1500)}.654321',f'{d}.000001',f'{d+1}.234567'))
count=0;worst=D(0)
with tempfile.TemporaryDirectory() as td,localcontext() as ctx:
 ctx.prec=160;ctx.Emax=999999;ctx.Emin=-999999
 p=Path(td)/'public-model.json';two=D(2);one=D(1);zero=D(0);half=D('0.5')
 for idx,(k,h,hm,e,b,d,dm) in enumerate(cases):
  # Separate hypotheses deliberately vary, including exact-zero cases.
  a=e if idx%3==0 else '-inf' if idx%3==1 else '-71.25'
  br=e
  integ=e if idx%2==0 else '-17.75'
  obj=dict(base,bits=k,h2=h,hmin=hm,log_ideal_attacker=a,log_ideal_double_run=br,log_ideal_integrity=integ,log_bad_event=b,delta2=d,delta_min=dm);p.write_text(json.dumps(obj))
  r=json.loads(subprocess.check_output([exe,'assess','--model',p],timeout=10));assert r['input']==obj and not r['generation_authorised'] and r['secret_entropy_credit_bits']==0
  ea=zero if a=='-inf' else two**D(a);eb=zero if br=='-inf' else two**D(br);ep=zero if integ=='-inf' else two**D(integ);bad=zero if b=='-inf' else two**D(b);coll=two**(D(k)-D(h));defect=two**D(d)-one;var=ep*(one-ep) if ep<=half else D('0.25')
  loose=min(one,ep+(defect*ep).sqrt());minimum=min(one,two**D(dm)*ep)
  refs={'collision_defect':coll,'confidentiality':min(one,ea+(eb*coll).sqrt()+two*bad),'integrity_loose':loose,'integrity_centred_candidate':min(one,ep+(defect*var).sqrt()),'integrity_min':minimum,'integrity_best_standard':min(loose,minimum),'leftover_distance':min(one,half*two**((D(k)-D(hm))/two))}
  for name,x in refs.items():
   v=r['bounds'][name];assert v['ticks_per_bit']==256
   if x==0:assert v['exact_zero']
   else:
    assert not v['exact_zero'];delta=D(v['log2_upper_ticks'])/256-x.ln()/two.ln();assert delta>=D('-1e-140'),(name,obj,delta)
    # Near-zero collision deficits are intentionally quantised upward; relative log slack may be large.
    assert delta<D('0.02'),(name,delta)
    worst=max(worst,delta)
   count+=1
 # CLI rejection, no generation path or secret credit.
 bads=[json.dumps(dict(base,claims={})),json.dumps(dict(base,generation_authorised=True)),json.dumps(dict(base,h2='NaN')),json.dumps(base).replace('"bits": 256','"bits": 256, "bits": 512'),json.dumps(dict(base,log_ideal_double_run='-4097')),json.dumps(dict(base,claims=dict(base['claims'],joint_entropy='qualified')))]
 for raw in bads:
  p.write_text(raw);r=subprocess.run([exe,'assess','--model',p],capture_output=True,timeout=10);assert r.returncode!=0 and not r.stdout
 print(f'PASS: {len(cases)} independent Decimal cases, {count} bound comparisons; {len(bads)} rejected CLI model inputs; max observed grid slack {worst:.8f} bits (includes near-zero deficits).')
