# RC18 verification
- `go test ./...`: PASS (including new LocalSend receiver test)
- `go vet ./...`: PASS
- `go test -race -run TestLocalSendReceive ./...`: PASS
- Windows amd64 cross-build: PASS
- Receiver tests: missing PIN, path traversal, invalid token, checksum mismatch, successful publication, replay rejection, no overwrite.
- Not tested: actual LocalSend client, Windows firewall, multicast across physical LAN, large-file transfer, UI. HTTP only, receive only, independent explicit opt-in mode. PIN authorizes a session, not a manual per-transfer approval. No source copied; protocol reference https://github.com/localsend/protocol.
