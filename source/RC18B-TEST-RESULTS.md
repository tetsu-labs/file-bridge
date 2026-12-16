# RC18b test results
- go test ./...: PASS (Linux; includes HTTP loopback round trip between independent sender and existing receiver, normal and empty file, incorrect PIN, public IP rejection).
- go vet ./...: PASS.
- go test -race -run 'TestLS|TestLocalSend' ./...: PASS.
- Windows amd64 cross build: PASS.
- Reference: https://github.com/localsend/protocol (v2.2; independent implementation, no copied code or new dependencies).
- Not tested: actual Windows/iOS/Android LocalSend, throughput, HTTPS, discovery in sender mode, GUI, large-file stress. HTTP only, explicit IP, manual CLI, no automatic retries. PIN may remain in command history. Source file mutation may be detected after receiver has accepted data; use stable files. Partial success possible; check receiver.
