# RC27 ソース一括登録

Git for Windows と Python 3 が必要です。ZIPを展開し Import-GitHub.cmd を起動してください。最初に登録予定の差分を表示し、Yを押した場合だけコミット・pushします。GitHubの認証はGitの正規認証画面で行ってください。Gitの user.name / user.email が未設定の場合は設定が必要です。

既存 main を新規一時フォルダーにcloneし、193ファイルのSHA-256を確認してから追加します。既存READMEは保持し、詳細版は docs/RC25-FULL-README.md に保存します。それ以外の既存ファイルの内容が異なる場合は処理を中止します。強制pushは使用しません。既存のGitHub Actions設定は上書きしません。push成功後にリモートHEADを照合します。

CI: https://github.com/tetsu-labs/file-bridge/actions

このパッケージはソースのみ。実際のGitHubへのpush、最新Goビルド、脆弱性検査、Windows実機試験は未実施です。
