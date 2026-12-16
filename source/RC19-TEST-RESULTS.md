# RC19 — Data integrity and recovery

Base: RC18e archive. No third-party code or dependencies added.
- Stage directory copies in `.ifb-upload-tree-*` in destination parent; publish only after copy succeeds, using atomic no-replace rename. Retain failed staging trees for manual recovery. The original source is not removed by copy.
- Use no-replace rename for shared/root rename, trash/restore, directory move, archive extraction, and media output publication. Windows MoveFile; Linux renameat2 RENAME_NOREPLACE (amd64 tested; arm64/riscv64/loong64 not tested). Other platforms fail closed. Local drive-specific paths retain existing behavior.
- Keep previously published processing outputs when a later publication fails; report partial success rather than deleting names that another process could have replaced.
- Recovery scan lists interrupted directory staging roots as kind=directory, bytes=0 (not measured), and file candidates as kind=file. Never auto-delete. Stop all instances and inspect before manually recovering or deleting candidates. Scan each share independently.
- Fixed gesture test scope to exclude unrelated LocalSend GUI initialization (preexisting test harness issue).

## Executed in Linux amd64
- Go tests: 66 PASS, 2 SKIP (Windows-only directory trash, opt-in large tree). No failures. Cross-filesystem test enabled with IFB_TEST_OTHER_FS=/dev/shm.
- New tests: existing file/directory no-replace, forced process termination mid-directory-copy, source preservation, recovery listing, retry.
- Go race detector: PASS; go vet: PASS.
- Eight JavaScript test scripts: PASS.
- Windows amd64 cross-build: PASS, PE32+ x86-64.

## Limits
Not a filesystem snapshot or a full crash-consistent transaction. External edits during tree copy, power loss, path/symlink races, NTFS ACL/ADS and Windows runtime behavior are not fully verified. Failed stages consume space until manually reviewed. Full browser/Windows/iPhone testing and 72h/10GB tests remain. No automatic restart/resume of directory copies. Do not use on irreplaceable data without independent backup.
