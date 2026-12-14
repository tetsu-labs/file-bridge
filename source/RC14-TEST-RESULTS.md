# RC14 — LAN connection refresh

## Implemented
- Enumerates active non-loopback interfaces and private/link-local IPv4 addresses at startup and every 5 seconds. Loopback remains available. Public IPs, arbitrary hostnames and IPv6 are not added to the Host allowlist. Maps are replaced under a dedicated mutex; published snapshots are immutable.
- The PC pairing panel provides manual address refresh and polls every 15 seconds while the local authenticated page is visible. It preserves a still-valid selected address, updates the QR if the available addresses change, and hides the QR when no LAN address is available. Link-local addresses appear last.
- Existing 10-minute pairing codes and RC13 session approval, role checks, and local-only pairing endpoints remain unchanged. QR generation, diagnostic URLs and Host validation read the same kind of synchronized address snapshot.
- Independent implementation, inspired by convenient LAN connection workflows; no third-party source imported.

## Tests executed (Linux)
- `go test ./...`: PASS, including new connection discovery tests: public/IPv6/loopback filtering, ordering, immutable snapshots, simulated address replacement, rejected stale/unknown Host, accepted new Host.
- `go test -race ./...`: PASS (including concurrent snapshot test).
- `go vet ./...`: PASS.
- Eight existing `test_*.js`: PASS. Both embedded script syntax checks (`node --check`): PASS.
- `python test_rc6_language.py /tmp/bridge-rc14`: PASS (4 routes, matching unique IDs, security headers).
- `python test_integration.py /tmp/bridge-rc14`: PASS (including login, CSRF, QR access controls, file operations and integrity).
- Windows amd64 cross-compilation: PASS.

## Limitations
- This detects server network addresses, not arbitrary remote devices. Safari cannot automatically enumerate LAN servers using this implementation. No mDNS/DNS-SD, multicast, LocalSend protocol or stable hostname support is implemented. A new IP may require reopening the QR/link and authentication; no transparent migration of a browser session. Actual network-interface changes and Windows/iPhone real-device/browser UI behavior have not been tested.
- When HTTPS is used, the certificate must cover the new IP; generated certificates may need regeneration and re-trust. Network refresh does not disable certificate validation. HTTP is not encrypted; use trusted LAN or configure HTTPS. Existing RC13 approval remains session-based and is not persistent after restart.
- No complete security audit; do not treat this release as a production-grade security certification.
