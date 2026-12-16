# RC12: mobile-first UI
Independent implementation inspired by FileBrowser Quantum (Apache-2.0) and Lanlord (MIT). No competitor source or assets imported. Existing Go backend unchanged. Mobile sticky bottom navigation, safe-area spacing, labeled pane tabs with busy guard, larger authorized-location buttons. Local-only endpoints remain local-only. Existing desktop dual panes retained. No new dependencies.

Verified: Go tests, go vet, JS syntax (both languages), seven existing JS test scripts, new mobile-tab logic test, HTTP language routes and integration test, Windows x64 cross-build. Browser rendering, iPhone Safari and Windows runtime not tested. No new PWA, device discovery, permissions, indexing, or transfer protocol implementation.
PASS: 4 language routes, fallback, unique matching IDs, security headers
PASS: clipboard, batch copy/move/rename/delete, ZIP contents, invalid paths
PASS: login, CSRF, listing, upload integrity, duplicate names, range download, rename, delete, path confinement, root settings, QR access control, thumbnail dimensions, media allowlist, preview, video range
