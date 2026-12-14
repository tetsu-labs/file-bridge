# File Bridge v1.0 RC3 — データ保護強化

## Changes
- Single-file copy: hidden `.ifb-upload-copy-*` staging, free-space preflight, Sync, SHA-256 readback, source identity/size/mtime/mode checks, no-clobber publication. Windows uses MoveFileW; non-Windows uses hard-link publication (fails on unsupported filesystems).
- File move: verified copy followed by source-side application trash, rather than irreversible source removal. This uses additional space; empty trash only after confirming destination. A failure after destination publication can leave both copies.
- Folder move: same-filesystem rename as before; cross-device error triggers recursive verified copy, tree count comparison, source-side trash. Partial destination folders can remain on failure; source is not intentionally removed on failure.
- Regular upload, shared upload, resumed upload and ZIP creation use no-clobber publication. Resolved path aliases are rejected. Trash metadata is flushed before moving the source.

## Executed tests (Linux / Go 1.23.2)
- `go test -count=1 ./...`, `go vet ./...`, `go test -race -count=1 ./...`: PASS.
- `IFB_TEST_OTHER_FS=/dev/shm go test -v -run '^TestRC3' ./...`: four PASS, including actual distinct filesystem folder move (overlay to tmpfs), preserved trash data, cancellation, collision, and insufficient-space preflight.
- `python test_integration.py /tmp/ifb-rc3`: PASS.
- All five existing `test_*.js` scripts: PASS.
- Windows amd64 cross-build and test binary compile: PASS (not executed on Windows).

See `rc3-test.log` for raw outputs.

## Limitations / remaining release blockers
No actual Windows/iPhone execution, physical power-cut test, disk-full write injection, or comprehensive external vulnerability audit. Source/target checks do not eliminate time-of-check/time-of-use races with external local processes; metadata checks do not detect every concurrent mutation. Filesystem metadata, ACLs, alternate data streams, and physical allocation are not fully preserved/verified. Same-volume directory rename and other legacy operations retain their existing race limitations. Folder copy can expose a partial destination, and process termination can leave hidden temporary files; no automatic cleanup is implemented. File moves now keep the original in the app trash, increasing disk use and may fail if source-side trash cannot be created or is on a different volume. No full transaction journal or guaranteed recovery from power loss. SHA-256 readback is logical verification, not physical media verification. No 24-hour soak test. Not a general release.
