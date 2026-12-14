# RC25 CI setup (private repository)
This source-only import is based on RC24. No new production executable is provided. Existing Go 1.23.2 binaries are not approved for release.

Import into the existing private repository using Git on Windows (PowerShell). Extract this ZIP to a separate directory, then:

```powershell
git clone https://github.com/tetsu-labs/file-bridge.git
cd file-bridge
$src = Read-Host 'Full path to the extracted RC25 source directory'
Copy-Item -LiteralPath (Join-Path $src 'source') -Destination . -Recurse -Force
Copy-Item -LiteralPath (Join-Path $src 'licenses') -Destination . -Recurse -Force
Get-ChildItem -LiteralPath $src -File | Where-Object { $_.Extension -in '.ps1','.cmd' } | Copy-Item -Destination .
Copy-Item -LiteralPath (Join-Path $src 'README.md') -Destination README.md -Force
Copy-Item -LiteralPath (Join-Path $src 'CI-SETUP.md') -Destination CI-SETUP.md -Force
git add source licenses README.md CI-SETUP.md *.ps1 *.cmd
git status --short
git commit -m 'Import RC24 source and RC25 CI support'
git push origin main
```

Review staged files before committing. Do not commit private keys, user settings or transfer files. The workflow is already in GitHub; local ZIP includes its copy for reference. Actions runs on source changes or manually. Download candidate artifact only after success. Do not distribute until Windows/iOS runtime checks and license audit pass. Go baseline in release_gate.py is dated and must be refreshed before release. Action major tags and govulncheck latest are mutable; pin verified versions for a reproducible production release.
