"""Fail-closed local pre-release security gate. Python 3 standard library only."""
import pathlib, re, subprocess, sys
ROOT = pathlib.Path(__file__).resolve().parent
MIN_GO = (1, 27, 5)  # official security baseline checked 2026-12-13; review before each release

def version_ok(s):
    m = re.fullmatch(r'go(\d+)\.(\d+)\.(\d+)', s)
    return bool(m and tuple(map(int, m.groups())) >= MIN_GO)

def run(args):
    return subprocess.check_output(args, cwd=ROOT, text=True, stderr=subprocess.STDOUT)

def main():
    exe = pathlib.Path(sys.argv[1]).resolve() if len(sys.argv)>1 else ROOT.parent/'iPhoneFileBridge.exe'
    try:
        installed = run(['go','env','GOVERSION']).strip()
        built = run(['go','version','-m',str(exe)]).splitlines()[0].split()[-1]
        print('Toolchain:', installed, 'Binary:', built, flush=True)
        if not version_ok(installed) or not version_ok(built) or installed != built:
            raise RuntimeError('Unsupported/old or mismatched Go toolchain; rebuild using current supported patched Go.')
        run(['go','test','-count=1','./...'])
        run(['go','vet','./...'])
        print(run(['govulncheck','./...']))
        print(run(['govulncheck','-mode=binary',str(exe)]))
    except (OSError, subprocess.CalledProcessError, RuntimeError, IndexError) as e:
        print('BLOCKED:', e, getattr(e,'output',''), file=sys.stderr)
        return 1
    print('Automated gate passed; manual runtime, license and release checks remain mandatory.')
    return 0

if __name__ == '__main__':
    sys.exit(main())
