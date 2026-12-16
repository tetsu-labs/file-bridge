"""Package a reviewed CI candidate, never publish it. Standard library only.
Approval is a human attestation, not a signature or independent test verification.
"""
import argparse, hashlib, json, pathlib, re, subprocess, tempfile, zipfile, sys
REQUIRED = {'iPhoneFileBridge.exe','README.md','Install.cmd','Install.ps1','Uninstall.cmd','Tray.ps1','Start-Tray.cmd','SHA256SUMS.txt','BUILD-INFO.txt','NOT-RELEASED.txt','licenses/Go-LICENSE.txt','licenses/Go-PATENTS.txt','licenses/GO-WINDOWS-PACKAGES.txt'}
OPTIONAL = {'LocalSend-Discover.cmd','LocalSend-Receive.cmd','LocalSend-Send.cmd','INSTALL-RC27.md'}
CHECKS = ('ci_security','windows_install_update_uninstall','iphone_safari_transfer','large_transfer','soak_72h','disk_full','license_provenance','known_limits_review','build_reproducibility')
def sha(data): return hashlib.sha256(data).hexdigest()
def snapshot(root):
    files = {}
    for p in root.rglob('*'):
        if p.is_symlink(): raise ValueError('Symlink refused: '+str(p))
        if p.is_dir(): continue
        n = p.relative_to(root).as_posix()
        if not p.is_file() or not (n in REQUIRED | OPTIONAL or re.fullmatch(r'licenses/Go-[A-Za-z0-9][A-Za-z0-9.-]*-(?:LICENSE|COPYING|NOTICE|PATENTS)\.txt',n)):
            raise ValueError('Unexpected candidate file: '+n)
        files[n] = p.read_bytes()
    if REQUIRED - files.keys(): raise ValueError('Missing: '+', '.join(sorted(REQUIRED-files.keys())))
    if any(not files[n] for n in REQUIRED): raise ValueError('Empty required file')
    if not files['iPhoneFileBridge.exe'].startswith(b'MZ'): raise ValueError('Not a PE executable')
    expected = sha(files['iPhoneFileBridge.exe'])+'  iPhoneFileBridge.exe'
    if files['SHA256SUMS.txt'].decode().strip().lower() != expected.lower(): raise ValueError('EXE checksum mismatch')
    return files

def manifest(files): return {n:sha(b) for n,b in sorted(files.items())}
def verify_approval(files, approval):
    if approval.get('files') != manifest(files): raise ValueError('Approval does not match candidate bytes')
    if approval.get('checks',{}).keys() != set(CHECKS): raise ValueError('Approval checks missing or unexpected')
    for key in CHECKS:
        item=approval['checks'][key]
        if item.get('status')!='pass' or not isinstance(item.get('evidence'),str) or not item['evidence'].strip(): raise ValueError('Unapproved: '+key)
    if not isinstance(approval.get('reviewer'),str) or not approval['reviewer'].strip(): raise ValueError('Reviewer missing')
    if not re.fullmatch(r'[0-9a-f]{40}',approval.get('commit','')): raise ValueError('Commit missing or invalid')
    if not re.fullmatch(r'v\d+\.\d+\.\d+',approval.get('version','')): raise ValueError('Version invalid')

def build(root, approval, output):
    files=snapshot(root); verify_approval(files,approval)
    # Verify the actual immutable snapshot, not merely the supplied build-info text.
    from release_gate import version_ok
    with tempfile.TemporaryDirectory() as td:
        exe=pathlib.Path(td)/'iPhoneFileBridge.exe'; exe.write_bytes(files['iPhoneFileBridge.exe'])
        info=subprocess.check_output(['go','version','-m',str(exe)],text=True)
        if not version_ok(info.splitlines()[0].split()[-1]) or not re.search(r'(?m)^\s*build\s+GOOS=windows\s*$',info) or not re.search(r'(?m)^\s*build\s+GOARCH=amd64\s*$',info): raise ValueError('Unsupported Go or target')
    # Keep original CI warning in provenance; do not silently rewrite it.
    files['RELEASE-APPROVAL.json']=(json.dumps(approval,indent=2,ensure_ascii=False)+'\n').encode()
    files['RELEASE-SHA256.json']=(json.dumps(manifest(files),indent=2)+'\n').encode()
    # Fixed ZIP metadata makes repeated packaging of the same approved
    # snapshot reproducible with the same Python/zlib toolchain.
    with output.open('xb') as f:
        try:
            with zipfile.ZipFile(f,'w',zipfile.ZIP_DEFLATED) as z:
                for n,b in sorted(files.items()):
                    entry = zipfile.ZipInfo(n, (1980, 1, 1, 0, 0, 0))
                    entry.create_system = 3
                    entry.external_attr = 0o100644 << 16
                    z.writestr(entry, b, compress_type=zipfile.ZIP_DEFLATED, compresslevel=9)
            f.flush()
        except BaseException:
            f.close()
            output.unlink()
            raise
    try:
        with zipfile.ZipFile(output) as z:
            if z.namelist() != sorted(files) or z.testzip() or any(z.read(n)!=b for n,b in files.items()):
                raise ValueError('ZIP integrity error')
        return sha(output.read_bytes())
    except BaseException:
        output.unlink()
        raise

def main():
    p=argparse.ArgumentParser(description=__doc__); p.add_argument('candidate',type=pathlib.Path); p.add_argument('--approval',type=pathlib.Path); p.add_argument('--output',type=pathlib.Path); args=p.parse_args()
    try:
        if args.approval is None:
            print(json.dumps({'version':'v1.0.0','commit':'','reviewer':'','files':manifest(snapshot(args.candidate)),'checks':{k:{'status':'pending','evidence':''} for k in CHECKS}},indent=2)); return 0
        if not args.output: raise ValueError('--output required')
        print('ZIP SHA-256:',build(args.candidate,json.loads(args.approval.read_text(encoding='utf-8')),args.output)); return 0
    except (ValueError,OSError,KeyError,TypeError,AttributeError,subprocess.CalledProcessError) as e:
        print('BLOCKED:',e,file=sys.stderr); return 1
if __name__=='__main__': sys.exit(main())
