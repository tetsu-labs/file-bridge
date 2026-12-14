# File Bridge — Codex development handoff

## Baseline and objective
- Start from branch rc31-source, source snapshot commit 0cfdaa124a4a9621e95f8439ac7819a6315e8925 (RC31). Do not use main as the implementation baseline; it contains historical records.
- Product: Windows x64 Go HTTP(S) server with embedded bilingual mobile web UI, iPhone/Windows LAN file management and transfer.
- Goal: safe, lightweight freeware v1.0 and demonstrable infrastructure/SRE portfolio. Freeze unrelated features; reuse existing components.
- Read README.md, RC29-SECURITY.md, RC30-DATA-PROTECTION.md, RC31-JOURNAL.md, RELEASE-RC28.md, CI-SETUP.md and existing tests if present. Inspect actual implementation; records are not proof that every case is covered.

## Work in priority order
1. RC32: audit authentication/session expiry, role boundaries, read-only shares, CSRF/origin/Host handling, path containment including symlinks and Windows reparse/alias behavior, administrative routes and file endpoints. Add local defensive regression tests with synthetic fixtures; fix confirmed issues. Never test unauthorized external systems.
2. RC33: fuzz parsers and path validation, concurrency and interruption tests, verify originals and unrelated files are retained. Check journal and trash failure paths; do not automatically replay ambiguous operations.
3. RC34: backup/restore integrity and failure cases, verify large transfer, actual ENOSPC in an isolated bounded filesystem if available, and sustained load. Never fill the host disk or use real user data.
4. RC35: final audit, CI remediation, supported patched Go toolchain, source and binary govulncheck, build-specific licenses, distribution package, documentation and reproducible test evidence.
5. Manual acceptance: Windows/iPhone LAN and HTTPS, install/update/uninstall, 10 GiB transfer and 72h soak if not already verified, physical failure limits. Do not mark manual tests passed without actual evidence.

## Engineering rules
- Create a new working branch from rc31-source; submit a reviewable PR targeting rc31-source. Preserve main and existing history. Do not force-push, publish a release, change repository visibility or disable security gates.
- Use temp directories and generated data. No secrets, personal files, production systems or uncontrolled destructive testing. Keep safe defaults, no unexpected overwrite, no permanent deletion on uncertain state.
- Run baseline tests before modifying. From source/: go test -count=1 -race ./..., go vet ./..., run existing test*.js with Node; inspect existing Python test modules and CI workflow; execute appropriate tests. Cross-build Windows amd64 using CGO_ENABLED=0 and GOOS=windows. Record exact toolchain and command outcomes.
- Review .github/workflows/quality.yml, release_gate.py and package_release.py. Verify supported Go release against official source at execution time; no lowering gates to pass. Fix actual CI failures, pin dependencies/actions where practical. Do not claim a clean security scan if tool/network unavailable.
- Commit source and tests together; add a short report describing actual changes, test results, skipped tests, remaining risks and next steps. Distinguish mock, Linux, Windows runtime and real device testing. Do not invent results.
- Prefer small, reviewable changes and regression coverage over speculative rewrites. No public release until explicit owner approval.

## Known limits at handoff
Prior reports describe Linux regression tests, 100 incomplete-upload/restart cycles and controlled subprocess interruption tests. They do not establish Windows power-loss safety, full 10 GiB completion, 72h stability, or independent security review. Windows directory sync is not implemented in the same manner as Unix. The RC31 journal is diagnostic, not automatic recovery or proof of content identity. Previous build used Go 1.23.2; patched build and vulnerability gate are pending. Verify all claims against the source and new test evidence.

## First task
Perform RC32 only: inspect existing code and CI, reproduce any real security defects locally, patch them with regression tests, run available checks and prepare a PR with the evidence. Report blockers and stop before unrelated new features or publication.
