# RC22 — performance improvements
Base: RC21 distribution. Both embedded language pages updated. Unchanged ordered rows are compared directly before falling back to the original sorted fingerprint comparison. Selection reconciliation skips empty selections and fingerprints only selected rows. Legacy selection pruning uses a Set rather than repeated linear scans. Search size-filter presence flags are computed once per request. No new dependencies or changes to authorization.

Node.js benchmark: 10,000 synthetic rows, two selected, unchanged order, median of 25 trials, comparison plus reconciliation. RC21 vs RC22: Japanese 24.756 vs 0.535 ms; English 22.125 vs 0.450 ms (second run). First run 22.382 vs 0.457 ms and 21.981 vs 0.783 ms. Not full UI, network or device benchmark. Reordered and changed/deleted rows verified. Memory usage not measured.

Linux: go test ./..., go test -race ./..., go vet ./..., all 10 test*.js scripts passed. Windows amd64 cross-build passed. Browser/iPhone/Windows runtime and cache changes, CPU/RSS benchmarks, 10GB and 72-hour tests remain pending. No external source copied.
