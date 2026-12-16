# v1.0 RC1 — 検証結果

対象: v0.9.23のソースを基にしたRC1。Linux amd64 / Go 1.23.2 / Node 22、ローカル一時ディレクトリ、HTTP loopback。Windows/iPhoneの実測値ではない。

| 試験 | 結果 |
|---|---|
| 100,000項目（99,900ファイル＋100ディレクトリ）再帰検索 | PASS / 1.550秒 / 全件走査 |
| 同じツリーの容量分析 | PASS / 1.622秒 / 399,600 bytes一致 |
| 1 GiB転送＋3回のHTTP途中切断・サーバー再起動 | PASS / 8.969秒 / 114.18 MiB/s |
| 1 GiBダウンロード | PASS / 0.967秒 / 1058.71 MiB/s |
| 元データ・保存ファイル・ダウンロードSHA-256 | 全一致 |
| ローカルサーバー起動＋認証 | 0.007秒（単回、UIを含まない） |
| Go test -race / go vet | PASS |
| JavaScriptテスト6本 | PASS |
| HTTP統合・再開・並列・フォルダー・TLS試験 | PASS（容量不足拒否のみSKIP） |
| 10 GiB・100回切断 | 実行時間制限により中断、未合格 |
| Windows amd64ビルド | PASS（実行は未検証） |
| Windows/iPhone実機、24h耐久、メモリリーク、全面セキュリティ監査 | 未実施 |

追加実装は検証コードとバージョン表示。製品の機能・安全性・性能の改善を実証する変更ではない。

## 再現手順

source ディレクトリで Go 1.23以降、Python 3.11以降を用意する。

```sh
go build -o bridge .
IFB_LOAD_TEST=1 go test -run TestRC1LargeTree -v
python test_rc1_transfer.py ./bridge --mib 1024 --restarts 3
python test_rc1_transfer.py ./bridge --mib 10240 --restarts 100
```

Windows PowerShellでは `$env:IFB_LOAD_TEST='1'` を設定し、`go build -o bridge.exe .` と `python test_rc1_transfer.py .\bridge.exe ...` を使う。試験専用の一時フォルダーにデータを作り、正常終了時に削除する。10 GiB試験には十分な空き容量が必要。強制終了時は `ifb-rc1-*` の試験用一時フォルダーが残る場合がある。実行中の試験がないことを確認してから削除する。
