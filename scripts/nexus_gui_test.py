"""Native Tk workflow against the bundled engine, including layout and mode gating."""
import sys, tempfile, time, unittest, tkinter as tk, hashlib
from pathlib import Path
from unittest.mock import patch
sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from nexus.app import Desktop
class GUI(unittest.TestCase):
    def test_workflow(self):
        root=tk.Tk(); self.addCleanup(root.destroy); app=Desktop(root); root.update()
        def finish(expected):
            end=time.monotonic()+20
            while app.pending and time.monotonic()<end:root.update();time.sleep(.02)
            self.assertFalse(app.pending);self.assertIn(expected,app.status.get());self.assertEqual(str(app.output['state']),'disabled')
        end=time.monotonic()+20
        while app.capability.get().startswith('Checking') and time.monotonic()<end:root.update();time.sleep(.03)
        finish('completed')
        self.assertEqual(app.caps,app.client.cpu_capabilities())
        self.assertEqual(root.title(),'EVA-GALAXY | KEYFORGE 1.0')
        self.assertEqual((app.brand_icon.width(),app.brand_icon.height()),(96,96))
        self.assertEqual([app.tabs.tab(t,'text') for t in app.tabs.tabs()],['Generate','Diagnostics','AXIOM','Settings & help'])
        def check_layout():
            root.update();self.assertGreaterEqual(app.output.winfo_height(),90)
            self.assertLessEqual(app.output.winfo_rooty()+app.output.winfo_height(),root.winfo_rooty()+root.winfo_height())
            self.assertGreater(app.gen_button.winfo_height(),20)
            self.assertLessEqual(app.gen_button.winfo_rooty()+app.gen_button.winfo_height(),app.gen_button.master.winfo_rooty()+app.gen_button.master.winfo_height())
        check_layout();root.geometry('840x740');check_layout();root.geometry('980x780');root.update()
        def generate(p):
            app.ack.set(True)
            with patch('nexus.app.filedialog.asksaveasfilename',return_value=str(p)):app.gen_button.invoke()
        with tempfile.TemporaryDirectory() as d:
            for mode,source in [('standard',None)]+[('cpu','cpu-'+k) for k,v in app.caps.items() if v]:
                app.mode.set(mode);app.refresh_controls()
                if source:app.source.set(source)
                for bits in (256,512,1024):
                    app.bits.set(str(bits));p=Path(d)/(str(source)+'-'+str(bits)+'.bin');generate(p)
                    self.assertTrue(app.pending);self.assertEqual(str(app.gen_button['state']),'disabled');finish('completed')
                    self.assertEqual(p.stat().st_size,bits//8);self.assertFalse(app.ack.get());self.assertNotIn(str(p),app.output.get('1.0','end'))
                    sha=hashlib.sha256(p.read_bytes()).digest();generate(p);finish('rejected or failed');self.assertEqual(hashlib.sha256(p.read_bytes()).digest(),sha)
            app.mode.set('cpu');app.source.set('serial:COM3');app.ack.set(True);bad=Path(d)/'external.bin';app.generate(bad);finish('rejected or failed');self.assertFalse(bad.exists())
            caps=app.caps;app.caps={};app.refresh_controls();self.assertEqual(str(app.gen_button['state']),'disabled');app.caps=caps
            app.mode.set('standard');app.refresh_controls();app.ack.set(False)
            with patch('nexus.app.messagebox.showwarning') as w:app.gen_button.invoke();w.assert_called_once()
            app.ack.set(True)
            with patch('nexus.app.filedialog.asksaveasfilename',return_value=''):app.gen_button.invoke()
            self.assertFalse(app.pending)
        app.tabs.select(1);app.simulate();finish('completed');app.fault.set('copied');app.simulate();finish('rejected or failed')
        app.monitor();finish('completed');app.mfault.set('replay');app.monitor();finish('rejected or failed')
        app.lab_bits.set('1024');app.extract();finish('completed');self.assertIn('128',app.output.get('1.0','end'))
        app.tabs.select(2);app.start(app.client.assess_resources_example,'AXIOM');finish('completed');self.assertIn('201 queries',app.output.get('1.0','end'))
        app.tabs.select(3);app.start(app.client.quantum_diagnostics,'QUANTUM diagnostics');finish('completed');self.assertIn('public_diagnostic_batches',app.output.get('1.0','end'))
        print('GUI: QUANTUM diagnostics, OS and available CPU sizes, overwrite checks, capability gating, cancellation, deferred hardware, AXIOM and layout passed')
if __name__=='__main__':unittest.main(verbosity=2)
