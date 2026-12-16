# RC28 公開判定・ZIP生成手順（未承認）
1. RC28ソースを非公開リポジトリに登録し、CI成功を確認する。CI成果物を専用フォルダーに展開する。Import-GitHub.cmd は配布物に不要なので候補から除く（既存CIはワイルドカードでコピーするため）。
2. `python source/package_release.py candidate > approval.json` で未承認の審査票を生成する。Python 3とGoが必要。承認票は候補フォルダー外に置く。
3. CIセキュリティ検査、Windows導入・更新・削除、iPhone Safari転送、10 GiB転送、72時間耐久、実ディスク容量不足、ライセンス・出所、既知制限、ビルド再現性を実際に検証する。各項目の status を pass にするのは証拠を確認した後だけ。evidence に試験ログやCI URL、commit に対象の40桁Git SHA、reviewer に承認者を記録する。未検証は pending のまま。
4. `python source/package_release.py candidate --approval approval.json --output FileBridge-v1.0.0.zip` で生成する。全ファイルの承認時ハッシュ、EXEハッシュ、Go版、Windows amd64、許可ファイル、ZIP整合性を確認する。既存ZIPの上書きは禁止。
5. 出力ハッシュ、審査票、CI記録を確認し、公開先へのアップロードは別途人間が判断する。

## 既知の制約
- 現在のRC28にはEXEなし。最新GoでのCI、脆弱性検査、実機、10 GiB、72時間、物理容量不足は未確認。旧EXEは配布しない。
- 承認票は自己申告。署名、CIの真正性、試験ログの内容、コミットとバイナリの対応を独立検証するものではない。Go最低版の基準は公開時に見直す。
- SHA-256は破損検出であり発行者認証ではない。Windows SmartScreen警告が出る可能性がある。
- 信頼できるLANのみで使用し、インターネットへのポート公開は避ける。HTTPでは通信が暗号化されない。HTTPS証明書の扱いを確認する。
- 書き込み異常後は明示的な破棄と全再転送が必要な場合がある。電源断の完全な保護は保証しない。旧版が残るため更新時のディスク使用量は増える。
- RC27インストーラーはWindows未検証。元のCI警告ファイルは監査証跡としてZIPに残す。生成は自動公開ではない。
