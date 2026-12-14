# RC23 — durability / fault testing

Base: RC22 distribution. Production Go/JS code and Windows EXE unchanged. New tests: rc23_storage_test.go, test_rc23_transfer.py. The existing test_rc2_soak.py uses the local administrator code rather than LAN pairing code (required by RC20+).

## Executed on Linux amd64, Go 1.23.2
- New storage tests passed: preflight capacity rejection (HTTP 507) on /dev/shm with original file unchanged; corrupted staged upload rejected (422), unpublished, discarded and retransferred successfully. No filesystem was deliberately filled.
- 404 MiB transfer: 100 incomplete HTTP bodies followed by server process kills/restarts; offsets verified before and after each restart; SHA-256 matches on source, disk, and HTTP download. Upload and verify 17.425 s; download 0.963 s. Loopback, not physical LAN.
- Idle sample 5 s: RSS 7.84 MiB, CPU 0.20% of one core. Short load 10.05 s: 850 requests, peak sampled RSS 13.77 MiB, fixture unchanged, mean CPU 11.54% of one core under load.
- 100,000 temporary entries: cold no-match search 6.0193 s; warm no-match search 4.0368 ms; usage 3.8946 s.
- Go suite (with IFB_SMALL_FS=/dev/shm), all 10 test*.js scripts, go vet and Python syntax checks passed. Opt-in large-tree test executed separately. Windows-specific runtime tests not run.

## Reproduce (isolated temp data only)
From source/ on Linux:
```
go build -o /tmp/ifb-rc23 .
IFB_SMALL_FS=/dev/shm go test -v -run '^TestRC23' ./...
python3 test_rc23_transfer.py /tmp/ifb-rc23 --mib 404 --restarts 100
IFB_LOAD_TEST=1 go test -v -run '^TestRC1LargeTree$'
python3 test_rc2_soak.py /tmp/ifb-rc23 --seconds 10 --idle 5
```
Optional long trials (not executed here):
```
python3 test_rc23_transfer.py /tmp/ifb-rc23 --mib 10240 --restarts 100
python3 test_rc2_soak.py /tmp/ifb-rc23 --seconds 259200 --idle 60
```
For long trial, ensure sufficient temporary disk space (at least 12 GiB free), run locally on a dedicated test machine, and do not use actual personal files. Soak samples Linux /proc; results are not proof of absence of leaks. A 72-hour run, 10 GiB transfer, write-time ENOSPC, power-loss recovery, Windows/iOS runtime, real Wi-Fi, and RC23 race-detector run remain unverified. Windows executable retained unchanged from RC22, not newly built.
