# Cloud development setup validation

Source: rc31-source c11d7b57b9bc4a8edbd34623eb9278921a55ccbd. Main contains historical reports; implementation is on rc31-source.

Toolchain: official Go 1.27.5 linux/amd64, archive SHA256 verified against go.dev download metadata. Node 24.22.3, Python 3.12.14. Load `/workspace/.cloud-setup/file-bridge/env.sh`; `/usr/bin/go` is an unrelated program. Build outputs are outside the checkout.

## Change

The HTTP integration runner used the LAN pairing code for localhost login. The RC20 authentication policy requires a separate administrator recovery code on localhost, so the baseline failed at login with HTTP 401. Read the dedicated code from startup output without printing it, preserving the existing authentication and origin assertions. No server authentication changes.

## Executed results

- `IFB_SMALL_FS=/dev/shm go test -count=1 -race ./...`: PASS (4.527s reported package duration).
- `go vet ./...`: PASS.
- `python -m unittest test_release_gate.py test_package_release.py`: 9 tests PASS.
- All ten existing `test*.js` scripts: PASS.
- Linux native build and CGO-disabled Windows amd64 cross-build: PASS.
- `python test_integration.py /workspace/.cloud-setup/file-bridge/file-bridge`: PASS after correcting localhost authentication. Covers actual local HTTP startup, auth/origin rejection, upload integrity, duplicate names, download/range, rename/delete, path confinement, media preview, ZIP contents, clipboard and root settings using temporary synthetic files. Server stopped after test.
- govulncheck v1.11.0 installation: PASS; source vulnerability scan BLOCKED by network policy at https://vuln.go.dev/index/modules.json.gz. Binary vulnerability scan and release gate remain unrun pending that prerequisite. Domain addition is saved to environment configuration draft; it has not been applied or published by this task.

No Windows/iPhone runtime, independent RC32 security audit, 10 GiB transfer, 72h soak, physical ENOSPC or public release claimed. RC32 audit instructions remain future work; this change repairs development setup and an existing integration runner only. No production files or user data used.
