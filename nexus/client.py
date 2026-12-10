"""NEXUS Python SDK: fixed operations against the bundled native engine.

Trust the entire local installation and Python runtime. Never pass real secrets.
Only allowlisted metadata leaves the subprocess boundary; no raw output on error.
"""
import json
import os
from pathlib import Path
import platform
from .transport import capture, TransportError

VERSION = '0.12.0-experimental'
SIZES = (256, 512, 1024)
FAULTS = ('normal','dead','biased','repeat','short','copied','inverted','failure','timeout')
MONITOR_FAULTS = ('normal','replay','cross-replay','shifted','shifted-inverted','dead','timeout')
LAB = 'TEST ONLY - PUBLIC/UNTRUSTED - ZERO SECRET ENTROPY CREDIT'
BOUND_NAMES = ('collision_defect','confidentiality','integrity_best_standard','integrity_centred_candidate','integrity_loose','integrity_min','leftover_distance')
ROOT = Path(__file__).resolve().parents[1]

class EngineError(RuntimeError):
    pass

def _unique(pairs):
    obj = {}
    for key, value in pairs:
        if key in obj:
            raise ValueError('duplicate key')
        obj[key] = value
    return obj

def _bad_constant(value):
    raise ValueError('invalid JSON constant')

def _reject_float(value):
    import math
    number = float(value)
    if not math.isfinite(number):
        raise ValueError('nonfinite JSON value')
    return number

def _require(condition):
    if not condition:
        raise EngineError('Unexpected engine response; operation not confirmed.')

def _bits(bits):
    if type(bits) is not int or bits not in SIZES:
        raise ValueError('Select 256, 512 or 1024 bits.')
    return str(bits)

class Keyforge:
    def __init__(self):
        system = platform.system()
        if platform.machine().lower() not in ('amd64','x86_64') or system not in ('Linux','Windows'):
            raise EngineError('No bundled engine for this platform.')
        self.engine = ROOT / 'bin' / ('windows-amd64/keyforge.exe' if system == 'Windows' else 'linux-amd64/keyforge')
        self.model = ROOT / 'fixtures' / 'axiom-hypothetical.json'
        self.resource_model = ROOT / 'fixtures' / 'axiom-resource-hypothetical.json'

    def _invoke(self, *args):
        try:
            raw = capture([str(self.engine), *args], cwd=ROOT, timeout=15)
            return json.loads(raw.decode('utf-8', errors='strict'), object_pairs_hook=_unique,
                              parse_constant=_bad_constant, parse_float=_reject_float)
        except (OSError, TransportError, UnicodeError, ValueError, RecursionError):
            raise EngineError('Engine response rejected or timed out; inspect destination before retrying.') from None

    def check(self):
        result = self._invoke('version')
        _require(result == {'version':VERSION,'status':'EXPERIMENTAL ONLY'})
        return VERSION

    def generate_disposable(self, bits, destination, *, acknowledge=False):
        if acknowledge is not True:
            raise ValueError('Explicit disposable-use acknowledgement required.')
        size = _bits(bits)
        path = Path(destination)
        if not path.is_absolute() or '..' in path.parts or path.suffix.lower() != '.bin':
            raise ValueError('Choose an absolute new .bin file in a private local directory.')
        if os.path.lexists(path):
            raise EngineError('Destination already exists; no overwrite.')
        self.check()
        result = self._invoke('generate','--mode','os','--bits',size,'--out',str(path))
        _require(isinstance(result,dict) and type(result.get('bytes')) is int and result.get('quantum_claim') is False and result == {'mode':'os','status':'experimental local OS-generated material','bytes':bits//8,'quantum_claim':False})
        return {'bytes':bits//8,'mode':'OS','experimental':True}

    def cpu_capabilities(self):
        self.check()
        r=self._invoke('cpu-capabilities')
        _require(isinstance(r,dict) and set(r)=={'rdseed','rdrand'} and all(type(v) is bool for v in r.values()))
        return r

    def generate_supplemental(self, bits, destination, source, *, acknowledge=False):
        if acknowledge is not True:
            raise ValueError('Confirm prototype use first.')
        size = _bits(bits)
        path = Path(destination)
        if not path.is_absolute() or '..' in path.parts or path.suffix.lower() != '.bin':
            raise ValueError('Choose an absolute new .bin file in a private local directory.')
        if os.path.lexists(path):
            raise EngineError('Destination already exists; no overwrite.')
        if source not in ('cpu-rdseed','cpu-rdrand'):
            raise ValueError('Select RDSEED or RDRAND. External devices are deferred to 1.2.')
        self.check()
        r=self._invoke('generate','--mode','hybrid-supplemental','--source',source,'--bits',size,'--out',str(path))
        _require(isinstance(r,dict) and type(r.get('bytes')) is int and type(r.get('external_entropy_credit_bits')) is int and r.get('quantum_claim') is False and r=={'mode':'hybrid-supplemental','bytes':bits//8,'external_entropy_credit_bits':0,'quantum_claim':False})
        return {'bytes':bits//8,'mode':'OS + hardware','external_entropy_credit_bits':0}

    def simulate(self, fault='normal'):
        if fault not in FAULTS:
            raise ValueError('Unknown laboratory fault.')
        self.check()
        result = self._invoke('simulate','--fault',fault)
        _require(isinstance(result,dict) and result.get('label') == LAB and result.get('pair_fault') == '')
        health = result.get('health')
        _require(isinstance(health,list) and len(health)==2 and all(isinstance(h,dict) and h.get('label')==LAB and h.get('failures')==[] and type(h.get('secret_entropy_credit_bits')) is int and h.get('secret_entropy_credit_bits')==0 for h in health))
        return {'diagnostic_pass':True,'secret_entropy_credit_bits':0}

    def extract_public(self, bits):
        size = _bits(bits)
        self.check()
        result = self._invoke('extract-test','--bits',size,'--fault','normal')
        _require(isinstance(result,dict) and result.get('label')==LAB)
        vector = result.get('test_vector_hex')
        _require(isinstance(vector,str) and len(vector)==bits//4 and all(c in '0123456789abcdef' for c in vector))
        # Do not expose even the public test vector in NEXUS.
        return {'public_vector_bytes':bits//8,'secret_entropy_credit_bits':0}

    def extract_concatenated_public(self, bits):
        size = _bits(bits)
        self.check()
        r = self._invoke('extract-concat-test','--bits',size)
        expected = {'source_bits':8192,'output_bits':bits,'seed_bits':8192+bits-1,'separate_seed_bits':8192+2*(bits-1),'saved_seed_bits':bits-1,'secret_entropy_credit_bits':0}
        _require(isinstance(r,dict) and r.get('label')==LAB and r.get('generation_authorised') is False and all(type(r.get(k)) is int and r[k]==v for k,v in expected.items()))
        import base64, binascii
        try:
            seed=base64.b64decode(r['public_seed_base64'],validate=True)
            vector=base64.b64decode(r['public_vector_base64'],validate=True)
        except (KeyError,ValueError,TypeError,binascii.Error):
            raise EngineError('Invalid public extraction report.') from None
        _require(len(seed)==(expected['seed_bits']+7)//8 and seed[-1]&1==0 and len(vector)==bits//8)
        return {'public_vector_bytes':bits//8,'seed_bits_saved':bits-1,'secret_entropy_credit_bits':0,'generation_authorised':False}

    def monitor(self, rounds=8, fault='normal'):
        if type(rounds) is not int or not 1<=rounds<=64 or fault not in MONITOR_FAULTS:
            raise ValueError('Invalid monitor configuration.')
        self.check()
        result = self._invoke('monitor','--rounds',str(rounds),'--fault',fault)
        _require(isinstance(result,list) and len(result)==rounds and all(isinstance(r,dict) and r.get('label')==LAB and type(r.get('sequence')) is int and r.get('sequence')==i and r.get('status')=='diagnostic pass' and type(r.get('secret_entropy_credit_bits')) is int and r.get('secret_entropy_credit_bits')==0 for i,r in enumerate(result,1)))
        return {'diagnostic_batches':rounds,'secret_entropy_credit_bits':0}

    def quantum_diagnostics(self, rounds=8, fault='normal'):
        if type(rounds) is not int or not 2 <= rounds <= 64 or fault not in ('normal','dead','copied','replay','cross-replay','shifted','short','oversize','bad-frame','trailing','hang','failure'):
            raise ValueError('Invalid public fixture configuration.')
        self.check()
        r=self._invoke('quantum-test','--rounds',str(rounds),'--fault',fault)
        _require(isinstance(r,dict) and r.get('schema')=='keyforge-quantum-diagnostics-v1' and r.get('label')==LAB and r.get('provenance')=='synthetic-fixture' and r.get('status')=='diagnostic pass only' and type(r.get('requested_batches')) is int and r.get('requested_batches')==rounds and type(r.get('diagnostic_batches')) is int and r.get('diagnostic_batches')==rounds and type(r.get('secret_entropy_credit_bits')) is int and r['secret_entropy_credit_bits']==0 and r.get('generation_authorised') is False)
        return {'public_diagnostic_batches':rounds,'secret_entropy_credit_bits':0,'generation_authorised':False}

    def assess_example(self):
        self.check()
        result = self._invoke('assess','--model',str(self.model))
        return self._assessment_metadata(result)

    def assess_resources_example(self):
        self.check()
        r=self._invoke('assess-resources','--model',str(self.resource_model))
        _require(isinstance(r,dict) and r.get('schema')=='keyforge-axiom-resource-model-v3' and r.get('generation_authorised') is False and type(r.get('secret_entropy_credit_bits')) is int and r['secret_entropy_credit_bits']==0 and type(r.get('minimum_purification_qubits')) is int and r['minimum_purification_qubits']==16 and type(r.get('minimum_double_run_queries')) is int and r['minimum_double_run_queries']==201)
        out=self._assessment_metadata(r.get('assessment'))
        out.update(minimum_purification_qubits=16,minimum_double_run_queries=201,resource_status='hypothetical-unverified')
        return out

    @staticmethod
    def _assessment_metadata(result):
        _require(isinstance(result,dict) and result.get('schema')=='keyforge-axiom-model-v2' and result.get('generation_authorised') is False and type(result.get('secret_entropy_credit_bits')) is int and result['secret_entropy_credit_bits']==0)
        bounds=result.get('bounds')
        _require(isinstance(bounds,dict) and set(bounds)==set(BOUND_NAMES))
        metrics=result.get('metrics')
        _require(isinstance(metrics,dict) and set(metrics)==set(BOUND_NAMES))
        metric_names={'collision_defect':'conditional_collision_defect_upper','confidentiality':'real_vs_ideal_confidentiality_advantage_upper','leftover_distance':'trace_distance_to_uniform_upper'}
        output={}
        labels={}
        for name in BOUND_NAMES:
            b=bounds[name]
            _require(isinstance(b,dict) and type(b.get('exact_zero')) is bool and type(b.get('log2_upper_ticks')) is int and -4194304<=b['log2_upper_ticks']<=(1024*256 if name=='collision_defect' else 0) and type(b.get('ticks_per_bit')) is int and b.get('ticks_per_bit')==256)
            m=metrics[name]
            expected=metric_names.get(name,'forgery_success_probability_upper')
            _require(isinstance(m,dict) and m.get('metric')==expected and isinstance(m.get('game'),str) and isinstance(m.get('reference'),str))
            labels[name]=expected
            output[name]=None if b['exact_zero'] else b['log2_upper_ticks']/256
        return {'log2_upper_bounds':output,'metrics':labels,'generation_authorised':False,'secret_entropy_credit_bits':0}
