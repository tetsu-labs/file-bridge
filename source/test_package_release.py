import pathlib,tempfile,unittest,zipfile
from unittest.mock import patch
from package_release import *
class PackageTests(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory(); self.addCleanup(self.tmp.cleanup); self.root=pathlib.Path(self.tmp.name)/'candidate'; self.root.mkdir(); self.out=self.root.parent/'release.zip'
        for n in REQUIRED:
            p=self.root/n; p.parent.mkdir(exist_ok=True,parents=True); p.write_bytes(b'MZfixture' if n.endswith('.exe') else b'fixture')
        (self.root/'SHA256SUMS.txt').write_text(sha(b'MZfixture')+'  iPhoneFileBridge.exe\n')
        self.a={'files':manifest(snapshot(self.root)),'version':'v1.0.0','commit':'a'*40,'reviewer':'TEST ONLY','checks':{k:{'status':'pass','evidence':'synthetic fixture'} for k in CHECKS}}
    def test_pending(self):
        self.a['checks']['soak_72h']['status']='pending'
        with self.assertRaises(ValueError): build(self.root,self.a,self.out)
        self.assertFalse(self.out.exists())
    def test_tamper(self):
        (self.root/'Install.ps1').write_text('changed')
        with self.assertRaises(ValueError): build(self.root,self.a,self.out)
    def test_extra(self):
        (self.root/'secret.txt').write_text('private')
        with self.assertRaises(ValueError): snapshot(self.root)
    def test_vendored_license_names(self):
        for kind in ('LICENSE', 'COPYING', 'NOTICE', 'PATENTS'):
            name = 'licenses/Go-golang.org-x-crypto-' + kind + '.txt'
            (self.root / name).write_text('notice fixture')
            self.assertIn(name, snapshot(self.root))
        (self.root / 'licenses/Go-golang.org-x-crypto-secret.txt').write_text('private')
        with self.assertRaises(ValueError): snapshot(self.root)
    def test_importer_excluded(self):
        (self.root / 'Import-GitHub.cmd').write_text('development only')
        with self.assertRaises(ValueError): snapshot(self.root)
    def test_missing(self):
        (self.root/'README.md').unlink()
        with self.assertRaises(ValueError): snapshot(self.root)
    def test_bad_hash(self):
        (self.root/'iPhoneFileBridge.exe').write_bytes(b'MZchanged')
        with self.assertRaises(ValueError): snapshot(self.root)
    def test_symlink(self):
        (self.root/'extra').symlink_to(self.root/'README.md')
        with self.assertRaises(ValueError): snapshot(self.root)
    @patch('package_release.subprocess.check_output',return_value='fixture: go1.23.2\n\tbuild\tGOOS=windows\n\tbuild\tGOARCH=amd64\n')
    def test_old_go(self,_):
        with self.assertRaises(ValueError): build(self.root,self.a,self.out)
        self.assertFalse(self.out.exists())
    @patch('package_release.subprocess.check_output',return_value='fixture: go1.27.5\n\tbuild\tGOOS=windows\n\tbuild\tGOARCH=amd64\n')
    def test_success_and_no_overwrite(self,_):
        h=build(self.root,self.a,self.out); self.assertEqual(h,sha(self.out.read_bytes()))
        with zipfile.ZipFile(self.out) as z: self.assertIsNone(z.testzip()); self.assertIn('RELEASE-APPROVAL.json',z.namelist())
        with self.assertRaises(FileExistsError): build(self.root,self.a,self.out)
    @patch('package_release.subprocess.check_output',return_value='fixture: go1.27.5\n\tbuild\tGOOS=windows\n\tbuild\tGOARCH=amd64\n')
    def test_reproducible_zip(self,_):
        other=self.out.with_name('second.zip')
        self.assertEqual(build(self.root,self.a,self.out),build(self.root,self.a,other))
        self.assertEqual(self.out.read_bytes(),other.read_bytes())
        with zipfile.ZipFile(self.out) as z:
            self.assertEqual(z.namelist(), sorted(z.namelist()))
            self.assertTrue(all(i.date_time==(1980,1,1,0,0,0) for i in z.infolist()))
    @patch('package_release.subprocess.check_output',return_value='fixture: go1.27.5\n\tbuild\tGOOS=windows\n\tbuild\tGOARCH=amd64\n')
    def test_failed_verification_removes_output(self,_):
        with patch.object(zipfile.ZipFile,'testzip',side_effect=OSError('verification failed')):
            with self.assertRaises(OSError): build(self.root,self.a,self.out)
        self.assertFalse(self.out.exists())
    @patch('package_release.subprocess.check_output',return_value='fixture: go1.27.5\n\tbuild\tGOOS=windows\n\tbuild\tGOARCH=amd64\n')
    def test_existing_output_retained(self,_):
        self.out.write_bytes(b'keep')
        with self.assertRaises(FileExistsError): build(self.root,self.a,self.out)
        self.assertEqual(self.out.read_bytes(),b'keep')
if __name__=='__main__': unittest.main()
