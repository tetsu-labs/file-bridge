# RC32 — Windows CI and candidate gate

Independent of Codex PR #2 (read-only policy); based on rc31-source c11d7b57b9bc4a8edbd34623eb9278921a55ccbd. No product Go/JS changes or merge.

Reproduced on Linux Go 1.23.2 using an older Windows EXE solely as a packaging fixture: old candidate copy glob includes Import-GitHub.cmd and package_release rejects it. After excluding it, actual Go vendor notices such as Go-golang.org-x-crypto-PATENTS.txt were rejected by the previous license filename pattern. Fixed explicit distribution file list and narrow vendor notice filename pattern (LICENSE/COPYING/NOTICE/PATENTS). Candidate snapshot is checked before CI artifact upload, without approving any manual checks. Added native Windows Go tests and vet, PowerShell parser checks, Windows-target source govulncheck and packaging tests to CI. Windows job must pass before candidate generation; no existing security check removed.

Local results: all 11 Python tests PASS (two new regression tests); staged candidate with actual Go 1.23.2 vendor notices 25 files, all 9 approval checks pending; injection of importer rejected; YAML parses with expected job dependency. Three changed files Git blob hashes match local tested versions. Old binary fixture not approved and not committed. No Windows runner execution or patched toolchain scan claimed for this change until CI is observed. PowerShell parsing is not install/update/uninstall testing. iPhone runtime, physical disk-full, 10 GiB, 72h and independent review remain pending. PR #2's prior CI run 49245394013 reported success including vulnerability gate; that is not validation of this branch.

No publication. Review independently of PR #2 and re-run combined CI after both changes are integrated.
