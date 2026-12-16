# RC16 media performance
Based on RC15 source in its distributed ZIP. Independent implementation inspired by copyparty (https://github.com/9001/copyparty); no copyparty code copied. FFmpeg is optional, operator-installed, not distributed.

- Existing image thumbnail/list/grid/lazy-loading mechanisms retained; new 512px grid request and server JPEG cache (256px default), video thumbnails in list/grid via optional FFmpeg, including dual shared panes.
- Cache lives in config directory media-cache-v1; key includes resolved path, size, nanosecond mtime and edge. Seven-day generation age, 512 MiB / 20,000 entry target limit, oldest-generation eviction on write, temporary-file publish; no scheduled cleanup. Config directory is excluded from remote shares by existing checks. Original authorization/path resolution and file validation precede cache lookup. Browser no-store policy unchanged.
- Server video extraction: input from opened file via pipe, max 128 MiB input, 12s process timeout, two shared decoding slots. Some MP4/MOV with trailing metadata or large headers will not work; icon fallback, no browser-side full video fetch for thumbnail. Existing video playback uses Range, unchanged. WebP and HEIF without engine may still send original image.
- Cache metadata is not a content hash: same-size/same-mtime replacement may yield stale cache; deletion blocks access via original path, old thumbnail remains on disk until expiry/eviction/manual deletion. Cache contains private derived images. Quit application and delete media-cache-v1 to clear. Single-server assumption; no cross-process locking. Full cache eviction scan on writes, not a scalable persistent DB. No native iOS tests, browser interaction tests, 10k images or cache-full stress test, no measured seek improvement.

## Actual test results (Linux)
- go test ./... PASS; go test -race ./... PASS; go vet ./... PASS.
- RC16 tests: cache across app instances, 256/512px, changed mtime and deletion, expiry/cleanup, generated MP4 video JPEG and Range 206 PASS.
- Single synthetic 1200x600 JPEG: cold 6.214063 ms, cached 0.053621 ms, output 1108 bytes (direct handler, not LAN or phone). Not a representative benchmark.
- Existing JS test scripts (8), both embedded page JS syntax checks PASS; HTTP integration PASS.
- Windows amd64 cross-build PASS; actual Windows launch and Safari/iPhone use untested.
