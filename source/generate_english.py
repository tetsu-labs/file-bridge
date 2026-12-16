"""Generate English UI from the Japanese page. Explicit UI strings only; never translate file names at runtime."""
from pathlib import Path
import re
# Static labels and a subset of dynamic controls. API messages remain Japanese.
pairs='''ローカルファイル管理・転送 · v1.0 RC12|Local file management &amp; transfer · v1.0 RC12
ストレージ|Storage
ドライブのごみ箱|Drive trash
ごみ箱は空です|Trash is empty
File Bridge専用。Windows標準のごみ箱とは別です。|File Bridge trash, separate from Windows Recycle Bin.
復元しました|Restored
復元できません。同名項目・元フォルダー・アクセス権を確認してください。|Restore failed. Check name conflicts, original folder and permissions.
位置交換|Exchange panes
全画面|Full screen
全画面解除|Exit full screen
PC本体専用 · 共有登録不要|Local PC only · No share required
反対側の選択ファイルを移動|Move selected files from other pane
反対側の選択ファイルをコピー|Copy selected files from other pane
反対側のフォルダーを開いてください|Open a folder in the other pane
反対側でファイルまたはフォルダーを選択してください|Select files or folders in the other pane
新しいファイル名|New file name
クイックアクセス|Quick access
Windows ドライブ|Windows drives
利用可能な場所|Available locations
このフォルダーを共有登録|Register this folder
フォルダーの参照のみ。ファイル操作には共有登録が必要です。|Browse only. Register this folder to manage files.
PCで許可された場所のみアクセスできます。|Only locations authorized on the PC are accessible.
利用可能なWindowsドライブがありません|No Windows drives available
共有名|Share name
表示|Theme
自動|Auto
ライト|Light
ダーク|Dark
表示テーマ|Display theme
デバイスを接続|Connect device
Windowsの実行画面に表示された8桁の接続コードを入力してください。|Enter the 8-digit pairing code shown on Windows.
接続コード|Pairing code
接続|Connect
信頼できる同一Wi-Fi内でのみ使用してください。HTTP利用時は通信が暗号化されません。|Use only on a trusted Wi-Fi network. HTTP traffic is not encrypted.
主要機能|Main navigation
ファイル|Files
送信|Upload
テキスト|Text
履歴|History
ファイルマネージャー|File manager
更新|Refresh
自動更新|Auto refresh
左右切替|Switch pane
QR接続|Pair via QR
転送設定|Transfer settings
反対側へコピー|Copy to other pane
反対側へ移動|Move to other pane
改名|Rename
ごみ箱|Trash
＋ フォルダー|+ Folder
貼り付け|Paste
詳細ツール|More tools
右クリック・長押しで操作メニュー。スマートフォンはファイル行を左右スワイプ。Ctrl+C/X/V、Ctrl+A、Shift選択、F2、Delete（ごみ箱）。ドラッグで反対側へコピー、Shift付きで移動。|Right-click or hold for actions. Swipe file rows to switch panes. Ctrl+C/X/V, Ctrl+A, Shift-select, F2 and Delete (trash). Drag to copy; Shift-drag to move.
iPhoneから接続|Connect from iPhone
カメラで読み取るだけ|Scan with your camera
① iPhoneの標準カメラでQRコードを読む|1. Scan the QR code with the iPhone camera
② 表示されたリンクを開く|2. Open the link
③ ファイル・写真を選択する|3. Select files or photos
接続先ネットワーク|Network
QRに認証コードが含まれます。他人に共有しないでください。|The QR code contains your pairing code. Do not share it.
新しい接続コード・QRを発行|Generate new pairing code and QR
接続コードは10分有効。既存の接続は維持されます。期限切れの場合は新しいQRを発行してください。|Pairing codes expire after 10 minutes. Existing sessions remain active. Generate a new code if needed.
接続済み端末の管理|Connected devices
端末一覧を更新|Refresh devices
解除後の新規リクエストを拒否します。実行中の処理は完了することがあります。|Revoked devices cannot make new requests. Current operations may finish.
接続できない場合は別のネットワークを選択するか、SafariにURLを入力し、実行画面の8桁の接続コードを使用してください。|If pairing fails, choose another network or enter the URL in Safari and use the 8-digit code shown on Windows.
保存先の設定|Storage settings
保存先を変更|Change storage folder
指定フォルダー内のファイルが接続済み端末から閲覧・変更可能になります。専用フォルダーを指定してください。|Connected devices can view and modify files in this folder. Choose a dedicated folder.
ファイルを転送|Transfer files
ファイル・写真を選択|Choose files or photos
フォルダーを選択|Choose folder
ここにファイルをドロップ|Drop files here
または上のボタンで選択（複数可）|Or select multiple files above
転送の詳細設定|Advanced transfer settings
同時転送数|Concurrent transfers
1（省メモリ）|1 (low memory)
2（標準）|2 (standard)
最初から送信（中断データを破棄）|Restart transfer (discard partial data)
同じ名前・同じ内容のファイルは転送しない|Skip identical files with the same name
中止|Cancel
中断後は同じファイルと保存フォルダーを選択すると再開できます。1ファイル最大20 GiB。実際の転送可否は空き容量・iOS・ネットワークに依存します。|To resume, choose the same file and destination. Maximum 20 GiB per file; availability depends on storage, iOS and network.
詳細ファイル操作・従来画面|Advanced tools / classic view
ファイル管理|Manage files
↑ 上へ|Up
▦ サムネイル|Thumbnails
☰ 一覧|List
表示中を全選択|Select all visible
選択解除|Clear selection
コピー|Copy
移動|Move
一括改名|Batch rename
ZIP作成・保存|Create and download ZIP
一括削除|Batch delete
選択ファイルの変換・高度な加工|Convert and process selected files
EC正方形JPEG|Square product JPEG
OCR改名コピー|OCR rename copy
レシートCSV|Receipt CSV
形式検査|Check format
メタデータ除去JPEG|Strip JPEG metadata
PDF結合|Merge PDF
PDF分割|Split PDF
動画変換・圧縮|Convert / compress video
エンジン確認|Check engines
テキスト共有|Share text
受信・更新|Receive / refresh
選択・コピー|Select / copy
共有内容を消去|Clear shared text
サーバーのメモリに一時保存（終了時消去）|Stored temporarily in server memory until exit
検証済み転送履歴|Verified transfer history
履歴表示|Show history
JSON出力|Export JSON
直近1000件・永続保存・PC本体限定|Last 1000 entries; persisted; PC only
共有フォルダー・ごみ箱・高度な設定|Shares, trash and advanced settings
共有フォルダー / NAS|Shared folders / NAS
上へ|Up
お気に入り|Favorites
名前|Name
容量|Size
更新日時|Modified
読み取り専用|Read-only
登録・更新|Register / update
登録解除|Remove registration
共有先へファイル送信|Upload files to share
共有先へフォルダー送信|Upload folder to share
ごみ箱・中断データ整理|Trash and incomplete transfers
選択中の共有先のごみ箱|Trash for selected share
ごみ箱を表示|Show trash
現在のフォルダーの7日超の中断データを整理（PCのみ）|Clean incomplete transfers older than 7 days in current folder (PC only)
ファイルのSHA-256を確認|Verify file SHA-256
自動処理レシピ|Automation recipe
検証済み転送後、元ファイルを保持して Processed にコピーします。|After verification, keep originals and copy to Processed.
有効|Enabled
種類別分類|Group by type
画像をJPEG変換|Convert images to JPEG
接頭辞|Prefix
最大辺|Max dimension
品質|Quality
保存|Save
ネットワーク診断|Network diagnostics
PC詳細情報は localhost のみ。速度測定は接続端末から実行（往復8 MiB）。|PC details are localhost-only. Speed test runs from the connected device (8 MiB round trip).
PC診断|PC diagnostics
通信速度測定|Speed test
JSON保存|Save JSON
Markdown保存|Save Markdown
接続できない場合：同じLAN、QRのIP、Windows受信規則、Wi-Fi端末間隔離を確認。|Check the LAN, QR IP, Windows inbound firewall rules and Wi-Fi client isolation if connection fails.
この端末の接続を解除|Disconnect this device
通常の転送フォルダーの削除は専用ごみ箱に移動します。共有フォルダーの削除は専用ごみ箱から復元できます（読み取り専用を除く）。使用後はWindowsの実行画面を閉じてください。|Deleted transfer files go to the app trash. Deleted files in writable shares can also be restored. Close File Bridge on Windows when finished.
閉じる|Close
ファイルプレビュー|File preview
iPhone接続用QRコード|iPhone pairing QR code
保存先の絶対パス|Absolute storage path
全体の転送進捗|Total transfer progress
名前で検索|Search by name
URL・文章・コードを貼り付け|Paste URL, text or code
共有フォルダー|Shared folders
並べ替え|Sort
共有名|Share name
共有先の絶対パス|Absolute share path
C:\\Data または UNC パス|C:\\Data or UNC path
転送フォルダー|Transfer folder
転送|Transfer
 (読取専用)| (read-only)
ツリー|Tree
ツリーを閉じる|Hide tree
このフォルダーを開く|Open this folder
最近の場所|Recent locations
名前で絞り込み|Filter by name
ペイン検索|Search pane
詳細検索|Advanced search
容量分析|Storage analysis
詳細|Details
ファイルがありません|No files
新しいフォルダー名|New folder name
新しい名前|New name
同じ場所または読み取り専用のため操作できません|Same location or read-only destination
外部で変更または削除されました。再選択してください|File changed or was deleted. Select it again.
自動更新停止中|Auto refresh paused
検索|Search
名前の一部|Part of name
拡張子（例: jpg）|Extension (e.g. jpg)
最小容量 MiB|Minimum MiB
最大容量 MiB|Maximum MiB
更新日時（以降）|Modified on or after
更新日時（未満）|Modified before
すべて|All
フォルダー|Folder
対象種類|Item type
検索中…|Searching…
検索条件を確認してください|Check search criteria
★ 登録解除|★ Remove favorite
☆ 登録|☆ Add favorite
ディスクマップ（直下の項目）|Disk map (direct children)
処理中は言語を切り替えられません|Wait until the current operation finishes before changing language
操作するペイン|Active pane
左|Left
右|Right
'''
m=dict(line.split('|',1) for line in pairs.strip().splitlines())
s=Path('index.html').read_text(); html,js=s.split('<script>',1)
# Match entire static text or attribute value, not arbitrary substrings.
html=re.sub(r'>([^<>]+)<',lambda x:'>'+x[1].replace(x[1].strip(),m.get(x[1].strip(),x[1].strip()))+'<' if x[1].strip() in m else x[0],html)
html=re.sub(r'((?:aria-label|placeholder|alt)="([^"\n]*)")',lambda x:x[0].replace('"'+x[2]+'"','"'+m.get(x[2],x[2])+'"'),html)
html=html.replace('lang="ja"','lang="en"',1).replace('href="/?lang=en" aria-label="Switch to English">EN','href="/?lang=ja" aria-label="日本語に切り替え">日本語',1)
# Replace exact quoted string literals in JS, not file names, data values, or code identifiers.
for a,b in m.items():
 for quote in ("'",'"'):
  if quote not in b: js=js.replace(quote+a+quote,quote+b+quote)
js=js.replace("(i===0?'左':'右')+'ペイン'", "(i===0?'Left':'Right')+' pane'").replace("(i===0?'左':'右')+'保存先'", "(i===0?'Left':'Right')+' destination'").replace("(activePane===0?'左':'右')+'ペイン · '+n+' 件選択中'", "(activePane===0?'Left':'Right')+' pane · '+n+' selected'").replace("+' を選択'", "+' select'")
# English UI is explicitly partial, including Japanese server messages.
html=html.replace('<nav aria-label=', '<p class="muted">English preview: some advanced messages remain in Japanese.</p><nav aria-label=',1)
Path('index_en.html').write_text(html+'<script>'+js)
