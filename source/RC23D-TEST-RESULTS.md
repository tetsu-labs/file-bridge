# RC23d — actual subprocess interruption and race regression

Base: RC23c ZIP. Production Go/JavaScript code and Windows EXE unchanged. Added `source/rc23d_crash_test.go` only (plus documentation).

## Executed tests (Linux amd64, Go 1.23.2)

| Command | Result |
|---|---|
| `go test -run '^TestRC23dKillDuringChunkWrite$' -v -count=1` | PASS (0.022 s package time) |
| `go test -run '^TestRC23dKillDuringChunkWrite$' -count=100` | PASS (1.331 s package time, 100 repetitions) |
| `IFB_SMALL_FS=/dev/shm go test -race -count=1 ./...` | PASS (2.905 s package time; no race reported in executed cases) |
| `go vet ./...` | PASS |

## Crash test method

A child Go test process creates the RC23c guard using the production helper and invokes the production `writeResumeChunk` helper on an actual temporary file through a test wrapper. The wrapper writes half of the chunk and syncs it, signals readiness, then blocks. The parent kills and reaps the child. It checks that the partial data and guard exist, then exercises the production `resumable` handler directly on a fresh app instance. Status/chunk/finish must return HTTP 409; the destination must not exist. Explicit discard and a fresh full transfer must succeed, the output must exactly match the expected payload, and a separate pre-existing file must remain unchanged.

The test uses an actual killed subprocess and actual partial file write, but controlled injection at helper level; it does not kill the production HTTP server during a native OS write syscall. No changes to production code were necessary for this scenario. The repeated test uses a 14-byte payload, not 100 large-file transfers. Race detector only covers exercised code paths.

## Not verified in this revision

Windows/iPhone actual runtime, production-server mid-write interruption, physical mid-write ENOSPC, power loss, 10 GiB transfer, 72-hour soak, third-party security audit, browser discard UX. Windows EXE inherited byte-for-byte from RC23c; no new Windows build claimed. Complete source-tree import to GitHub remains pending.

## Reproduction

Extract the ZIP, change to `source/`, run the commands above. On Windows, omit the Linux-specific `IFB_SMALL_FS=/dev/shm` setting; a race-enabled Go toolchain requires a supported C compiler.
