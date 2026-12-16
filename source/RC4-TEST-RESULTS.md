# RC4 validation (Linux host, 2026-12-11)
- New: offline `-recovery-scan` lists reserved copy temporary file candidates (not proof of abandonment), bounded to 100000 visited entries, 1000 candidates and cooperative 20-second deadline. No deletion. Stop all instances before inspecting; scan the main root or explicitly specify another root. Existing config/root initialization may create directories. Resumable uploads, trash, links, and internal directories excluded. Does not repair incomplete directory trees or other temporary file types. Filesystem I/O may exceed deadline.
- New process-kill test interrupts actual protectedCopy after first read/write and before publish, checks original bytes, absence of final destination and detection of residual temporary file. PASS. Read-only scan and cancellation test PASS.
- 404 MiB transfer, 100 disconnect/restart cycles, SHA256 source/server/download equal. PASS (rc4-transfer.log).
- 10 GiB attempt timed out after 18 seconds; NOT PASS (rc4-10g.log).
- 10-second soak: 895 requests, fixture unchanged; idle RSS 7.26 MiB, peak 13.20 MiB, idle CPU 0.00% at sample resolution; not a leak or 24-hour certification.
- Go tests, race detector, vet, JS regression, HTTP integration, Windows amd64 build and Windows test compilation passed. Windows binary not executed.
- Actual disk exhaustion, power failure, automatic cleanup, 24-hour run, Windows/iPhone and full security audit remain unverified. Existing RC3 preflight capacity test is not actual exhaustion.

Reproduce from source:
```
go test -v -run TestRC4 ./...
go test -race ./...
go vet ./...
go build -o /tmp/ifb-rc4 .
python test_integration.py /tmp/ifb-rc4
python test_rc1_transfer.py /tmp/ifb-rc4 --mib 404 --restarts 100
python test_rc1_transfer.py /tmp/ifb-rc4 --mib 10240 --restarts 100
python test_rc2_soak.py /tmp/ifb-rc4 --seconds 86400
```
