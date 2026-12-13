# RC23c — persistent transfer guard
Base RC23b. Create an exclusive empty guard file before resumed upload mutation; sync file and Unix parent directory. Reject status, chunk, finish while guard exists. Explicit discard removes stage before guard. Successful write or confirmed rollback clears guard. Uncertain rollback retains guard whether quarantine succeeds or fails. No new dependency.

Linux amd64: new guard tests (simulated crash-state and new app instances, exclusive marker), five RC23b injected faults, share resume, full Go suite with IFB_SMALL_FS=/dev/shm, go vet, ten JS scripts, Linux and Windows amd64 builds and ZIP integrity passed. 404 MiB / 100 incomplete HTTP requests and process restarts: upload+verify 6.406s, download 0.462s, source/disk/download SHA-256 identical. 10 GiB attempt timed out; not passed.

Limits: Windows directory sync not performed; actual mid-write process kill, physical ENOSPC, power loss, browser discard UX, race detector, 72h and Windows/iOS runtime unverified. Guard may require full retransmission. Quarantine retained. External filesystem edits outside guarantee. Full source import remains pending.
