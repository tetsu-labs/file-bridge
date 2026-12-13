# RC23b — resumed upload write failure hardening
Partial write, sync, truncate and close failures checked. ENOSPC with successful rollback returns 507. Uncertain stages renamed to separate failed filenames where possible; if rename fails, explicit discard is required, not enforced by a durable marker. Final SHA-256 validation remains mandatory.

Five helper-level fault-injection tests passed using real temporary files: ENOSPC, short write, sync failure, truncate failure, close failure. Linux Go suite (IFB_SMALL_FS=/dev/shm), go vet, ten JS scripts, Linux and stripped Windows amd64 builds, ZIP integrity passed. 404 MiB transfer with 100 incomplete requests and server restarts: upload+verify 8.037 s, download 0.436 s, source/server/download SHA-256 identical.

10 GiB attempt timed out after 200 s; no completion/hash verification. 72h, actual mid-write ENOSPC, Windows/iOS runtime, race detector and HTTP quarantine integration tests remain pending. No new dependency. Full source import remains pending.
