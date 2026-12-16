# RC23b — resumed upload write failure hardening
- Partial writes, sync errors, rollback truncate/sync/close errors are checked. ENOSPC with successful rollback returns 507. Uncertain stages are renamed to a separate failed filename where possible; if rename fails, explicit discard is required (not enforced by a durable marker). Final SHA-256 validation remains mandatory.
- Five fault-injection cases passed: ENOSPC, short write, sync failure, truncate failure, close failure. Helper-level tests using real temporary files, not actual disk exhaustion or HTTP quarantine integration tests.
- Linux: IFB_SMALL_FS=/dev/shm go test ./..., go vet ./..., all ten test*.js scripts passed. Linux and stripped Windows amd64 builds succeeded.
- 404 MiB transfer: 100 incomplete HTTP requests and server restarts, upload+verify 8.037 s, download 0.436 s, source/server/download SHA-256 equal.
- 10 GiB attempt timed out at execution limit (200 s), no completion or hash verification. 72h, real Windows/iOS, actual mid-write ENOSPC, race detector and quarantine failure integration tests not performed. No new dependency.
