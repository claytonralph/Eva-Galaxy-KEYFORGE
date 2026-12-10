import hashlib, os, tempfile, unittest
from pathlib import Path
from verify_release import verify

class ManifestTests(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory(); self.addCleanup(self.tmp.cleanup)
        self.root=Path(self.tmp.name); self.p=self.root/'file';self.p.write_bytes(b'public')
        self.m=self.root/'SHA256SUMS.txt';self.line=hashlib.sha256(b'public').hexdigest()+'  file\n';self.m.write_text(self.line)
    def test_valid(self):self.assertEqual(verify(self.root),1)
    def test_changed(self):
        self.p.write_bytes(b'other');self.assertRaises(ValueError,verify,self.root)
    def test_extra(self):
        (self.root/'extra').touch();self.assertRaises(ValueError,verify,self.root)
    def test_missing(self):
        self.p.unlink();self.assertRaises(ValueError,verify,self.root)
    def test_duplicate(self):
        self.m.write_text(self.line*2);self.assertRaises(ValueError,verify,self.root)
    def test_noncanonical(self):
        for name in ('./file','../file','/file','x\\file','x:file'):
            self.m.write_text(self.line.replace('  file','  '+name));self.assertRaises(ValueError,verify,self.root)
    def test_file_symlink(self):
        target=self.root/'target';self.p.rename(target);self.p.symlink_to(target);self.assertRaises(ValueError,verify,self.root)
    def test_dir_symlink(self):
        (self.root/'link').symlink_to(self.root,target_is_directory=True);self.assertRaises(ValueError,verify,self.root)
    def test_fifo(self):
        if not hasattr(os,'mkfifo'):self.skipTest('POSIX only')
        os.mkfifo(self.root/'fifo');self.assertRaises(ValueError,verify,self.root)
    def test_manifest_symlink(self):
        target=self.root/'other';self.m.rename(target);self.m.symlink_to(target);self.assertRaises(ValueError,verify,self.root)
    def test_empty_manifest(self):
        self.p.unlink(); self.m.write_text(''); self.assertRaises(ValueError,verify,self.root)
    def test_symlink_root(self):
        with tempfile.TemporaryDirectory() as parent:
            link=Path(parent)/'link'; link.symlink_to(self.root,target_is_directory=True)
            self.assertRaises(ValueError,verify,link)
    def test_control_path(self):
        self.m.write_text(self.line.replace('  file','  file\t')); self.assertRaises(ValueError,verify,self.root)
if __name__=='__main__':unittest.main(verbosity=2)
