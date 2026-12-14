# RC9 verification
- Added local-only regular file rename and recursive folder copy, including shared/transfer destinations.
- Go tests (including TestRC9LocalRenameAndTree), go vet, six existing JavaScript test scripts, HTTP integration, race detector and Windows amd64 cross-build passed.
- Rename refuses existing names and invalid paths. Folder copy preserves empty directories and refuses an existing destination or copying into itself. Partial copies may remain after failure; source is retained.
- Local move, delete/restore, directory rename, saved pane locations, full gesture integration and native Windows/iPhone verification are not included. External process races and NTFS metadata preservation are not guaranteed.
