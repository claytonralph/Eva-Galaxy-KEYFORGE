"""Reproduce NEMESIS E7/E6/E9b against v2; public hypothetical models only."""
from pathlib import Path
from fractions import Fraction as F
import json, tempfile, subprocess, os
root=Path(__file__).resolve().parents[1]
exe=root/('bin/windows-amd64/keyforge.exe' if os.name=='nt' else 'bin/linux-amd64/keyforge')
base=json.loads((root/'fixtures/axiom-hypothetical.json').read_text())
with tempfile.TemporaryDirectory() as td:
 p=Path(td)/'model.json'
 def assess(obj, success=True):
  p.write_text(json.dumps(obj)); r=subprocess.run([exe,'assess','--model',p],capture_output=True,timeout=10)
  assert (r.returncode==0)==success
  if not success: assert not r.stdout; return None
  result=json.loads(r.stdout); assert result['generation_authorised'] is False and result['secret_entropy_credit_bits']==0
  return result
 def value(b): return 0 if b['exact_zero'] else 2**(b['log2_upper_ticks']/256)
 # Manuscript biased-bit example, as independently reproduced by NEMESIS.
 a=F(1,2); prob=F(1,2); ordinary=abs(prob*a+(1-prob)*(-a*prob/(1-prob))); double=a*a*prob/(1-prob)
 assert ordinary==0 and double==F(1,4)
 shared=dict(base,reference_scope='same-classical-exact',integrity_reference=base['extraction_reference'])
 e7=dict(shared,h2='255',hmin='255',delta2='1',delta_min='1',log_ideal_attacker='-inf',log_ideal_double_run='-2',log_ideal_integrity='-128',log_bad_event='-inf')
 r=assess(e7); observed=value(r['bounds']['confidentiality']); assert observed>=float(a) and observed<0.72
 print(f'E7 ordinary ideal={ordinary}, double-run={double}, real advantage={a}; v2 conditional upper={observed:.9f}')
 old=dict(e7,schema='keyforge-axiom-model-v1',log_epsilon='-inf'); assess(old,False)
 missing=dict(e7); missing.pop('log_ideal_double_run'); assess(missing,False)
 r=assess(dict(e7,log_ideal_double_run='-inf')); assert r['bounds']['confidentiality']['exact_zero'] and not r['bounds']['integrity_min']['exact_zero']
 assert set(r['exact_zero_hypotheses'])=={'log_ideal_attacker','log_ideal_double_run','log_bad_event'}
 print('E7 v1 and missing double-run rejected; conditional zero explicitly lists all zero hypotheses; integrity remains independent')
 r=assess(dict(base,h2='264',hmin='264',delta2='0',delta_min='0',log_ideal_attacker='-128',log_ideal_double_run='-128',log_ideal_integrity='-128',log_bad_event='-inf'))
 assert r['metrics']['confidentiality']['metric']!=r['metrics']['leftover_distance']['metric']
 print('E6 distinct metrics:',r['metrics']['confidentiality']['metric'],r['metrics']['leftover_distance']['metric'])
 assess(dict(shared,h2='0',hmin='0',delta2='0',delta_min='0'),False)
 assess(dict(shared,h2='0',hmin='0',delta2='256',delta_min='256'))
 assess(dict(base,h2='0',hmin='0',delta2='0',delta_min='0',integrity_reference=base['extraction_reference']),False)
 r=assess(dict(base,h2='0',hmin='0',delta2='0',delta_min='0'))
 assert r['metrics']['confidentiality']['reference']!=r['metrics']['integrity_min']['reference']
 print('E9b inconsistent exact shared model rejected; distinct hypothetical model explicitly separated; no evidence or generation authority')
 print('PASS: 9 NEMESIS v2 CLI invocations')
