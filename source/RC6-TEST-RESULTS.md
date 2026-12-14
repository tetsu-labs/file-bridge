# RC6 — UI usability and partial English localization

## Changes
- Japanese default and English preview via `/?lang=en`; language links in the header; QR hash cleanup preserves the query. Language switching is blocked on ordinary clicks during active file operations or open dialogs. Switching reloads the page and may reset current pane navigation and selection; server session is not deliberately revoked.
- Explicit static translations and selected dynamic controls, generated using `python generate_english.py`. Server errors, advanced dialogs and some dynamic status messages remain Japanese. No complete localization claim.
- Active pane and selected-item count; keyboard focus restored after checkbox selection; visible focus outline, mobile action buttons at least 44 CSS pixels tall.
- Existing file-operation backend unchanged except HTML language routing.

## Executed on Linux
- Go tests, race detector, go vet, native build and Windows amd64 cross-build: PASS (rc6-go.log).
- Five Node regression scripts: PASS (rc6-js.log).
- Both inline JavaScript files: node --check PASS.
- HTTP language routes (default, English, Japanese, invalid fallback), unique identical IDs and CSP: PASS (rc6-language.log).
- Existing HTTP integration: PASS (rc6-http.log).
- Playwright mobile smoke attempt: BLOCKED by net::ERR_BLOCKED_BY_ADMINISTRATOR. Not an actual UI pass; focus and touch behavior not rendered/tested.

## Remaining release gates
- Physical Windows and iPhone, actual UI and competitor task comparison, complete English localization, 24h soak, 10 GiB transfer, disk-full fault injection, full security audit. None marked passed. No new throughput or memory claims. Not approved for stable public release.
