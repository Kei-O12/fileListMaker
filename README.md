# File List Maker

Wails ベースの Windows 向け GUI ツールです。指定フォルダ直下のフォルダ名とファイル名を取得し、名前順で `list.md` または `list.csv` に出力します。

## 仕様

- 対象は指定フォルダ直下のみ
- 再帰探索はしない
- フォルダとファイルを混在のまま名前順昇順で並べる
- 入力元はフォルダ
- 出力先もフォルダ
- 出力ファイル名は `list.md` または `list.csv`
- 既存ファイルがある場合は上書き確認を表示
- 成功時は出力先パスを画面上に表示
- エラー時は画面上に内容を表示

## ディレクトリ構成

- `main.go`
  Wails アプリの起動設定です。ウィンドウ設定、アセット埋め込み、バックエンドのバインドを行います。
- `app.go`
  Wails バックエンドです。フォルダ選択ダイアログ、上書き確認、フロントエンドからの実行要求を扱います。
- `internal/filelist/service.go`
  フォルダ検証、一覧取得、ソート、本文生成、出力判定、ファイル書き込みを担当します。
- `internal/filelist/service_test.go`
  純粋ロジックのテストです。
- `frontend/`
  シンプルな Vanilla JS + Vite の UI です。入力欄、参照ボタン、出力形式選択、結果表示を実装しています。
- `build/windows/info.json`
  Wails の Windows ビルド用メタ情報です。
- `wails.json`
  Wails CLI 用のプロジェクト設定です。

## 旧 walk 実装の扱い

- `internal/app` の `walk` ベース UI は削除しました
- `cmd/filelistmaker` の旧エントリポイントは削除しました
- 既存の一覧生成ロジックは `internal/filelist` へ整理して再利用しています

## 前提

- Go 1.22 以上
- Node.js 18 以上
- Wails CLI v2

Wails CLI が未導入の場合:

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

## 開発実行

依存関係を取得します。

```powershell
go mod tidy
go mod vendor
cd frontend
npm install
cd ..
```

開発モードを起動します。

```powershell
wails dev
```

## Windows ビルド

フロントエンドをビルドしてから Wails で exe を生成します。

```powershell
cd frontend
npm install
npm run build
cd ..
go mod tidy
go mod vendor
wails build
```

標準では `build/bin/file-list-maker.exe` が出力されます。

## 素の Go ビルド確認

`frontend/dist` を埋め込む構成にしているため、フロントエンドを事前ビルド済みであれば次でも Go 側のコンパイル確認ができます。

```powershell
go build .
```

## UI のポイント

- 入力元フォルダはテキスト入力とネイティブ参照ダイアログの両対応
- 出力先フォルダもテキスト入力とネイティブ参照ダイアログの両対応
- 出力形式は `csv` / `md` のラジオボタン
- 入力不足時は「リストを作成」ボタンを無効化
- 起動後にウィンドウを中央表示
- Windows で読みやすい `"Yu Gothic UI"`, `"Meiryo UI"`, `"Segoe UI"` を優先

## 今後の拡張候補

- 出力プレビュー表示
- 出力件数や処理時間の詳細表示
- ソート条件の追加
- 隠しファイルを含めるかの切り替え
- UTF-8 BOM 付き CSV 出力の切り替え
