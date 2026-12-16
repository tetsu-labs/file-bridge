# RC7 — storage-first navigation

## Changes
- Left pane starts at virtual storage home (`/:storage`), right at transfer root. Both can return home and navigate independently. Virtual home is not a share and cannot be a file-operation destination.
- Authenticated GET `/api/storage` is restricted to real loopback connections, not forwarded headers. On Windows, GetLogicalDrives and GetDriveTypeW enumerate drives; GetDiskFreeSpaceExW supplies caller-available capacity where obtainable. Fixed/removable/RAM drives support folder-only browsing. No whole-drive share registration. No new LAN filesystem rights. Non-Windows returns an empty physical drive list.
- Explicit share registration from a folder requires confirmation; default when write permission confirmation is canceled is read-only. Registered shares remain accessible to authenticated LAN clients. Existing path checks, overlap rules and safe copy/move remain in force. Registered shares and transfer root are visible to remote clients; raw physical drive paths are not.

## Executed in Linux build environment
- `go test ./...`, `go vet ./...`, `go test -race ./...`: PASS (`rc7-go.log`). Includes new storage tests with temporary directory fixture, protected directory exclusion, file-only request rejection, invalid drive, traversal, remote denial including spoofed forwarded headers.
- JS tests navigation, sync, gestures, queue, folder client, storage: 6 PASS (`rc7-js.log`). Both language variants have storage-left/transfer-right initialization and virtual home write denial.
- Both embedded JS bundles: `node --check` PASS.
- `python test_integration.py /tmp/ifb-rc7`: PASS, including unauthenticated storage denial, local GET and invalid op/drive handling, and LAN access rejection when a LAN address is available (`rc7-http.log`).
- `python test_rc6_language.py /tmp/ifb-rc7`: PASS (`rc7-language.log`).
- Windows amd64 EXE cross-build and Windows test binary compilation: PASS. No Windows runtime execution performed.
- Browser smoke test: BLOCKED, Chromium returned ERR_BLOCKED_BY_ADMINISTRATOR for localhost (`rc7-browser.log`).

## Limitations
- Windows drive enumeration, capacity accuracy, USB hotplug and native browser interactions require real Windows validation. iPhone Safari not tested.
- Storage home browsing is folder-only and cannot perform file operations until a folder is registered. Existing shared folders can be used from either pane. No local-only writable-folder registration mode yet. Drive roots cannot be shared. Network/optical drives are listed but not browsable in this first revision. No volume labels or standard Windows folder shortcuts beyond existing favorites/recents. No persistent last-pane location or same-location warning added. English translation partial.
- No new 24h soak test, 10 GiB trial, or comprehensive security audit; RC6 limitations remain.
