# RC27 installer hardening — pre-release, not approved
Base RC25b importer. Side-by-side version staging, executable SHA-256 preflight and post-copy verification, per-user tray mutex, process check, shortcut ownership and reparse point checks, rollback on caught shortcut errors, preservation of HTTPS/autostart selection, allowlisted uninstall and conservative legacy retention. No changes to production Go or JS. No executable included.

Linux verification: 193-file import manifest validated; local bare Git preview/import/history/byte comparison/idempotency integration test PASS; 200-file ZIP integrity PASS. PowerShell not available, so installer syntax and execution, Windows shortcut rollback, runtime, reparse behavior, patched build and vulnerability scans remain unverified. SHA-256 is not publisher authentication. Shortcut switch is not crash-atomic. Older versions retained during update. Full source import to GitHub remains pending.

Local archive SHA-256: ef9018a7249530a524ec9a0e55126141d45b93015e3f4152fa0e8d4e2a4f2bc5
