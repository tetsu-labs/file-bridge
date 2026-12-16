# RC2 品質検証（2026-12-11）
- 容量分析 API の二重応答を修正。チャンク処理は最大4件、超過は429、クライアントは指数バックオフで最大3回再試行。
- 認証失敗IPの保持上限4096件、空の接続コードを拒否。
- Linux実測：起動＋ログイン0.005秒、5秒待機RSS 7.14 MiB、CPU 0.00%（1コア基準、測定分解能内）。10秒負荷890要求、RSS開始/終了/ピーク 7.14/12.73/13.10 MiB、CPU 9.68%、5要求バッチ中央値5.37ms。100個のテストファイル不変。
- 並列転送：1/2/3ワーカー各8ファイル、各40 MiB、内容一致。HTTP統合・JSテスト・Goテスト・race・vet合格。Windows x64ビルドとテストコンパイル成功。
- 再現：`go build -o ifb .`、`python test_rc2_soak.py ./ifb --seconds 10 --idle 5`（Linux）、`python test_parallel.py ./ifb`、`python test_integration.py ./ifb`、`go test -race ./...`、`go vet ./...`。
- 24時間試験は `python test_rc2_soak.py ./ifb --seconds 86400 --idle 30`。長時間試験、メモリリーク判定、Windows/iPhone実機、外部脆弱性DB照合、全面セキュリティ監査、電源断耐性は未実施。RSSはGoヒープと異なる。試験はローカル通信でWi-Fi性能ではない。チャンク制限は全HTTP要求や全メモリの上限ではない。
- ログ: rc2-soak.log、rc2-soak-harness-check.log、rc2-parallel.log、rc2-http.log、rc2-go.log、rc2-race.log。RC1ログは以前の版の記録。
