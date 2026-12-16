import pathlib, tempfile, subprocess, unittest, json, os
from import_github import run, ROOT, digest
class ImportTest(unittest.TestCase):
    def test_import_history_and_retry(self):
        with tempfile.TemporaryDirectory() as td:
            p=pathlib.Path(td); remote=p/'remote.git'; seed=p/'seed'
            env=dict(os.environ,GIT_AUTHOR_NAME='Test',GIT_AUTHOR_EMAIL='test@example.invalid',GIT_COMMITTER_NAME='Test',GIT_COMMITTER_EMAIL='test@example.invalid')
            from unittest.mock import patch
            with patch.dict(os.environ,env):
                subprocess.run(['git','init','--bare','--initial-branch=main',str(remote)],check=True)
                subprocess.run(['git','clone',str(remote),str(seed)],check=True)
                (seed/'README.md').write_text('Existing README\n'); (seed/'history.txt').write_text('Keep me\n')
                subprocess.run(['git','-C',str(seed),'add','.'],check=True)
                subprocess.run(['git','-C',str(seed),'commit','-m','initial'],check=True)
                subprocess.run(['git','-C',str(seed),'push','origin','main'],check=True)
                def head(): return subprocess.check_output(['git','--git-dir',str(remote),'rev-parse','main'],text=True).strip()
                original=head(); run(str(remote)); self.assertEqual(head(),original)
                run(str(remote),True); imported=head(); self.assertNotEqual(imported,original)
                run(str(remote),True); self.assertEqual(head(),imported)
                def show(name): return subprocess.check_output(['git','--git-dir',str(remote),'show','main:'+name])
                self.assertEqual(show('history.txt'),b'Keep me\n'); self.assertEqual(show('README.md'),b'Existing README\n')
                for name in json.loads((ROOT/'IMPORT-MANIFEST.json').read_text()):
                    target='docs/RC25-FULL-README.md' if name=='README.md' else name
                    self.assertEqual(show(target),(ROOT/name).read_bytes(),name)
if __name__=='__main__': unittest.main()
