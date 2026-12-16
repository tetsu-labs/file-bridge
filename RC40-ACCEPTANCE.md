# RC40 — final candidate acceptance (not release approval)

This checkpoint freezes feature development. The acceptance workflows run on this
PR's candidate, including the RC36–RC39 changes. Review the actual run conclusions
and job logs before merging. Earlier RC35 results are historical, not evidence
for every later commit.

## Automated gates

- Native Windows regression, Linux race tests, JavaScript tests, Python packaging
  tests, Windows build and vulnerability checks (quality workflow).
- Windows and Linux 10 GiB transfer and separate 100 restart cycles.
- Windows installer install/update/uninstall and sentinel retention.
- Bounded Linux read-only soak (600 seconds). Not a 72-hour test.

Record the tested commit, run IDs, conclusions and any skipped tests. No result
is asserted in advance. Do not treat a cancelled, skipped or absent job as pass.

## Manual gates — pending

Use a dedicated disposable transfer root and synthetic files; keep backups
independent. Download the candidate only from the matching quality workflow.
Check SHA256SUMS.txt; a checksum is not publisher authentication.

- Actual Windows installer, tray launch/exit, upgrade/rollback and uninstall.
- Actual iPhone Safari on private LAN: pairing, read/write and revocation,
  HTTP/HTTPS, upload/download, interruption/resume, collision, trash/restore.
- Compare SHA-256 of representative files and record OS versions and outcomes.
- Continuous 72-hour soak on a dedicated host; use the procedure in
  RC35-ACCEPTANCE.md. Do not concatenate short runs.
- Disk-full behavior using a disposable quota-limited volume only.
- Independent security review, license provenance, build reproducibility,
  supported patched toolchain, publisher authenticity and known limits.

No stable executable distribution until the owner reviews real evidence and
approves all required checks in source/package_release.py. Do not fill the
approval template with synthetic pass values. Existing RC35 README is historical
for its recorded evidence; this checkpoint does not certify RC40.

## Cost control

Run the full acceptance suite at this checkpoint rather than on every change.
The 72-hour test belongs on a dedicated local host, not paid hosted CI.
