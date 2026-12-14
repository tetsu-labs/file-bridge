# RC18d test results
- go test ./...: PASS
- go test -race -run 'TestLSScan|TestLSTLS|TestLSNoDowngrade' ./...: PASS
- go vet ./...: PASS
- Windows amd64 cross-build: PASS
- Candidate deduplication, public IP rejection, malformed TLS fingerprint rejection, registration callback and upload endpoint rejection: unit tested.
- Real multicast on Windows, official LocalSend interoperability, multi-interface routing: not tested.
- Independent fingerprint confirmation remains mandatory. No GUI or automatic transfer.
- Reference: https://github.com/localsend/protocol (v2.2); independent implementation.
