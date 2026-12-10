"""Actual subprocess boundary tests; all payloads are public fixtures."""
import sys, time, unittest, tempfile
from pathlib import Path
from unittest.mock import patch
sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from eva_genesis_keyforge.nexus.transport import capture, TransportError, MAX_STDOUT
from eva_genesis_keyforge.nexus.client import Keyforge, EngineError, VERSION, LAB

class TransportTests(unittest.TestCase):
    def run_child(self, code, timeout=2):
        return capture([sys.executable,'-c',code],cwd=Path.cwd(),timeout=timeout)
    def test_exact_cap(self):
        self.assertEqual(len(self.run_child(f'import sys; sys.stdout.buffer.write(b"a"*{MAX_STDOUT})')),MAX_STDOUT)
    def test_one_over(self):
        with self.assertRaises(TransportError):
            self.run_child(f'import sys; sys.stdout.buffer.write(b"a"*{MAX_STDOUT+1})')
    def test_stdout_flood(self):
        t=time.monotonic()
        with self.assertRaises(TransportError):
            self.run_child('import os;\nwhile True: os.write(1,b"x"*4096)')
        self.assertLess(time.monotonic()-t,2)
    def test_stderr_flood(self):
        with self.assertRaises(TransportError):
            self.run_child('import os;\nwhile True: os.write(2,b"x"*4096)')
    def test_stderr_single_byte(self):
        with self.assertRaises(TransportError): self.run_child('import os; os.write(2,b"x")')
    def test_timeout(self):
        t=time.monotonic()
        with self.assertRaises(TransportError): self.run_child('import time; time.sleep(30)',0.2)
        self.assertLess(time.monotonic()-t,1.5)
    def test_nonzero(self):
        with self.assertRaises(TransportError): self.run_child('raise SystemExit(4)')
    def test_small_response(self):
        self.assertEqual(self.run_child('import sys; sys.stdout.buffer.write(b"fixture\\n")'),b'fixture\n')
        import os
        self.assertEqual(self.run_child('print("fixture")'),b'fixture'+os.linesep.encode('ascii'))
    def test_type_confusion_generation(self):
        k=Keyforge()
        with tempfile.TemporaryDirectory() as d:
            with patch.object(k,'check',return_value=VERSION),patch.object(k,'_invoke',return_value={'mode':'os','status':'experimental local OS-generated material','bytes':32.0,'quantum_claim':0}):
                with self.assertRaises(EngineError):k.generate_disposable(256,Path(d)/'test.bin',acknowledge=True)
    def test_type_confusion_monitor(self):
        k=Keyforge()
        with patch.object(k,'check',return_value=VERSION),patch.object(k,'_invoke',return_value=[{'label':LAB,'sequence':True,'status':'diagnostic pass','secret_entropy_credit_bits':False}]):
            with self.assertRaises(EngineError):k.monitor(1)

if __name__=='__main__':unittest.main(verbosity=2)
