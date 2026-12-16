# RC18c validation
- Go 1.23.2 Linux amd64: `go test ./...` PASS.
- `go vet ./...` PASS.
- `go test -race -run TestLS -v ./...` PASS (HTTP roundtrip, pinned TLS roundtrip, invalid/missing fingerprint rejection, no HTTP downgrade).
- Windows amd64 cross-build with CGO disabled: PASS.
- TLS certificate is generated in memory at each receiver start. Out-of-band fingerprint verification required by sender. TLS 1.2 minimum, TLS 1.3 supported by Go; separate version negotiation tests not performed.
- Official LocalSend apps and Windows/iPhone hardware: not tested. No sender discovery or GUI integration added. Receiver PIN is still required; explicit plaintext option retained.
- HTTPS tests use File Bridge receiver handler and Go httptest, not official LocalSend.
