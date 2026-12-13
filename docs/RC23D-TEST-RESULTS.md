# RC23d — subprocess interruption and race regression

Base RC23c. Production Go/JS and Windows EXE unchanged (byte comparison). Added rc23d_crash_test.go and documentation.

Executed Linux amd64, Go 1.23.2: targeted crash test PASS (0.022s package time); 100 repetitions PASS (1.331s); IFB_SMALL_FS=/dev/shm go test -race -count=1 ./... PASS (2.905s); go vet ./... PASS; ZIP integrity PASS.

Actual subprocess creates the production guard and invokes the real writeResumeChunk helper with a test wrapper that writes half of a chunk, syncs, signals readiness and blocks. Parent kills/reaps subprocess, verifies partial bytes and guard, calls production resumable handler on new app instance: status/chunk/finish 409, no destination, explicit discard and full retry successful, exact payload and existing file preserved. Payload 14 bytes. This is controlled helper-level interruption, not a production HTTP server killed inside a native write syscall. Race detector covers executed paths only.

Pending: actual production server mid-write kill, physical ENOSPC, power loss, 10 GiB, 72h, Windows/iPhone runtime, third-party audit and full source import. No new Windows build claimed. ZIP SHA256: 7fde64c555c75136c53c1f8d91119dc6911f81fb0df32c52d175796ba6e91afe.
