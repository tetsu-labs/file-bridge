# File Bridge

Local file transfer and file management between Windows and iPhone, using a browser over a trusted private LAN.

**Status: RC35 development preview — source available, not a stable release.** Actual Windows/iPhone device acceptance, continuous 72-hour testing, independent security review and distribution approval remain pending.

[日本語](#日本語) · [Test evidence](RC35-ACCEPTANCE.md) · [Security](SECURITY.md) · [Licensing](LICENSING.md)

## Features

- Browser-based file transfer without a dedicated iPhone app.
- Resumable uploads with chunk and whole-file SHA-256 verification; collision-safe file names.
- File management, previews, search, explicitly registered shared folders and read-only sharing.
- Optional HTTPS, device pairing and access controls.
- Trash restore integrity checks and diagnostic operation journals.
- Windows tray launcher and side-by-side installer updates.

## Build and evaluate

Use a currently supported, patched Go toolchain. The module declares Go 1.23 as its language minimum, not a distribution security recommendation.

```powershell
cd source
go build -trimpath -o iPhoneFileBridge.exe .
go test -count=1 ./...
go vet ./...
.\iPhoneFileBridge.exe -no-browser -dir "$env:TEMP\FileBridgeTest"
```

Create the disposable test directory first. Open the loopback URL printed by the program and authenticate using its local instructions. Use synthetic files only. Connect a test phone on the same trusted private network. Do not expose this server to the internet. HTTP does not encrypt traffic; optional HTTPS requires a correctly trusted certificate. Do not bypass certificate or operating-system security warnings.

## Verification evidence

| Check | Observed result |
| --- | --- |
| Native Windows regression, Linux race tests, Windows build, vulnerability gate | [Passed](https://github.com/tetsu-labs/file-bridge/actions/runs/49304771084) |
| 10 GiB transfer and separate 100 interruption/restart cycles per OS | [Passed on Windows and Linux runners](https://github.com/tetsu-labs/file-bridge/actions/runs/49309161215) |
| Installer install/update/uninstall and sentinel retention | [Passed on Windows runner](https://github.com/tetsu-labs/file-bridge/actions/runs/49310266565) |
| Linux read-only HTTP soak | [53,755 requests over 600.02 seconds](https://github.com/tetsu-labs/file-bridge/actions/runs/49312157358) |

These tests concern the recorded RC35 product baseline, not all future commits. Loopback throughput is not Wi-Fi throughput. A clean known-vulnerability scan is not a security guarantee. No actual iPhone device, 72-hour continuous soak or physical power-loss acceptance is claimed. See [acceptance evidence](RC35-ACCEPTANCE.md).

## Architecture

```mermaid
flowchart LR
    A["iPhone Safari"] -->|"Private LAN / HTTP(S)"| B["Go HTTP server"]
    C["Windows browser / localhost"] --> B
    B --> D["Authentication and path / role checks"]
    D --> E["Transfer and file operations"]
    E --> F["Dedicated transfer root / approved shares"]
    E --> G["Integrity checks and diagnostic journal"]
```

## Distribution and license

No stable executable release is approved. Historical candidate builds are for evaluation only. Third-party notices are in [licenses/](licenses/); the project's own open-source license has not yet been finalized. Public access to this repository is not itself a grant of redistribution rights.

## 日本語

File Bridgeは、Windows PCとiPhoneのSafariを信頼できるローカルネットワークで接続するファイル転送・管理アプリです。iPhoneへの専用アプリの導入は不要です。

主な機能：中断後の再開、SHA-256整合性確認、同名回避、共有フォルダー、閲覧・検索、認証、任意のHTTPS、ごみ箱復元時の整合性確認。

現在はRC35開発候補版です。Windows・Linuxの自動試験、10 GiB転送、各OSで100回の切断・再起動、Windowsインストーラー、10分耐久試験は合格済みです。実機iPhone、72時間耐久、独立監査、正式配布は未完了です。

評価時は上記のビルド手順を使用し、専用の試験フォルダーと合成データで操作してください。重要ファイルは独立したバックアップを用意し、HTTPを公衆Wi-Fiやインターネットに公開しないでください。

- [検証記録・実機試験手順](RC35-ACCEPTANCE.md)
- [インストーラーの過去の設計資料](INSTALL-RC27.md)
- [旧版からの詳細な開発記録](source/README.md)（歴史的記録。現行説明を優先）
- [セキュリティ方針](SECURITY.md)
- [ライセンス確認状況](LICENSING.md)

開発用ソースの一般公開と、正式なフリーソフト配布は別の工程です。
