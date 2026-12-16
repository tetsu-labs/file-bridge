# File Bridge v1.0 RC11 検証記録

## 変更点
- Local-only `/api/viewer` and `/api/preview` with `drive` parameter, no LAN fallback; validated MIME and file identity on media reads.
- `trash-list`, `trash-put`, `trash-restore` via `/api/local-files`, separate per-volume reserved internal folder, no replacement, protected roots, metadata size/type checks.
- `allowCrossVolume` explicit consent: ordinary source-drive files only, after actual cross-device error, verified copy and preserved original in local trash. Not a permanent delete; NTFS ACL/ADS and other metadata not guaranteed. Folder cross-volume moves and share-source cross-volume moves are out of scope.
- Local and shared panes use the same selection and action controls. Fresh listing fingerprints before a batch, server revalidation per item, per-item result reporting. Existing initial left storage overview / right transfer folder remains.

## Executed in the Linux build environment
| Test | Result | Evidence |
|---|---|---|
| New path isolation / viewer / media | PASS | rc11-new-tests.log |
| Local regular file trash + restore, collision, changed selection, protected roots, LAN refusal | PASS | rc11-new-tests.log |
| Actual distinct Linux filesystems, cross-volume move opt-in + retained original + restore | PASS | rc11-new-tests.log |
| Windows directory trash round trip | SKIPPED on Linux | rc11-new-tests.log; Windows tests compiled only |
| Go regression suite | PASS | rc11-go.log |
| Go race detector | PASS | rc11-race.log |
| Go vet | PASS | command exit 0 |
| 7 JavaScript suites, including new two-language local batch test | PASS | rc11-js.log |
| Japanese/English JS syntax | PASS | node --check |
| HTTP integration | PASS | rc11-http.log |
| Four language URL responses | PASS | rc11-language.log |
| Windows amd64 executable and test binary cross-build | PASS | command exit 0 |
| Chromium live page smoke test | BLOCKED | rc11-browser.log (ERR_BLOCKED_BY_ADMINISTRATOR) |
| Windows/iPhone real device / actual NTFS behavior | NOT RUN | required before release |

## Reproduce
From source: `go test -v -run TestRC11 ./...`, `go test ./...`, `go test -race ./...`, `go vet ./...`, `node test_local_batch.js`, run all `test_*.js`; `go build -o ifb .` then `python test_integration.py ./ifb`, `python test_rc6_language.py ./ifb`, `python test_dual_ui.py ./ifb` (requires Playwright + permitted Chromium). Windows `go test ./...` exercises directory trash round trip. The Linux cross-device fixture uses `/dev/shm` and skips if unavailable or not a different filesystem.

## Limitations
- No automatic cleanup or permanent emptying of local trash. Drive root write permission required. Restore to original existing parent only; no overwrite. External concurrent filesystem modifications, power loss, drive removal, Windows ACL isolation and NTFS metadata preservation not fully verified. Never run elevated solely to gain trash access.
- The Windows-specific directory move and system-folder protection are compiled but not executed in this environment. Preview content decoding and gesture/drag/clipboard interactions in a real browser remain unverified; JS tests verify logic, not pixels or actual touch events. Some English strings remain Japanese.
- Last-folder persistence and performance tuning deferred. No new long-duration tests or full security audit. No production readiness claim.
