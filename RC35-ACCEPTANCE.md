# RC35 acceptance evidence and remaining manual tests

Baseline product commit: 666a3b1ee15d165167bc67a1071a337d25b5d409. No release approval.

## Verified on GitHub-hosted runners
- Quality run 49304771084: Windows native tests/vet and PowerShell parsing; Linux race tests, cross-build, vulnerability gate and candidate artifact succeeded. Go 1.27.5. Three vulnerability scans reported no vulnerabilities found at scan time.
- Large transfer run 49309161215, PR #8 (5483f686c521d774d9fd068b2778eba58801b89f): 10240 MiB uploaded and downloaded on Windows and Linux; source, server disk, download SHA-256 matched. Windows upload+verify 44.04 MiB/s, download 200.17 MiB/s; Linux 60.32/216.96 MiB/s. Separate 404 MiB test with 100 disconnect/restart cycles passed on each OS. Local loopback, not Wi-Fi benchmark.
- Installer run 49310266565, PR #9 (2f92aaeaad17395b1662483268bc61c0f06e206f): install, side-by-side update, HTTPS/startup setting retention, bad checksum rejection, conservative uninstall and sentinel retention passed on Windows runner. No physical device or GUI tray operation verification.

## Soak
New workflow uses existing Linux read-only HTTP soak script on a disposable runner for 600 seconds by default; manually selectable 3600/10800 seconds. Results are uploaded. This is not a 72h test. Default 600-second run 49312157358 passed: 53,755 requests in 600.02 seconds; RSS first/last/peak 9.12/15.12/15.66 MiB, CPU 9.28% of one core, recent batch median 5.53 ms, fixture unchanged. Idle CPU 0.00%. Longer runs remain unverified. GitHub-hosted jobs are bounded; do not concatenate separate runs and label them continuous uptime.
For actual continuous 72h, use a dedicated Linux test environment with Python 3, Go and sufficient disk space, check out the approved candidate commit, then:
    cd source
    go build -trimpath -o /tmp/ifb-soak .
    python3 -u test_rc2_soak.py /tmp/ifb-soak --seconds 259200 --idle 10 | tee soak-72h.log
Use bash pipefail when scripting. Keep the environment awake, do not expose ports externally or use real user files. Record process exit status, uptime, request count, RSS first/last/peak and fixture checks. A read-only soak is not a write endurance test or proof of no leaks. Review trends and unexpected failures before approval.

## Manual Windows/iPhone acceptance
Use a dedicated temporary transfer directory and synthetic data with backup. Verify candidate executable hash using SHA256SUMS.txt; hash detects corruption, not publisher identity. Keep firewall scoped to private LAN; do not forward ports.
- Install, launch tray, exit, update, rollback using retained version if needed, uninstall; confirm original data and config remain. Test HTTPS and pairing on actual iPhone Safari; trust only the intended local certificate, remove test trust afterward.
- Test file upload/download, preview, same-name conflict, move/copy/trash/restore, read-only share, disconnect and resume, permissions and device revocation. Compare hashes before and after. Record OS/build versions, candidate commit and actual outcomes.
- Record real LAN throughput separately from loopback. Test failure handling on disposable storage only; no destructive fault injection on personal data.
- Independent security review, signing/publisher trust decision and explicit release approval remain pending. Do not mark unrun tests passed.

## Consolidation
Acceptance workflows from PRs #8, #9 and #10 were combined in commit 550282e605428e5c2d003b6a154e9f8c65494531, with original parent commits retained. No production source change relative to 666a3b1. Combined workflow execution is not claimed. Avoid redundant hosted runs; use local verification and a final batch gate when needed.
