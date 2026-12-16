# RC13 — Device approval and roles

## Changes
- Production startup enables approval for LAN-issued sessions. Windows loopback sessions remain local-only. LAN sessions cannot be used as local administrator sessions even if presented via loopback.
- PC session list supports approval as read-only or read/write, suspension and revocation. Existing share-level read-only settings and local-only API restrictions remain in force.
- Pending sessions cannot access file APIs. Read-only sessions use a GET/HEAD allowlist for browsing, download and preview; POST is denied except logout. Server checks current expiry and session existence again before dispatch.
- Both Japanese and English pages have role controls and a refresh-after-approval button.

## Executed tests (Linux)
- `go test -run TestDeviceApprovalAndRoles -v`: PASS (pending, read/write, remote management denial, loopback credential separation, suspension, revocation, original file retained).
- `go test ./...`: PASS
- `go test -race ./...`: PASS
- `go vet ./...`: PASS
- All eight `test*.js`: PASS; both embedded scripts `node --check`: PASS.
- `python test_integration.py /tmp/ifb-rc13`: PASS.
- `python test_rc6_language.py /tmp/ifb-rc13`: PASS.
- `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags='-s -w' -o ../iPhoneFileBridge.exe .`: PASS.

## Limitations
- Approval is session-specific (8-hour expiry); no persistent device identity or trust after restarting the server. No per-device share allowlist; approved devices can access the same registered shares subject to existing share permissions. No automatic cancellation of operations already dispatched when a role changes. No hardware-backed device authentication. HTTP still exposes credentials to interception on an untrusted LAN; configure HTTPS.
- UI controls are not a substitute for server authorization. Read-only buttons may still appear; rejected operations return an error. Refresh session list on PC to see new pending requests. Browser rendering and Windows/iPhone real-device tests not executed. Not a comprehensive security audit.
- Independent implementation; no third-party source imported.
