import os, sys, tempfile, unittest, stat, subprocess
from pathlib import Path
from unittest.mock import patch
sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from nexus.client import Keyforge, EngineError, LAB, VERSION
from nexus.transport import TransportError

class ClientTests(unittest.TestCase):
    def setUp(self):self.k=Keyforge()
    def test_version(self):self.assertEqual(self.k.check(),VERSION)
    def test_cpu_generation(self):
        caps=self.k.cpu_capabilities();self.assertEqual(set(caps),{'rdseed','rdrand'})
        with tempfile.TemporaryDirectory() as d:
            for name,available in caps.items():
                for bits in (256,512,1024):
                    p=Path(d)/f'{name}-{bits}.bin'
                    if available:
                        self.assertEqual(self.k.generate_supplemental(bits,p,'cpu-'+name,acknowledge=True)['bytes'],bits//8)
                        self.assertEqual(p.stat().st_size,bits//8)
                    else:
                        with self.assertRaises(EngineError):self.k.generate_supplemental(bits,p,'cpu-'+name,acknowledge=True)
                        self.assertFalse(p.exists())
    def test_cpu_capability_validation(self):
        for bad in ({'rdseed':1,'rdrand':True},{'rdseed':True},{'rdseed':True,'rdrand':True,'extra':False}):
            with patch.object(self.k,'check',return_value=VERSION),patch.object(self.k,'_invoke',return_value=bad):
                with self.assertRaises(EngineError):self.k.cpu_capabilities()
    def test_outputs(self):
        with tempfile.TemporaryDirectory() as d:
            for bits in (256,512,1024):
                with self.subTest(bits=bits):
                    p=Path(d)/f'{bits}.bin'; r=self.k.generate_disposable(bits,p,acknowledge=True)
                    self.assertEqual(p.stat().st_size,bits//8);self.assertEqual(r,{'bytes':bits//8,'mode':'OS','experimental':True})
                    if os.name=='posix':self.assertEqual(stat.S_IMODE(p.stat().st_mode),0o600)
                    with self.assertRaises(EngineError):self.k.generate_disposable(bits,p,acknowledge=True)
    def test_ack_and_sizes(self):
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)/'new.bin'
            for b,a in [(256,False),(128,True),('256',True),(True,True),(512,1)]:
                with self.subTest(b=b,a=a):
                    with self.assertRaises(ValueError):self.k.generate_disposable(b,p,acknowledge=a)
            self.assertFalse(p.exists())
    def test_paths(self):
        for p in ['relative.bin','/tmp/../other.bin','/tmp/file.txt']:
            with self.subTest(p=p):
                with self.assertRaises(ValueError):self.k.generate_disposable(256,p,acknowledge=True)
    def test_symlink(self):
        if os.name!='posix':self.skipTest('POSIX only')
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)/'link.bin';p.symlink_to(Path(d)/'missing')
            with self.assertRaises(EngineError):self.k.generate_disposable(256,p,acknowledge=True)
    def test_simulation(self):
        self.assertEqual(self.k.simulate(),{'diagnostic_pass':True,'secret_entropy_credit_bits':0})
        for f in ('dead','biased','repeat','short','copied','inverted','failure','timeout'):
            with self.subTest(f=f):
                with self.assertRaises(EngineError):self.k.simulate(f)
    def test_extract(self):
        for b in (256,512,1024):self.assertEqual(self.k.extract_public(b),{'public_vector_bytes':b//8,'secret_entropy_credit_bits':0})
    def test_monitor(self):
        self.assertEqual(self.k.monitor(64)['diagnostic_batches'],64)
        for f in ('replay','cross-replay','shifted','shifted-inverted','dead','timeout'):
            with self.subTest(f=f):
                with self.assertRaises(EngineError):self.k.monitor(8,f)
        for n in (0,65,True):
            with self.assertRaises(ValueError):self.k.monitor(n)
    def test_quantum(self):
        self.assertEqual(self.k.quantum_diagnostics(2),{'public_diagnostic_batches':2,'secret_entropy_credit_bits':0,'generation_authorised':False})
        for fault in ('dead','copied','replay','short','oversize','hang'):
            with self.assertRaises(EngineError): self.k.quantum_diagnostics(2,fault)
    def test_quantum_forged_authorisation(self):
        report={'schema':'keyforge-quantum-diagnostics-v1','label':LAB,'provenance':'synthetic-fixture','status':'diagnostic pass only','requested_batches':2,'diagnostic_batches':2,'secret_entropy_credit_bits':0,'generation_authorised':True}
        with patch.object(self.k,'check',return_value=VERSION),patch.object(self.k,'_invoke',return_value=report):
            with self.assertRaises(EngineError): self.k.quantum_diagnostics(2)
    def test_assess(self):
        r=self.k.assess_example();self.assertEqual(len(r['log2_upper_bounds']),7);self.assertIs(r['generation_authorised'],False);self.assertEqual(r['secret_entropy_credit_bits'],0)
    def test_concatenated(self):
        for b in (256,512,1024):
            self.assertEqual(self.k.extract_concatenated_public(b),{'public_vector_bytes':b//8,'seed_bits_saved':b-1,'secret_entropy_credit_bits':0,'generation_authorised':False})
    def test_resource_assessment(self):
        r=self.k.assess_resources_example();self.assertEqual(r['minimum_purification_qubits'],16);self.assertEqual(r['minimum_double_run_queries'],201);self.assertEqual(r['log2_upper_bounds'],self.k.assess_example()['log2_upper_bounds']);self.assertIs(r['generation_authorised'],False)
    def test_resource_authority_rejection(self):
        with patch.object(self.k,'check',return_value=VERSION),patch.object(self.k,'_invoke',return_value={'schema':'keyforge-axiom-resource-model-v3','generation_authorised':True,'secret_entropy_credit_bits':0}):
            with self.assertRaises(EngineError):self.k.assess_resources_example()
            with self.assertRaises(EngineError):self.k.extract_concatenated_public(256)
    def test_bad_engine_response(self):
        for output in (b'{"version":"x"}',b'{"a":1,"a":2}',b'NaN',b'not-json',b'1e9999',b'['*2000+b']'*2000,b'\xff'):
            with self.subTest(size=len(output)):
                with patch('nexus.client.capture',return_value=output):
                    with self.assertRaises(EngineError):self.k.check()
    def test_no_error_leak(self):
        with patch('nexus.client.capture',side_effect=TransportError('RAW-SENTINEL')):
            with self.assertRaises(EngineError) as ctx:self.k.check()
            self.assertNotIn('RAW-SENTINEL',str(ctx.exception))
    def test_timeout(self):
        with patch('nexus.client.capture',side_effect=TransportError('RAW-SENTINEL')):
            with self.assertRaises(EngineError) as ctx:self.k.check()
            self.assertNotIn('RAW-SENTINEL',str(ctx.exception))
    def test_no_hybrid_api(self):self.assertFalse(hasattr(self.k,'generate_hybrid'))
    def test_forged_authorisation(self):
        with patch.object(self.k,'check',return_value=VERSION),patch.object(self.k,'_invoke',return_value={'schema':'keyforge-axiom-model-v1','generation_authorised':True,'secret_entropy_credit_bits':0}):
            with self.assertRaises(EngineError):self.k.assess_example()

if __name__=='__main__':unittest.main(verbosity=2)
