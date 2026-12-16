# RC20 security hardening
Base: RC19. Changes: strict local admin code in production approval mode, LAN-wide failed login limit (64/5 min), cross-site API guard, local-admin-only bounded audit API (512 entries, memory only). Logs record action, time, IP, role; no passwords or tokens. No external dependency added.

Executed on Linux amd64: go test ./..., go test -race ./..., go vet ./..., Windows amd64 cross-build, existing JS scripts. New test covers privilege separation, remote audit denial, foreign Origin, distributed failed login throttling, local recovery and audit retention/secret exclusion. Separate LocalSend listener unchanged. No real Windows/iOS tests, penetration testing, persistent audit, or audit GUI. LAN-wide throttle can temporarily block legitimate remote users.
