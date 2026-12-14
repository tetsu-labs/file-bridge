"""Import a verified File Bridge source package without rewriting Git history."""
import argparse, hashlib, json, pathlib, shutil, subprocess, tempfile
ROOT = pathlib.Path(__file__).resolve().parent
REMOTE = 'https://github.com/tetsu-labs/file-bridge.git'
def git(where, *args):
    return subprocess.check_output(['git','-C',str(where),*args],text=True).strip()
def digest(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()
def run(remote, apply=False):
    manifest=json.loads((ROOT/'IMPORT-MANIFEST.json').read_text(encoding='utf-8'))
    for name, sha in manifest.items():
        p=ROOT/name
        if not p.is_file() or p.is_symlink() or digest(p)!=sha:
            raise RuntimeError('Manifest mismatch: '+name)
    with tempfile.TemporaryDirectory(prefix='filebridge-import-') as tmp:
        repo=pathlib.Path(tmp)/'repo'
        subprocess.run(['git','clone','-c','core.autocrlf=false','--branch','main','--single-branch',remote,str(repo)],check=True)
        for name in manifest:
            dest=repo/name
            if dest.exists() and digest(dest)!=manifest[name]:
                if name=='README.md':
                    dest=repo/'docs/RC25-FULL-README.md'
                    if dest.exists() and digest(dest)!=manifest[name]:
                        raise RuntimeError('Existing file differs: '+str(dest.relative_to(repo)))
                else:
                    raise RuntimeError('Existing file differs: '+name)
            dest.parent.mkdir(parents=True,exist_ok=True)
            shutil.copyfile(ROOT/name,dest)
            git(repo,'add','--',str(dest.relative_to(repo)))
        print(git(repo,'diff','--cached','--stat'))
        if not git(repo,'diff','--cached','--name-only'):
            print('Already imported.'); return
        if not apply:
            print('Preview only. Use --push to commit and push.'); return
        git(repo,'commit','-m','Import verified RC27 File Bridge source and CI support')
        sha=git(repo,'rev-parse','HEAD')
        git(repo,'push','origin','HEAD:refs/heads/main')
        actual=git(repo,'ls-remote','origin','refs/heads/main').split()[0]
        if actual!=sha: raise RuntimeError('Remote head differs after push; inspect repository.')
        print('Verified remote commit:',sha)
if __name__=='__main__':
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--push',action='store_true')
    args=parser.parse_args()
    run(REMOTE,args.push)
