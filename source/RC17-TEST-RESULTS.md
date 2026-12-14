# RC17 verification
- Go tests (including TestRC17NegotiatedResume): PASS, cached result; race-enabled rerun PASS (2.636s).
- Go vet: PASS.
- JavaScript regression scripts: all 8 scripts exited successfully.
- HTTP integration, restart/resume, hash mismatch rejection, parallel upload: PASS.
- Test workload: 8 files, 40 MiB total, loopback Linux. 1 worker 0.846s; 2 workers 0.444s; 3 workers 0.331s. Single run, not comparison with RC16.
- Windows amd64 cross-build: PASS. Actual Windows execution and iOS device tests not performed.
- 8 MiB chunk limit, over-limit rejection, restart/resume, stale offset rejection, exact bytes and duplicate skip verified by Go test.
- Full 10 GiB Wi-Fi transfer, RAM consumption, LocalSend interoperability: not tested / not implemented as applicable.
- No new upstream code integrated in this verification turn.
