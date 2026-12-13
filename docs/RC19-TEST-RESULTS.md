# RC19 — Data integrity and recovery

Base: RC18e archive. No third-party code or dependencies added.
- Directory copy stages in .ifb-upload-tree-* and publishes only after success via no-replace rename. Failed stages retained for manual review.
- No-replace rename applied to root/share rename, trash/restore, archive extraction, directory move and media output. Preserve already-published processing outputs on later failure.
- Recovery scan now reports directory stages; no automatic deletion or resume.
- Gesture test harness scope corrected.

Linux amd64 verification: 66 Go tests passed, 2 skipped (Windows-only directory trash and opt-in large tree); cross-filesystem test enabled using /dev/shm. New no-replace, forced process termination mid-directory-copy, recovery and retry tests passed. Race detector, go vet, eight JS scripts, Windows amd64 cross-build and ZIP integrity passed.

Limits: Windows/iPhone runtime, power loss, external filesystem races, NTFS ACL/ADS, 72h/10GB trials remain unverified. Not a filesystem snapshot or full crash-consistent transaction. Failed stages require manual review. RC19 source archive generated locally; complete source has not yet been imported to GitHub.
