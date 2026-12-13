# RC23 durability verification
Base RC22; production code and Windows EXE unchanged. Added storage failure and corrupt-resume tests, adapted HTTP interrupted transfer harness and fixed soak login for RC20+.

Executed on Linux amd64: 404 MiB, 100 incomplete HTTP bodies and process kills/restarts, offsets checked before/after each restart; SHA-256 source/disk/download identical. Upload+verify 17.425s, download 0.963s. Capacity preflight HTTP 507 and original-file preservation on /dev/shm passed; corrupt staged upload HTTP 422, no publication, discard/retry passed. Short 5s idle sample: RSS 7.84 MiB, CPU 0.20% of one core. 10.05s load: 850 requests, peak sampled RSS 13.77 MiB, original fixture unchanged. 100,000 entries: cold no-match search 6.0193s, cached 4.0368ms, usage 3.8946s. Go suite, 10 JS scripts, go vet, Python syntax checks and ZIP integrity passed.

Not executed: 10 GiB, 72 hours, write-time ENOSPC, power loss, real Windows/iOS/Wi-Fi, RC23 race detector. Full source import remains pending. Reproduce with test_rc23_transfer.py and test_rc2_soak.py from local RC23 package. ZIP SHA256: 0db4371b79499ccb0e92940b938d069a15dab89277a8d42993f96fcc81c52f20.
