# RC32 — read-only share policy and boundary regression coverage

## Confirmed defect and change

A localhost administrator could select a registered read-only share through its containing local drive and bypass the share selector's write restriction. Before the fix, local mkdir and move requests returned HTTP 200 and changed the synthetic read-only fixture. This is an inconsistency in the application's read-only policy for PC administrators, not a demonstrated remote privilege escalation.

Apply the registered share policy after resolving any writable local location. Reject writes whose resolved path is inside a read-only share, including selection through a local drive. Existing canonical path checks and configuration protection stay in place. Reads and copying from a read-only share to a writable destination remain supported. No user data migration and no automatic deletion/recovery.

## Review and tests

Reviewed dispatch/guard/login, session expiry and role gates, administrator endpoints, shared/local filesystem selection and resolve, read-only share mutations, and existing root protection. Added three top-level tests with 31 subcases covering four write-policy routes; expired/pending/missing/unknown roles; local/LAN cookie separation; Host, Origin, cross-site fetch and CSRF marker checks; read access; traversal, internal names, Windows reserved filename spellings and a real Linux symlink fixture. Positive copying-out verifies destination bytes and retention of the original. These are bounded regressions, not proof that all vulnerabilities are absent.

Validation on Linux amd64, official checksum-verified Go 1.27.5, Node 24.22.3, Python 3.12.14:

- Baseline `IFB_SMALL_FS=/dev/shm go test -count=1 -race ./...`: PASS before modifications.
- Regression before fix: local mkdir and move bypass reproduced with temporary synthetic files.
- Final `IFB_SMALL_FS=/dev/shm go test -count=1 -race ./...`: PASS (3.998s package duration).
- `go vet ./...`: PASS.
- All ten existing `test*.js`: PASS.
- `python -B -m unittest test_release_gate.py test_package_release.py`: 9 tests PASS.
- Linux build and `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build`: PASS; outputs outside checkout.
- Existing real HTTP integration runner: PASS, including auth/CSRF, uploads/downloads, duplicate-name handling, file operations, path rejection and archive content checks.
- `git diff --check`: PASS.

The branch also contains the earlier integration-runner localhost authentication correction and setup results from PR #1.

## Remaining limits

No Windows or iPhone runtime checks. Windows reparse points, short-name/case aliases and native filesystem behavior still require Windows acceptance; testing portable filename rejection on Linux is not evidence of Windows runtime protection. No physical power loss, 10 GiB/72h runs or full independent security audit. Source govulncheck remains blocked by the current environment's network policy for vuln.go.dev; binary scan and release gate are pending that prerequisite. The environment draft already proposes the required domain; no security gate is weakened and no public release is performed. RC33–35 work remains outside this change.
