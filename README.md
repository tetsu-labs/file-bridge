# iPhone File Bridge v1.0 RC18c

## RC18c: LocalSend HTTPS
HTTPS is the default for LocalSend CLI send/receive. Receiver displays an ephemeral SHA-256 certificate fingerprint and PIN. Verify the fingerprint out of band before sending. `-localsend-fingerprint` is mandatory for HTTPS send; `-localsend-http` explicitly enables legacy plaintext mode. No automatic downgrade. Official LocalSend client interoperability remains untested. Older LocalSend instructions below are superseded where inconsistent.

LocalSend送信（HTTP・CLI試験版）: `iPhoneFileBridge.exe -localsend-send 192.168.1.20:53317 -localsend-pin 123456 "C:\path\a.txt" "C:\path\b.jpg"`。PIN不要の受信先ではフラグ省略可。受信側の暗号化を無効にした信頼できるLANでのみ試験してください。PINはコマンド履歴等に残る場合があります。送信先はIPを明示し、ファイルを明示指定。受信側が承認したファイルのみ送信。送信側の自動発見、HTTPS、GUI、実機相互運用は未対応。

# iPhone File Bridge v1.0 RC8

RC8: PC本体専用の通常ファイル一覧・保存・コピー・フォルダー作成、左右の表示位置交換、ファイル管理パネル全画面、ボリューム名・クイックアクセスを追加。LAN側は従来の許可済み共有のみ。ローカル専用の削除・移動・改名・再帰コピーは未対応。詳細は RC8-TEST-RESULTS.md。

RC7: ストレージ中心の初期画面。左はストレージ一覧、右は転送フォルダー。Windows本体（localhost）では論理ドライブと取得可能な容量を表示し、固定・リムーバブル・RAMドライブのフォルダー階層を参照できます。ファイル操作は転送先または明示的に登録した共有フォルダーで行います。全ドライブをLANに公開しません。共有登録すると認証済みLANクライアントからアクセス可能になるので、必要なフォルダーのみ登録してください。スマホ側の左は許可済みの共有フォルダーと転送先です。両ペインにホームボタンを追加。Windows実機での列挙・USB着脱・操作性は未検証です。詳細は RC7-TEST-RESULTS.md（配布ZIPでは source/）。

RC6: 日英切り替え（英語は部分対応）、選択件数表示、キーボードフォーカス改善。言語変更で画面を再読み込みします。実機・24時間耐久試験・完全な英語化は未完了。詳細: RC6-TEST-RESULTS.md（配布ZIPでは source/）。

RC5: UI刷新版。テーマ（自動・ライト・ダーク）、ファイル一覧、ツールバー、モバイル操作のスタイルを更新。バックエンド変更なし。ブラウザー実画面・実機未検証。詳細: RC5-TEST-RESULTS.md（配布ZIPでは source/）。


RC4: サーバー停止後、`iPhoneFileBridge.exe -recovery-scan -dir "C:\対象フォルダー"` でコピー用一時ファイル候補をJSON出力します。候補は自動削除しません。登録済み共有先は個別に指定してください。詳細は source/RC4-TEST-RESULTS.md（ソース内では RC4-TEST-RESULTS.md）。

異常終了検証・復旧候補検出版。詳細は RC3-TEST-RESULTS.md（source内）。正式版ではありません。

RC3ではファイル移動時、検証済みコピーの作成後に元データをアプリのごみ箱へ移動します。異なるファイルシステム間のフォルダー移動も同様です。移動後の元データがごみ箱容量を消費する点に注意してください。コピー失敗時には不完全なフォルダーが残る場合があります。


Windows 11 (x64) と iPhone のローカルファイルマネージャー・転送アプリ。Windows 側の実行ファイルが HTTP サーバーを起動し、iPhone の Safari から接続します。

## 使い方
1. ZIP を展開し、`iPhoneFileBridge.exe` をダブルクリックする。追加ランタイムは不要。
2. Windows のブラウザーが開く。開かない場合は実行画面の Windows URL（通常 `http://127.0.0.1:8765`）を手動で開き、8桁の接続コードを入力する。
3. iPhone と PC を同じ信頼できる Wi-Fi / LAN に接続する。
4. Windows のブラウザーに表示された QR コードを iPhone の標準カメラで読み取り、表示されたリンクを開く。認証コードも自動入力されます。複数の LAN IP がある場合は接続先ネットワークを切り替える。手動接続も従来どおり可能。
5. 「ファイル・写真を選択」を押し、写真ライブラリやファイルから選択して転送する。既定の保存先は `%USERPROFILE%\Downloads\iPhoneTransfer`。Windows の画面で絶対パスを指定して変更できる。
6. 終了時には実行画面を閉じる（または Ctrl+C）。

## 機能
- Windows側でオフライン生成する接続QRコード（認証コード付き・外部サービス不要）
- 複数ファイルの順次アップロード、進捗・速度表示、中止
- 同名ファイルの自動連番、途中データを通常の一覧に表示しない
- ファイル名検索、フォルダー作成・移動（フォルダー間の閲覧）、改名、削除、ダウンロード（PC→iPhone も可能）
- 保存先設定、接続コード認証、8回の失敗で5分間のIP単位制限
- 一ファイル20 GiBのサーバー上限（端末・空き容量・通信の制約は別）

## 注意点
- QR コードには認証コードが含まれ、アプリを終了するまで利用できるため、画像の共有や公開は避けてください。QR は認証済みの Windows ローカルブラウザーのみ表示できます。
- HTTP は暗号化されません。公衆 Wi-Fi・インターネット公開・ポート転送は避けてください。Windows ファイアウォールは信頼済みのプライベートネットワークだけに許可してください。
- 接続済み端末は指定フォルダー内を閲覧、改名、削除できます。専用フォルダーを指定してください。通常の転送フォルダーの削除は専用ごみ箱に移動します。共有フォルダーも専用ごみ箱に対応します。
- iPhone のアプリ内部データ、システム全体、iCloudの未ダウンロード項目への無制限アクセスはできません。iOS の選択画面に表示され、読み取り可能なファイルが対象です。写真選択時に iOS が形式を変換する場合があります。
- 転送中は Safari を前面に保ち、画面ロックを避けてください。再開対応アップロードでは同じファイルと保存先を選び直して再開できます。強制終了時は `.ifb-upload-*` が残ることがあります（終了後に手動削除可能）。
- 未署名の自作 EXE です。SmartScreen に警告される可能性があります。ソースから自分でビルドすることもできます。保護機能全体を無効にしないでください。
- IPv4 LAN 専用。IPアドレスの変更後は再起動してください。ルーターの端末分離、VPN、ファイアウォールで接続が遮断される場合があります。

## トラブル対処
- 接続できない: 同じネットワーク、IPアドレス、プライベートネットワーク向けのファイアウォール許可、端末分離設定を確認。VPNを利用している場合はLANアクセス設定を確認。
- ポート競合: コマンドプロンプトから `iPhoneFileBridge.exe -port 8766` を実行。
- 保存できない: 空き容量、書き込み権限、ファイル名を確認。
- 設定で指定したフォルダーが利用できなくなった: `iPhoneFileBridge.exe -dir "%USERPROFILE%\Downloads\iPhoneTransfer"` を実行して画面から再設定。

## ソースからビルド・検証
Go 1.23 以降。外部ライブラリなし。
```
go build -trimpath -ldflags="-s -w" -o iPhoneFileBridge.exe .
go vet ./...
python test_integration.py ./iPhoneFileBridge.exe
```
同梱のテストは Python 3 の標準ライブラリのみ使用。
今回の検証: Linux ネイティブビルド・HTTP 統合テスト・Go vet・JavaScript 構文検査・Windows x64 クロスビルド。Windows 11 / 実機 iPhone での起動および Safari のファイル選択は未検証。

## v0.3.0 サムネイル・プレビュー
- サムネイル／一覧の切り替え（端末ごとに記憶）、画像・動画の拡大プレビュー。
- JPEG / PNG / GIF はサーバーで最大256pxのJPEGを生成（GIFは先頭フレーム）。64MiB・5000万画素まで。EXIF回転情報は現版の縮小画像に反映されません。
- WebP / HEIC / HEIF は64MiB以下の元画像をブラウザーが直接表示する方式。HEIC/HEIFはブラウザーやOSの対応次第で表示できず、非対応時はアイコンに戻ります。
- MP4 / MOV / M4V / WebM はブラウザーがデコードできる場合にフレームを抽出。動画処理は同時2本まで、表示付近のみ。非対応コーデック・タイムアウト時は動画アイコンを表示。元ファイルの保存は形式を問わず可能。
- サムネイルはディスクに保存しません。プレビューは同じ認証・保存先制限を適用し、SVGやHTMLをインライン配信しません。

v0.3.0 検証結果: LinuxネイティブのHTTP統合テスト（認証、QR、転送、縮小画像の寸法、原画像プレビュー、形式制限、動画のRange配信）、Go vet、JavaScript構文検査、Windows x64クロスビルドは成功。ChromiumによるUIテストは環境のローカルページ閲覧制限（ERR_BLOCKED_BY_ADMINISTRATOR）により未完了。`test_media.py` は別環境で実行可能な任意のUI試験です（Python Playwright、Pillow、Chromium、ffmpegが必要）。Windows 11・iPhone実機、動画フレーム描画、HEIC表示は未確認。

## v0.4.0
- テキスト共有：送信・受信・手動コピー。最大16KB、サーバー終了時消去。自動OSクリップボード同期ではありません。
- 通常ファイルの一括コピー・移動・接頭辞追加・完全削除（最大500件、部分成功あり）。フォルダーは対象外。同名コピー・移動は自動改名。
- 選択したファイルをZIPにまとめて保存・ダウンロード。ZIP解凍は未実装。
- HTTP通信のため信頼できるLAN限定。Windows/iPhone実機のUI動作は未検証。

## v0.5.0
- ブラウザーからのアップロードは4 MiB単位の再開可能転送。送信前に全体SHA-256を計算し、チャンクごとに検証、最後に保存側で全体を再計算する。
- 中断・アプリ再起動後は、同じ内容・名前のファイルと同じ保存フォルダーを選び直す。中断データを破棄する選択も可能。
- 一時ファイル `.ifb-upload-resume-*` は一覧に表示しない。不要なものは転送停止中にWindows側で削除できる。自動期限切れ削除なし。最終応答が失われた場合は保存済みか一覧で確認すること。
- Windows→iPhoneは従来のHTTP Range対応のみ。Safariのダウンロード再開・受信側SHA-256確認は未保証。旧アップロードAPIは互換用に維持しSHA-256検証対象外。
- HTTPは暗号化されない。SHA-256はデータ一致の検査であり、通信相手の真正性を保証しない。信頼できるLAN専用。
- Linux HTTP統合テスト・Node SHA-256比較・構文検査・Go vet実施。実機未検証、ブラウザ自動試験は環境のローカルアクセス制限で未完了。

## v0.6.0
- ZIPの「解凍」で同じ場所に新規フォルダーを生成。元ZIPは保持。最大10,000項目、展開合計20 GiB。暗号化ZIP非対応。パス逸脱・リンク・予約名を拒否し、失敗時は仮フォルダーを削除。
- JPEG変換: JPEG/PNG/GIFの先頭フレームをWindows側で変換。最大辺64〜4096px、品質1〜100、拡大なし。元画像を保持し別名保存。透過は白、EXIF等メタデータは保持しない。サーバー変換はEXIF回転補正なし、最近傍縮小。入力64 MiB・5000万画素上限。
- HEIC/HEIF/WebPはブラウザーがデコードできる場合のみCanvasでJPEG変換して再アップロード。独立HEICデコーダーなし。実機未検証。
- テスト: python test_tools.py /path/to/binary。Linux HTTP統合・再開・新機能テスト、go vet、JS構文、Windows x64クロスビルド成功。Chromiumは管理ポリシーでlocalhost表示が拒否されたため画面テスト未完了。Windows/iPhone実機未試験。

## v0.7.0 — PDF・OCR・動画処理
WindowsのPATHに信頼できる配布元から導入した以下の実行ファイルが必要です。EXEには同梱しません。従来機能は追加ソフトなしで使用可能です。
- Poppler: pdfunite.exe / pdfseparate.exe（PDF結合・ページ単位分割）
- Tesseract OCR: tesseract.exe、eng/jpn言語データ（画像からTXT抽出）
- FFmpeg: ffmpeg.exe（libx264/AAC対応版、MP4変換、CRF18〜35）
公式プロジェクト: https://poppler.freedesktop.org/ / https://github.com/tesseract-ocr/tesseract / https://ffmpeg.org/download.html
導入後にアプリを再起動し、ファイル管理の「エンジン確認」を押してください。存在確認のみで、バージョン・コーデック・言語データの完全性は確認しません。
対象ファイルを選択して各処理ボタンを押すと、最初の選択ファイルのフォルダーに別名保存します。PDF結合は選択順。分割は指定範囲を1ページずつ保存。OCRは画像のみ。動画は最初の映像・音声トラックを変換し、字幕等は保持しません。HDR色変換や容量保証なし。50ファイルまで、分割1000ページまで。処理は最大30分、処理中は他の変更操作が待機する場合があります。出力のディスク容量上限は未実装。元ファイルを保持し、失敗時は作業ファイルを削除します。信頼できるファイル・LANだけで使ってください。外部エンジンの脆弱性対策は利用者による更新が必要です。
検証: Linux上のHTTP統合試験でPDF結合・分割、英語OCR、MOV→H.264 MP4、認証、範囲外分割失敗、元ファイルSHA-256一致を確認。Windows/iPhone実機、日本語OCR精度、長時間・大容量変換、ブラウザー画面は未確認（画面試験は環境制限）。

## v0.8.0 — 共有フォルダー
PCのローカル画面から既存の絶対パスを登録する。初期値は読み取り専用。共有名を選択して閲覧・ダウンロード、書込可能ならアップロード、共有間の通常ファイルのコピー・移動が可能。設定は folder.txt.shares.json に保存。お気に入りはブラウザーごとに1件保存。名前・容量・更新日時でソート可能。NASはWindowsでアクセス可能なUNCパスまたは割当ドライブを利用する設計（実機未検証）。SFTPネイティブ接続は未実装。共有パネルでは転送再開・SHA-256検証・一括加工は未対応。メイン転送フォルダーの既存機能は維持。HTTPのみのため信頼できるLANで利用し、機密フォルダーは登録しないこと。共有先をOS側で変更する場合は登録解除してから行うこと。
検証: go test, go vet, JavaScript構文検査、HTTP回帰試験。ブラウザーは管理ポリシーでローカル接続拒否、Windows/iPhone/NAS実機未検証。

## v0.9.0 (partial milestone)
- Shared-folder uploads now use the existing resumable SHA-256 protocol; read-only shares reject it. Existing direct upload API remains available.
- Verified transfer history: last 100 completed resumable uploads, in memory only; local PC access only. Not a tamper-proof audit log.
- SFTP, automatic routing, Immich API, temporary-file cleanup and HTTPS remain unimplemented. Windows/iPhone/NAS device tests remain outstanding.
- TestShareResume verifies shared destination, permission refusal, split upload and history.

## v0.9.1: HTTPS (optional) and persistent verification history

Start with a PEM certificate and matching private key:

```powershell
.\iPhoneFileBridge.exe -tls-cert C:\certs\bridge.pem -tls-key C:\certs\bridge-key.pem
```

TLS 1.2 or newer; no HTTP fallback in this mode. The certificate must include the actual LAN IP and 127.0.0.1 in its subject alternative names and be trusted by Windows and iPhone. Do not bypass certificate warnings. No certificate or private key is bundled. With no TLS arguments, the old HTTP mode remains available on a trusted private LAN only. QR and origin checks follow the selected scheme. Cookies have Secure in HTTPS mode; browser cookie max-age is 8 hours, not server-side session expiration.

Verified resumable upload history (up to 1000 entries) is saved in the existing application config folder (`folder.txt.history.json`), atomically replaced after a successful verified upload. Windows-local authenticated history UI exports JSON. This is not a cryptographically signed audit log; filenames and hashes can be sensitive. Storage failures appear in the history panel and server log. Prior in-memory history cannot be recovered. No automatic deletion or SFTP/Immich integration has been added. Tests: Go unit tests, go vet, Node syntax, HTTP integration/resume/tools/processing, and trusted local TLS handshake passed; browser test blocked by administrator policy; Windows/iPhone physical tests not performed.

## v0.9.2: Recycle bin and stale upload cleanup
Single and batch deletion in the main transfer root move items into `.ifb-trash` on the same filesystem. Empty directories only; restore refuses existing destination names or missing parent folders. The bin is persistent, per root, and accessible to authenticated clients. There is no automatic purge or quota. Shared-folder moves retain their previous behavior. From the PC browser only, manually remove resumable upload fragments older than seven days in the currently open main-root folder (not recursive); this permanently discards resumability. Back up important files independently. Windows/iPhone live testing remains outstanding.

## v0.9.3 自動処理レシピ
PC本体のブラウザーで自動処理を有効にし、分類・接頭辞・JPEG変換・最大辺・品質を設定して保存。初期状態は無効。SHA-256検証済みの再開対応アップロード（メイン・書込可能共有先）に適用し、転送先直下の Processed フォルダーに加工コピーを作成。元ファイルは保持。同名は自動改名。処理失敗は履歴と画面に通知し、転送成功とは区別する。分類は拡張子ベース。JPEG/PNG/GIFの変換をサポートし、GIFは先頭フレームのみ。HEIC/WebPのサーバー側変換は未対応。EXIF回転補正なし。通常の非再開APIアップロードには適用しない。同期処理のため大容量ファイルの処理中は他のファイル操作が待機する。ディスク容量は元ファイルとコピーの両方が必要。設定はPC側の設定ディレクトリに保存され、転送履歴に処理結果を含む。
検証: Go全ユニットテスト、go vet、JavaScript構文検査、Windows amd64クロスビルド。Windows/iPhone実機およびブラウザー操作は未検証。

## v0.9.4
- 一括形式検査（最大50件）。先頭512バイトのシグネチャによる推定。未知形式はunknown。マルウェア検査ではない。
- JPEG/PNGを選択し「メタデータ除去JPEG」で品質95のJPEGコピーを生成。元ファイル保持、同名回避、解像度維持。EXIF/GPS等の元メタデータを引き継がない。透明部分は白、EXIF回転・ICC未対応、非可逆変換。HEIC未対応。
- 再開転送の完了時に形式検査を実施。不一致は警告し、自動レシピを停止するが元ファイルは保存する。履歴にも記録。通常アップロードのAPIにも検査結果を追加（画面警告は再開転送経路のみ）。
- 一括検査・除去はメインフォルダー対象。Windows/iPhone実機、全HTTP回帰試験は未実施。

## v0.9.5 EC・OCR補助
メインフォルダーでJPEG/PNGを最大50件選択し、EC正方形JPEG（800/1280/2048pxプリセット）、OCR改名コピー、レシートCSVを実行できます。正方形は白い余白を追加し、被写体背景の除去はしません。拡大はせず、元画像は保持します。加工前後の容量を表示します。OCRは既存のTesseractと指定言語データが必要です。改名は最初の認識行を安全な名前に変換したコピーです。CSVは日付・合計候補が一意の場合のみ出力し、全行を要確認とします。会計登録用の確定データではありません。UTF-8 BOM付き。OCR文字列がファイル名になるため個人情報に注意してください。HEIC、PDF OCR、EXIF回転補正、共有先への適用は未対応。Go全13テスト、go vet、JS構文検査、Windowsクロスビルド成功。新APIのHTTP統合試験、OCR実機試験、ブラウザー実機試験は未実施。

## v0.9.6 ネットワーク診断
- PC診断: localhostのみ。インターフェース、CIDR、ローカルTCP、接続候補URL、Windowsの既定IPv4ルートとFirewallプロファイルを取得。PowerShellが失敗した場合はエラーを表示。受信規則の有効性は判定しない。
- 通信速度測定: 認証済みブラウザーからHTTP往復時間5回と4 MiBずつの送受信を測定。実ファイルは生成しない。ICMP遅延・パケットロス・Wi-Fiリンク速度とは異なる。
- JSON/Markdown保存: LANアドレス等を含むため外部共有前に確認する。
- 検証: Goテスト、vet、Windows amd64クロスビルド、JavaScript構文検査。Windows PowerShellの実動作、iPhone、ブラウザー画面、全HTTP回帰試験は未検証。

## v0.9.7
品質改善と試験結果は AUDIT-v0.9.7.md を参照。

## v0.9.8 HEIF/HEIC 対応強化
- Windows側に `heif-dec` または `heif-convert` がある場合は、HEIFをサーバーでデコードし、JPEGサムネイル（最大辺256px）、JPEGプレビュー（最大辺2048px）、JPEG変換、レシピでの変換、メタデータを除いたJPEGコピーを利用できます。元ファイルのダウンロードは変更しません。対象はメイン転送フォルダーの通常ファイル（レシピは従来どおり共有先への検証付きアップロードも対象）。
- デコーダーは同梱していません。未導入時のプレビュー・JPEG変換は従来どおり対応ブラウザーに依存します。エンジン確認はコマンドの存在確認であり、コーデックの動作を保証しません。
- WindowsでMSYS2 UCRT64を導入済みなら、UCRT64シェルで `pacman -S mingw-w64-ucrt-x86_64-libheif` を実行し、WindowsのPATHに `C:\msys64\ucrt64\bin` を追加してアプリを再起動してください。MSYS2のインストール先が異なる場合は読み替えてください。`heif-dec --list-decoders` でHEICデコーダーを確認し、アプリの「エンジン確認」でheifが検出されるか確認します。最新版の信頼できる配布物を利用してください。公式パッケージ: https://packages.msys2.org/packages/mingw-w64-ucrt-x86_64-libheif
- 入力64MiB・出力50MP（中間PNG 256MiB）上限、同時デコード2件、デコーダー25秒制限。libheifのセキュリティ制限は無効化しません。中間データは一時ディレクトリで処理後削除します。外部プロセスの厳密なメモリ・ディスク使用上限やサンドボックスは未実装です。
- 複数画像コレクションは拒否する方式です。Live Photosの統合、HDR/ICCの正確な再現、HEIF回転の実機検証、サムネイルキャッシュ、HEVC圧縮されたiPhone実画像、Windows実機動作は未検証または未対応です。
- 試験: `python test_heif.py ./iPhoneFileBridge.exe`（Pillow、heif-enc、heif-decが必要）。本環境のHEVCエンコーダーが利用不可のため、非圧縮HEIF画像を生成してHEIF経路を検証しました。拡張子.heic/.heifの両方で同じ非圧縮HEIFを使いました。iPhoneのHEVC圧縮HEICの合格を意味しません。

## v0.9.9 転送キューと並列処理

- 同時転送数1〜3（標準2）。メイン/共有フォルダーへのアップロードに対応。
- ファイルごとの進捗、待機、一時停止・再開、全体中止。停止はチャンク境界で反映。
- SHA-256計算済みのファイルは同一ページ内でハッシュ再利用。通信エラー時は最大3回の再試行と受信位置の再照会。
- 同名ファイルは同一キュー内で直列処理。確定処理の結果が不明な場合は自動再送せず、保存先確認を案内。
- 中断データは標準で再利用。チェックボックスと確認により対象データのみ破棄できる。
- 4 MiBチャンクとサーバー側のファイル操作ロックは維持。並列化はファイル単位で、同一ファイルの並列チャンク送信ではない。
- ページを閉じるとキューは失われる。再選択すればサーバーに残る中断データから再開可能。ダウンロードは従来方式。

### 検証結果
- node test_queue.js: PASS（並列上限・同名直列・停止再開・中止・確定不明）
- python test_parallel.py <Linux binary>: PASS（1/2/3並列、各8ファイル、各40 MiB、全ファイル一致・オフセット衝突拒否）
- 参考ローカル測定（1回ずつ）: 1並列 2.437秒、2並列 1.213秒、3並列 0.735秒。ループバック・Python HTTPクライアントによる試験であり、ブラウザーのハッシュ計算やWi-Fiを含まない。
- Goユニットテスト・race・vet、JavaScript構文検査、Windows x64クロスビルド: PASS。
- test_integration.py / test_resume.py / test_processing.py / test_tools.py / test_tls.py / test_heif.py: PASS（キュー導入後のサーバー回帰試験。HEIFは非圧縮サンプル）。
- test_media.py: 環境のブラウザーアクセス制限 (ERR_BLOCKED_BY_ADMINISTRATOR) により未完了。Windows/iPhone実機、CPU・メモリ測定、実Wi-Fi性能、長時間耐久試験は未実施。
- 中断データ破棄チェックボックスは最終版で追加、構文検査と既存Goテストは通過。実ブラウザー上での操作は未検証。


## v0.9.10 フォルダー転送・重複スキップ

- ファイル選択に加え、フォルダー選択ボタンを追加。対応ブラウザーでは選択したフォルダー名と下位階層を維持して、現在のメインまたは書き込み可能な共有先にアップロード。最大32階層・サブパス4096バイト。空フォルダーはブラウザーのファイル選択から取得できないため未対応。フォルダーのドラッグ＆ドロップとダウンロードは未対応。iPhoneのフォルダー選択可否はSafari/iOSおよびファイルプロバイダーに依存し、実機未確認。階層が取得できない場合はZIPまたは通常のファイル選択を案内。
- 「同じ名前・同じ内容のファイルは転送しない」は標準で有効（解除可能）。同一保存先の同名ファイルについてサイズとSHA-256を実データから照合。異名ファイルは対象外。同名異内容は連番を付けて保存。既存の同名ファイルは変更しない。中断データがある場合は再開し、確定時に再照合。重複時はレシピを再実行せず、既存データを保持。
- 受信前の空き容量確認はWindows GetDiskFreeSpaceExW / Linux statfsを使用。ファイル単位の残容量チェック（取得不能時は従来の書き込みエラーに依存）。並列ジョブ全体の容量予約、加工コピー用の容量見積もりは未実装。Windows API実動作は未検証。
- キューに相対パスと重複件数を表示。処理済み容量はスキップ分を含むため実通信量と異なる。
- 新規検証: Go TestFolderDedup、test_folder.py、test_folder_client.js: PASS（階層、再開、重複、同サイズ異内容、権限、パストラバーサル、リンク拒否、空き容量取得、重複時のチャンク送信なし）。容量不足拒否の実測は環境の空き容量が20GiB上限を超えるためSKIP。
- 全18 Goテスト・race・vet・JS構文・キュー単体・Windows x64クロスビルド: PASS。HTTP回帰: test_integration.py、test_resume.py、test_parallel.py、test_processing.py、test_tools.py、test_tls.py、test_heif.py: PASS（Linux実行、HEIFは非圧縮サンプル）。ブラウザー画面試験、Windows/iPhone実機、20GiB、長時間耐久は未実施。
- 既存のHTTP標準設定、HTTPS用証明書別途導入、HEICの外部デコーダー等の制約は継続。


## v0.9.11 接続・認証・HTTPS設定支援

- 接続コードは発行から10分間有効。Windows側の「新しい接続コード・QRを発行」で更新。旧コードは無効になります。既存セッションは維持（最長8時間）。コードは有効期間内は複数回使用できます。
- Windowsのコンソールに `Windows-only recovery code (localhost)` が表示されます。この復旧コードは起動中のみ有効で、Windows自身の localhost / 127.0.0.1 から使用可能。QRには含めません。外部に公開しないでください。
- 接続一覧・個別解除はWindows側のみ。IP、ブラウザー情報、有効期限を表示。端末の物理的な同一性を保証しません。解除後の新しいリクエストは拒否。既に開始された操作は完了する場合があります。ログアウトは各端末から実行可能。
- 設定ディレクトリと重複する保存先・共有先は拒否。過去に登録した重複共有は起動時に無効化。安全な専用フォルダーを使ってください。

### HTTPSの初回設定（Windows PowerShell）

1. File Bridgeを終了し、EXEのあるディレクトリで ` .\iPhoneFileBridge.exe -setup-https ` を実行。生成先は `%APPDATA%\iPhoneFileBridge\tls`。既存ディレクトリには上書きしません。
2. `root.cer` のみを自分のWindowsの信頼されたルート証明機関（現在のユーザー）にインポート。iPhoneにはUSBなど信頼できる経路で同じ `root.cer` を渡し、設定で証明書プロファイルをインストール。設定 → 一般 → 情報 → 証明書信頼設定で当該ルートを完全に信頼する。OSの表示名はバージョンで異なります。自分で生成した証明書のみ信頼してください。`server-key.pem` は絶対に共有しないでください。
3. ` .\iPhoneFileBridge.exe -https ` で起動し、HTTPSのQRを読み取る。証明書エラーは無視せず、IPアドレスと信頼設定を確認。
4. 生成時のIPv4アドレスとlocalhostが証明書のSANに登録されます。サーバー証明書は6か月、ルートは1年有効。IP変更・期限切れ時はアプリ停止、古い証明書の信頼解除、TLSフォルダーを安全に退避または削除後、再生成・再登録してください。CA秘密鍵は保存しません。自動インポート・自動更新は行いません。
5. HTTP起動は従来通り（信頼できるLANのみ）。HTTPSを明示した場合は失敗時にHTTPへ自動降格しません。既存の `-tls-cert` / `-tls-key` も使用可能。独自証明書の鍵は共有先の外に置いてください。

### テスト結果
Goユニットテスト20件、race、vet、JavaScript構文検査、HTTP/TLS統合試験8種類、生成証明書によるHTTPS認証・解除試験、Nodeキュー/フォルダー試験を実行し成功。容量不足試験は環境条件でスキップ。ブラウザー自動試験は ERR_BLOCKED_BY_ADMINISTRATOR で中断。Windows/iPhone実機・証明書のOS信頼操作は未検証。


## v0.9.12 UI整理
主要ナビゲーション（送信・ファイル・テキスト・履歴）、専門機能と転送設定の折りたたみ、共有先へのファイル送信ボタン、転送中の固定進捗パネル、モバイル用余白とタッチ領域、キーボードフォーカス表示を追加。既存JavaScript/APIは変更なし。
検証: Go test/vet、JavaScript構文、HTTP統合・再開・フォルダー・ペアリングTLS試験、Windows x64クロスビルド成功。Chromium試験は ERR_BLOCKED_BY_ADMINISTRATOR で未完了。Windows/iPhone実機未検証。

## v0.9.13
- Shared folders: regular files can be moved to the per-share trash, listed and restored. Read-only shares cannot be modified. Existing cross-share move is unchanged.
- Download: HTTP Range support retained; `verify=1` returns SHA-256 and strong ETag on GET/HEAD. If-Range with the ETag permits conditional resume; changed content returns a full response. Clients must independently hash the received file. Safari automatic resume not tested; no custom persistent download manager. External modifications during streaming are not prevented.
- Resumable upload checks available space immediately before each chunk write under the existing lock. No batch capacity reservation; external processes can consume space concurrently.
- Tested: 22 Go tests, integration/resume/folder/parallel/pairing TLS scripts, static checks and Windows cross-build. Windows/iOS UI and actual disk exhaustion not tested.

## v0.9.14 Windows launcher
- Install.cmd: install for current user, no administrator required. Optional `Install.cmd -AutoStart`, `Install.cmd -Https` (certificate setup required first). Existing autostart shortcut is retained on update. Disable it via Windows Startup Apps or remove the shortcut.
- Start-Tray.cmd: portable tray mode; double-click icon to open browser, right-click Exit to stop. The server drains active HTTP requests for up to 30 seconds, but queued uploads may be interrupted.
- `Install.cmd -Uninstall`: remove installed program and shortcuts, retain settings and transferred files. Stop server before install/uninstall.
- Scripts use process-scoped ExecutionPolicy Bypass; review source before running. No system policy changes.
- Windows tray and installer have not been tested on Windows; Linux tests cover server stdin shutdown only. No automatic update, settings backup/restore, or full English UI yet.

## v0.9.15 安全消去（実験的）
Windows本体のブラウザーで、通常ファイルの「安全消去」を選択し、対象を確認して ERASE と入力します。通常のごみ箱操作は維持します。書き込み可能な登録済み共有フォルダーも対象ですが、ネットワークドライブ、UNC、特殊属性、複数ハードリンク、追加データストリーム、ディレクトリは拒否します。Windows固定ドライブのみです。1回の乱数上書き、Sync、SHA-256読み戻し照合、同じ排他ハンドルによる削除を実施します。物理領域の消去、SSDの復元不能性、バックアップ、スナップショット、他のコピーやファイル名の痕跡の消去は保証しません。HDD/SSDの自動判別は未実装です。失敗時でも部分的に上書きされている場合があります。ごみ箱内の安全消去と一括安全消去は未実装です。Windowsの実動作は未検証で、FindFirstStreamWなどの検査に失敗すれば消去を拒否します。まず不要なテストファイルで確認してください。

検証: Linux上のGoユニットテスト、race検査、go vet、JavaScript構文チェック、Windows x64ビルド、Windows専用テストのクロスコンパイル成功。Windows実機での安全消去・復元ソフトによる物理検証・ブラウザー操作・HTTP全回帰試験は未実施。

## v0.9.16 デュアルペイン
起動後の先頭に左右独立のファイルマネージャーを表示。PCは2列、幅660px以下は「左右切替」で1列表示。各ペインで転送フォルダーまたは登録済み共有先を選択し、チェックした通常ファイルを反対側へコピー・移動できます。コピー先に同名ファイルがあれば連番保存します。改名、フォルダー作成、ごみ箱、名前フィルター、ソート、履歴、パンくず、送信、保存に対応。元の転送・加工・安全消去画面は残し、詳細ファイル操作から利用できます。メインフォルダーの画像サムネイルと画像・動画プレビューに対応。共有先のプレビュー、再帰フォルダーコピー、スワイプ操作、ツリー、リアルタイム監視は未実装。iPhone内の任意のファイルは閲覧できません。
検証: Goテスト、race、vet、HTTP統合・再開試験、JavaScript構文、Windows x64クロスビルド成功。ブラウザー実行試験は ERR_BLOCKED_BY_ADMINISTRATOR で停止。Windows/iPhone実機は未検証。

## v0.9.17 — フォルダー移動の改善
- 各ペインの「ツリー」で選択中の共有先の階層を展開し、「このフォルダーを開く」で移動。遅延取得、深さ32・最大約200ノードの表示制限あり。
- ☆登録 / ★登録解除で現在の場所をお気に入りに追加・削除（最大50件）。最近の場所は最大30件、左右の戻る履歴は各100件。お気に入りと最近の場所はブラウザーのlocalStorageに保存（端末・接続URLごと）。
- 登録解除された共有先はショートカットに表示しない。アクセス権限は既存APIで検査。履歴からの移動先が消失している場合はエラーを表示。
- 検証: Go unit tests、go vet、JS構文、Node navigation test、既存HTTP統合・フォルダー・再開試験成功。Chromium実画面試験は ERR_BLOCKED_BY_ADMINISTRATOR により未実施。Windows/iPhone実機、ツリーの実画面展開は未検証。リアルタイム同期は未実装。

## v0.9.18 — 外部変更の自動反映
- 表示中の左右ペインを2秒間隔で確認。バックグラウンド、転送中、操作中は停止し、復帰時に再確認します。自動更新のオン／オフが可能です。
- 名前・種類・容量・更新日時が変化した項目の選択を解除し、変更があった一覧のみ再描画します。開いているツリーも再取得します。
- コピー・移動・改名・削除の直前に一覧を再取得し、選択時の属性と一致しない項目を拒否します。属性が同一の差し替えや確認直後の競合は完全には防げません。
- サムネイルURLは既存の更新日時・容量によるキャッシュ識別を維持します。Windowsイベント通知、非表示階層の常時監視、共有先サムネイル、開いたプレビューの自動更新は未対応です。
- 検証: Goユニットテスト、Go vet、JavaScript構文、ナビゲーション・同期ロジック、HTTP統合試験、Windows x64クロスビルド成功。Windows/iPhone実機とブラウザー画面は未検証。

## v0.9.19 — 詳細検索
左右ペインの「詳細検索」から、現在のフォルダー以下を名前・拡張子・種類・容量（MiB）・更新日時で絞り込みます。結果の「場所を開く」で親フォルダーへ移動し、属性が一致するファイルを選択します。保存リンクも利用できます。操作は既存ペインで行います。作成日時・内容検索・結果横断の一括操作は未対応です。検索は最大1000結果、100000項目、32階層、20秒（協調的タイムアウト、OSのI/O待ちは除く）、同時2件。途中結果には上限表示を付けます。リンクと内部管理名は除外します。中断はブラウザーの要求をキャンセルします。Windows/iPhone実機および画面操作は未検証。

## v0.9.20 容量分析
左右ペインの「容量分析」から現在のフォルダーを再帰集計。上位20項目の概略マップ、種類別容量、上位50ファイル、空き容量（取得可能時）を表示。項目を選ぶと対象フォルダーへ移動します。中断・閉じるでリクエストをキャンセルします。
集計は論理ファイルサイズであり、物理使用量ではありません。ハードリンクは重複計上し得ます。最大10万項目・32階層・原則20秒、同時1件。リンク、内部管理項目、アクセス不可項目は除外。表示はスナップショットであり、外部変更と競合する場合があります。マップ面積は概略で厳密な比例ではありません。Windows/iPhone実機・ブラウザー描画・10万件負荷は未検証。

## v0.9.21 — 統合ビューア
左右ペインのファイル名または「詳細」から統合ビューアを開けます。画像・動画は共有先にも対応し、画像の表示倍率・回転を変更できます（原本は変更しません）。音声はブラウザーの対応コーデックに依存します。テキストはUTF-8の先頭1 MiBを安全な文字列として表示します。PDFはPopplerのpdftoppmをPATHに追加すると1ページずつPNG化して表示します。64 MiBまで、ページ指定1〜10000、同時1件、処理20秒、出力16 MiBまで。総ページ数表示・PDF内検索・Shift-JIS・テキスト編集は未対応です。信頼できないPDFを処理する場合は最新のPopplerを利用してください。外部エンジンのサンドボックスはありません。前後移動はペインに表示されるファイル順です。Windows/iPhone実機・ブラウザー画面操作は未検証です。

検証: Goユニットテスト（race付き）、go vet、JavaScript構文、PDF実ページ生成、UTF-8・音声ヘッダー・不正パス・共有先のテスト、test_integration.py、test_resume.py、test_folder.py、test_pairing_tls.py、Windows x64クロスビルド成功。容量不足試験はスキップ。

## v0.9.22 — フォルダー操作・ZIP閲覧
- デュアルペインでフォルダーを選択して再帰コピー、同一ボリューム内の移動、ごみ箱への移動・復元。空フォルダーも維持。リンク・特殊ファイル・内部管理項目は拒否。最大10万項目。従来の単独削除APIは非空フォルダーを拒否する仕様を維持。
- 異なるボリュームへのフォルダー移動は失敗として扱い、元フォルダーを削除しない。コピー失敗時は不完全なコピーが残る可能性あり。元データを保持する。進捗は選択項目単位であり、バイト単位の進捗や画面上の中断ボタンは未対応。
- ZIPを開いて内部項目の一覧と選択解凍。新規 `_selected` フォルダーに保存。最大1万項目・選択展開容量20GiB。ディレクトリエントリーを選択しても配下は自動選択されない。パス逸脱・リンク・重複名を拒否。7z/RARは未対応。
- テスト: Goユニットテスト、go vet、HTTP統合、転送再開、フォルダー転送、JavaScript構文、Windows x64クロスビルド成功。Windows/iPhone実機・ブラウザー操作は未検証。外部プロセスとの競合やNTFS固有属性・ACL・代替データストリームの保持は保証しない。

## v0.9.23 — 操作体系
- ファイル行の右クリック・タッチ長押し（550 ms）で操作メニュー。選択中の行なら複数選択を維持。
- スマートフォン（660 px以下）：ファイル行を左にスワイプで右ペイン、右にスワイプで左ペイン。空の一覧では従来の切替ボタンを利用。
- Ctrl/Cmd+C・X・V：アプリ内のコピー・切り取り・貼り付け。OSクリップボードとは独立。貼り付けボタンも用意。
- Ctrl/Cmd+A：絞り込み後の一覧を全選択。Shiftで範囲選択、Ctrl/Cmdクリックで選択の切替。F2で改名、Deleteで確認後ごみ箱へ（Shift+Deleteは未割当）。
- PCの内部ドラッグ＆ドロップは反対ペインの現在のフォルダーへコピー、Shift付きで移動（確認あり）。外部ファイルのドラッグによる転送は従来どおり。
- クリップボードには元の共有先・パス・属性を保持。貼り付け時に変更・削除を再確認し、読み取り専用・同じ場所への貼り付けを拒否。切り取りは実行試行後に解除（部分失敗時も再選択が必要）。
- 検証：Goテスト、go vet、既存HTTP統合試験、JS構文・既存JSテスト、新規test_gestures.js（範囲選択、方向判定、クリップボード元/先、属性変更、読取専用、切り取り解除）成功。Windows x64クロスビルド成功。Chromiumの実画面試験は管理者ポリシーでローカルURLが拒否され未完了。Windows/iPhone実機、実際のタッチ・ドラッグ動作は未検証。

## v1.0 RC9
PC本体専用の通常ファイル改名、再帰フォルダーコピーを追加。詳細は source/RC9-TEST-RESULTS.md。移動・削除・復元は従来の共有フォルダー方式のまま。

## v1.0 RC10
PC本体専用の同一ボリューム内移動とWindowsフォルダー改名を追加。別ボリューム間の移動・ローカル削除復元は未対応。Windows実機未検証。詳細は RC10-TEST-RESULTS.md（配布ZIPのsource内）。

## v1.0 RC11 — ローカルファイル管理の統合
- Windows本体から、共有登録不要のローカルドライブでも共通操作バー、複数選択、コピー・移動・改名・新規フォルダー・ごみ箱操作を使用できます。右クリック、キーボード、アプリ内クリップボード、ドラッグ＆ドロップも共通の処理経路に接続しました（ブラウザー実画面未検証）。
- ファイル名を開くと統合プレビュー。画像・動画・音声・テキスト・PDFは既存の対応形式・制約に従います。PDFはPopplerが別途必要です。ブラウザー依存の再生・表示は未検証です。
- ドライブのごみ箱はFile Bridge専用です。元のドライブのルートに `.ifb-upload-local-trash` を作成します。Windows標準のごみ箱とは別です。ドライブ内の「ドライブのごみ箱」から元の場所に復元できます。同名ファイルが存在する場合や元の親フォルダーがない場合は復元を拒否します。権限不足や非対応ドライブでは処理を拒否します。ごみ箱の完全削除・自動整理は未実装です。通常のWindowsファイル操作でこの内部フォルダーを変更しないでください。
- ローカルドライブをコピー元とする通常ファイルの移動が異なるボリュームで拒否された場合、確認済みならコピー・SHA-256検証後に元ファイルを元ドライブの専用ごみ箱に移します。元ファイルは復元可能なままです。コピー先に元ファイルが既にある場合は拒否。失敗時にコピー先にもデータが残る場合があります。NTFS固有属性・ACL・代替データストリームは複製保証外です。別ボリューム間のフォルダー移動と共有側をコピー元とする別ボリュームへの移動は未対応です。
- LANクライアントのローカルドライブ・専用ごみ箱・ローカルプレビューへの直接アクセスは拒否します。専用ごみ箱を共有ルートとして指定することも拒否します。一般のWindowsユーザー間でのACL隔離は未検証です。OS標準の権限を変更しません。
- Linux上で新規Goテスト4件合格、Windows専用フォルダー復元試験1件は実行対象外。Go全テスト、race、vet、JSテスト7本、HTTP統合、日英ページ試験、Windows x64ビルド成功。ブラウザー実画面試験は管理者ポリシーで拒否され、Windows/iPhone実機は未検証です。重要データではなくテスト用データで試してください。詳細: source/RC11-TEST-RESULTS.md。

## RC12
モバイル向け下部ナビゲーション、保存先を示す左右タブ、許可済みフォルダーへの大きな操作ボタンを追加。既存APIの権限を維持。実機未検証。詳細は source/RC12-TEST-RESULTS.md。

## RC13 — 端末承認・権限管理
LAN端末は接続コード入力後に承認待ちになります。Windows本体の接続画面で「端末一覧を更新」し、対象のIP・ブラウザー情報を確認して「閲覧許可」または「編集許可」を選択してください。iPhone側は「承認後に再読み込み」を押します。停止・解除もPC側から可能です。許可は8時間のセッション単位で、サーバー再起動後は再承認が必要です。登録済み共有フォルダー単位の既存の読み取り専用設定は維持します。端末別フォルダー割当は未実装です。HTTPSを推奨します。詳しくは source/RC13-TEST-RESULTS.md。

## RC14 — 接続先の自動更新
Windows側の有効なネットワークアダプターを起動時と5秒ごとに確認します。PCの接続画面には「接続先を更新」を追加し、表示中は15秒ごとに接続先を確認します。IPが変わった場合は新しいQRをiPhoneで読み取ってください。既存の端末承認と権限管理は維持します。SafariからのLAN端末自動探索（mDNS等）、LocalSend互換通信、IP変更時の透過的な再接続は未対応です。HTTPSの場合は変更後のIPを証明書がカバーしている必要があります。詳細は source/RC14-TEST-RESULTS.md。

## RC15 — 検索キャッシュ
同じ共有先・フォルダーの再検索を10秒間高速化します。検索ダイアログの「最新状態を再検索」でキャッシュを使わずに検索できます。追加・変更された項目が一時的に反映されない場合があります。削除済み候補は再確認します。永続インデックス・差分更新・ローカル専用ドライブ検索は未対応です。詳細は source/RC15-TEST-RESULTS.md。

## RC16 — メディア閲覧高速化
サムネイルを設定ディレクトリの media-cache-v1 に保存します。256px（一覧）・512px（グリッド）。最大512MiB・20,000件を目安に書き込み時に古いキャッシュを削除（生成から7日）。FFmpegをPATHに導入すると動画の静止画も生成します。未導入・非対応動画はアイコン表示になります。動画再生自体は従来通りです。キャッシュには私的な画像が含まれるため、削除したい場合はアプリ終了後に設定ディレクトリ内の media-cache-v1 を削除してください。詳細は source/RC16-TEST-RESULTS.md。

## RC17 — 転送エンジン最適化
サーバーが最大チャンクサイズ（8 MiB）を通知し、クライアントが最大8 MiBを使用します。3並列設定・旧サーバーの場合は4 MiBを使用します。転送途中再開・チャンクおよび全体のSHA-256検証を維持します。詳細は source/RC17-TEST-RESULTS.md。LocalSend互換通信は未実装です。

## RC18 experimental LocalSend receive mode
Run LocalSend-Receive.cmd on Windows, then use the displayed six-digit PIN in LocalSend. This starts a separate HTTP-only receiver, not the regular File Bridge server. Files are saved in Downloads\FileBridge-LocalSend without replacing existing files. Use only on a trusted private LAN; PIN and data are not encrypted. If discovery fails, use the sender's manual IP option if supported. Stop with Ctrl+C. TCP/UDP 53317 may require private-network firewall permission. Sending, TLS, per-request manual confirmation and actual LocalSend interoperability testing are not included. Do not expose the port to the internet.

## RC18d: LocalSend discovery
Run LocalSend-Discover.cmd or `iPhoneFileBridge.exe -localsend-scan 5` while peers are online. IPv4 multicast on the default interface plus HTTPS register callbacks; scan duration 1–30 seconds. Results are unverified candidates, not trusted identities. Verify the SHA-256 fingerprint independently before using the existing send command. No automatic transfer, HTTP downgrade or remote upload endpoint in scan mode. Windows firewall, Wi-Fi client isolation and multi-interface networks may affect discovery. Official app / Windows physical LAN interoperability not tested.

## RC18e (experimental)
PC administrator: select regular files in the dual pane, open LocalSend, scan for HTTPS devices, verify the fingerprint independently and enter it, then confirm Send. Receiver remains the separate RC18d mode. Do not trust discovery alone. No live byte progress or official-client interoperability test yet.

## RC19 — ファイル操作の安全性
フォルダーのコピーは一時フォルダーで行い、成功後に同名上書きなしで公開します。異常終了時は一時フォルダーを保持します。全インスタンスを停止して `iPhoneFileBridge.exe -recovery-scan -dir "C:\対象フォルダー"` で候補を確認してください。自動削除・自動再開はしません。詳細は RC19-TEST-RESULTS.md（配布ZIPでは source/ 内）。

## RC20 Security hardening
Local administrator login requires the separate Windows-only recovery code. LAN login is limited to 8 failures per IP and 64 aggregate failures per five-minute window; the aggregate limit does not block localhost. Cross-site API requests are rejected. Local administrators can retrieve the in-memory security audit at `/api/security-audit` (latest 512 events; reset on restart). No credential values are logged. LocalSend's separate listener is unchanged. Windows/iPhone runtime and independent security review remain pending.

## RC21 — UI・UX品質改善
選択解除、コピー・移動先の表示、タッチ領域拡大、同じ場所でのスクロール位置保持。実機・ブラウザー操作検証は未完了。詳細: RC21-TEST-RESULTS.md（source内）。

## RC22
Performance: ordered-row comparison fast path, bounded selection reconciliation, Set-based selection pruning, search filter hoisting. See source/RC22-TEST-RESULTS.md.

## RC23 — durability verification
Production EXE unchanged from RC22; additional automated fault tests and corrected soak authentication. See source/RC23-TEST-RESULTS.md.

## RC23b
Resumable upload write/rollback error handling. See source/RC23B-TEST-RESULTS.md for verification and limitations.

## RC23c
Persistent upload guard: uncertain stages require explicit discard before resuming. See source/RC23C-TEST-RESULTS.md.

## RC23d — 強制終了・競合検査
RC23cの本体・Windows EXEは変更なし。部分書き込み時の子プロセス強制終了試験を追加し、100回の反復試験、Goのデータ競合検査、静的解析に合格（Linux）。詳細と再現方法: source/RC23D-TEST-RESULTS.md。

## RC24 audit checkpoint
Not approved for public release. See RC24-AUDIT.md. Run `python source/release_gate.py` after installing a supported patched Go and govulncheck.

## RC31 — 操作ジャーナル
異常終了時の読み取り専用復旧調査。対象・手順・試験結果・限界は RC31-JOURNAL.md を参照。正式公開未承認。
