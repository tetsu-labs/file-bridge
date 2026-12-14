# RC29 — security hardening / NOT APPROVED FOR PUBLIC RELEASE

Base: FileBridge-RC28-source.zip. Scope: root validation, download paths, device permission gate, targeted examination of trash/copy/move and API dispatch. This is not a comprehensive independent security audit.

## Threat model and fixes

| Threat | Existing weakness | RC29 control |
|---|---|---|
| Unintended writable alias of a read-only folder | Persisted shares were not checked for overlaps with the main root or each other at startup | Validate persisted configuration and fail startup on invalid/overlapping shares; no partial application |
| Exposure of a custom TLS key | Custom TLS files outside the configuration directory could be inside a share | Resolve canonical TLS file paths, refuse roots containing them at startup and during root change/share registration |
| Recovery/trash exposed as an independent root | Root selection did not consistently reject descendants of reserved internal directories | Reject .ifb-trash and .ifb-upload-* path components at root validation and resolution |
| Special file denial of service | Download could open a FIFO before verifying its type, while holding fsMu | Resolve only directories/regular files; check file type before open and identity after open in primary/share/local downloads |
| Missing role unexpectedly allowed | Empty role with approval required and session details present was permitted | Fail closed if approval required and role empty; preserve existing explicitly non-approval test compatibility |

## Verification (Linux amd64, Go 1.23.2)
- Five new top-level Go tests passed (including seven saved-share subtests; additional malformed config, TLS/root mutation, role and path assertions).
- Real Linux FIFO test, primary and shared download handlers, no blocking in tested cases.
- Three actual process startup negative cases passed: custom TLS key under root, overlapping saved share, malformed saved JSON.
- IFB_SMALL_FS=/dev/shm go test -race -count=1 ./... PASS; go vet ./... PASS; all 10 JS scripts PASS.
- Linux build and Windows amd64 cross-build succeeded, but old Go means neither binary is approved for distribution. No executable in archive.

## Limits and migration
- On startup an invalid/unavailable persisted share (including removed external disk) now prevents serving entirely. Back up the private configuration, reconnect the disk or correct the saved settings locally while stopped; do not delete user files. Do not bypass this policy by broadening a root.
- Custom cert and key must be regular files outside all shared roots. Do not copy keys into shares, including hard links. No protection against a hostile local user with filesystem privileges, external path substitution races, bind mounts, all NTFS junction/alias cases, or physical disk/power loss is claimed. File identity checks are not atomic path confinement. Windows runtime and iPhone runtime not tested.
- Existing trash/restore and protected move code is present; no new duplicate trash system. Crash durability, external concurrent changes, destructive-operation policy and recovery remain follow-up work. Existing optional external media engines need separate review. HTTP LAN mode does not encrypt traffic; do not expose to internet. Current Go toolchain remains unsupported for public release; CI source import and vulnerability scan are outstanding.
- No third-party penetration test; no claim of zero vulnerabilities. The next priority is trash/restore fault tests, stale-operation confirmation and durable recovery; then wider auth/path fuzzing and actual device tests.
