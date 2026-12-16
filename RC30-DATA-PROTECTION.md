# RC30 — Trash and restore hardening (not release approved)

Base: RC29 source package. Changes: `source/trash.go`, `source/local_trash.go`, new `source/rc30_trash_test.go`.

- Check original relative path components before trashing or accepting recovery metadata.
- Detect short metadata writes; sync metadata and directory entries before moving originals; verify original file identity/attributes immediately before shared trash rename.
- Sync source and destination parent directories after deletion/restore; keep recovery metadata when post-move sync fails and report uncertain completion. Do not remove metadata until restored names are synced. Existing atomic no-replace rename stays in place.
- Shared restore now revalidates data type and walks directories to reject links, special files and reserved children; local restore retains the preexisting checked-move tree validation.

## Executed tests
Linux amd64 Go 1.23.2: five new top-level tests, seven invalid-path subtests; modified directory with symlink, reserved child, malformed path, missing original parent/collision/retry, cancelled validation. Original contents verified on failure and retry. Existing local and shared trash regression tests included in full suite. `IFB_SMALL_FS=/dev/shm go test -race -count=1 ./...` PASS (2.700s); `go vet ./...` PASS; all ten JS scripts PASS; Linux build and Windows amd64 cross-build PASS. No new external dependencies.

## Limits
Directory sync reuses syncResumeDir (no-op on Windows). Physical power loss, sync error injection, special-file restore integration, Windows/iOS runtime and hostile concurrent filesystem mutations are not established by these tests. No file-content checksum manifest for trash items; valid regular-file content changes made by external programs are not detected. Invalid metadata is excluded from normal listing, data retained for manual recovery. No automatic recovery of missing parent or rename conflicts; no automatic purge added. No new executable in source package: Go toolchain needs security update and CI vulnerability scan. Full source import remains pending. Next: durable operation journal and interruption recovery.
