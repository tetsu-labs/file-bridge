# RC15 — Short-lived search metadata index

- One in-memory snapshot per app, keyed by exact root, starting directory and share ID. Reuses complete scans for 10 seconds after scan completion. No third-party code or dependencies.
- 100,000 scanned entries, 32-level depth limit, 20-second request timeout, 1,000 returned hits; cached path/name bytes capped at 16 MiB (not total heap). Up to two concurrent search requests, which may temporarily allocate separate snapshots. Expired snapshots are discarded on the next search, not by a background timer.
- Cached candidates are resolved again and current metadata checked before returning. Existing authorization and final root/share check remain. The existing path-resolution TOCTOU limitations are not eliminated. New files and changes to metadata that previously did not match may not appear until refresh or expiry; the snapshot is not an atomic filesystem snapshot. UI shows cached status and provides a refresh-from-disk checkbox. Incomplete or skipped scans are not cached. First scan walks the tree even if the result cap is reached, so broad first queries may be slower than RC14.
- No persistent index, filesystem watcher, incremental update or local-only drive search integration. Existing shared/transfer folder search only. No imported Quantum code.

## Executed on Linux
- `go test ./...`, `go test -race ./...`, `go vet ./...`: PASS.
- All existing `test_*.js`: PASS. `test_rc6_language.py` and `test_integration.py`: PASS.
- New TestSearchSnapshot covers reuse, deleted file rejection, explicit refresh, current size, expiry and share separation.
- `IFB_LOAD_TEST=1 go test -run '^TestRC1LargeTree$' -v`: PASS. 100,000 entries: initial no-hit search 1.820161891 s, cached no-hit search 2.291434 ms, usage 1.578366911 s. Single run, local Linux, not typical query latency or Windows/iPhone measurement. Matching candidates require filesystem revalidation, so speedup varies.
- Windows amd64 cross-compilation: PASS. Real Windows/iPhone UI and search memory use not measured. No comprehensive security audit.
