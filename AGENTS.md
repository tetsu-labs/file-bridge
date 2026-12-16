# File Bridge — release-candidate handoff

## Baseline
Use chat/rc35-acceptance-final, not main or rc31-source. Product baseline 666a3b1ee15d165167bc67a1071a337d25b5d409; acceptance consolidation 550282e605428e5c2d003b6a154e9f8c65494531. Preserve existing branches and history. Inspect newer commits and open PRs before editing. Use a separate working branch and PR targeting the current acceptance branch. No public release or visibility change without explicit owner approval.

## Evidence
Read RC35-ACCEPTANCE.md and prior RC reports. Integrated quality CI 49304771084 passed native Windows tests, Linux race tests, vet, build and vulnerability checks (Go 1.27.5 at test time). Large transfer CI 49309161215 passed 10 GiB and 100 interruption/restart cycles on each OS. Installer CI 49310266565 passed install/update/uninstall and sentinel retention. Linux soak CI 49312157358 passed 600.02 seconds, 53,755 requests; RSS 9.12/15.12/15.66 MiB first/last/peak; fixture unchanged. All are bounded hosted-runner tests, not physical device acceptance. Consolidated branch has no production source changes relative to the tested product baseline.

## Priorities
1. Freeze features. Review security and data preservation, especially authorization, filesystem races, native Windows reparse/alias behavior, trash integrity downgrade, uncertain journal state and release packaging. Reproduce real defects in isolated fixtures, fix only confirmed defects; distinguish audit findings from verified bugs.
2. Actual Windows/iPhone LAN and HTTPS acceptance, tray operation and real user workflow using synthetic data. Continuous 72h soak remains outstanding. Existing read-only soak is not proof of write endurance or no leaks. Physical power loss, disk-full behavior and independent audit are not established.
3. Review licensing, package contents and publisher authenticity. Verify current supported Go patch and vulnerability database before distribution. No signing claim without actual evidence.
4. Use existing tests locally (WSL/Windows) where available. Batch changes; avoid redundant hosted CI and long paid jobs. Do not disable gates or treat skipped checks as success. Run final combined checks when product or packaging changes warrant them.
5. Record exact commit, commands, actual outcomes and blockers. No fabricated pass, release approval, or user data. Never test unauthorized external targets.

## Engineering
Keep safe defaults and no unexpected overwrite. Use temporary generated files only; never fill host disks. No automatic replay of ambiguous journal intents. Maintain regression coverage. Do not force-push, bypass release checks, or expose secrets. Prior reports and import manifest are historical snapshots. Review current source and test evidence, not just reports.
