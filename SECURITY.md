# Security policy / セキュリティ方針

RC35 is a development preview, not an approved stable release. Use only on a trusted private LAN, with a dedicated test directory, independent backups and a patched Go toolchain. Do not port-forward the server or expose it to the public internet. HTTP is plaintext. Verify the intended certificate when using HTTPS.

Report suspected vulnerabilities privately using GitHub private vulnerability reporting if enabled; otherwise do not post exploit details, credentials, pairing codes, private paths or personal files in public issues. The repository owner must arrange a private reporting channel before stable distribution. No response-time SLA is promised.

Include affected commit, OS, expected/observed behavior and a minimal synthetic reproduction. Never test other users' systems without permission.

Known limits: independent review, actual Windows/iPhone device acceptance, sustained 72-hour tests, physical disk-full/power-loss behavior and publisher signing are pending. SHA-256 detects data differences, not publisher authenticity. Prior CI results are recorded in RC35-ACCEPTANCE.md; they do not guarantee safety of all configurations.

日本語：脆弱性の詳細・認証情報・個人ファイルは公開Issueに掲載しないでください。信頼できるLANと試験用フォルダーのみで評価し、重要データは独立してバックアップしてください。
