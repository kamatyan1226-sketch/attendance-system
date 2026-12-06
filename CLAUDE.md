# CLAUDE.md

Go と TypeScript で作る勤怠管理システムです。
Claude Code などの AI と一緒に開発するときに守る、このリポジトリの決めごとをまとめています。

## 技術構成

- バックエンド：Go（`backend/`）、REST API、DB 操作は sqlc + pgx、マイグレーションは goose（予定）
- フロントエンド：TypeScript + React（Next.js）（`frontend/`、予定）
- DB：PostgreSQL 18（`compose.yaml`、Docker Compose で起動）
- 開発環境：Windows + WSL2（Ubuntu）、VS Code

## フォルダ構成

```
attendance-system/
├── compose.yaml
├── CLAUDE.md
├── docs/                         # 設計書
├── backend/
│   ├── go.mod                    # module github.com/kamatyan1226-sketch/attendance-system/backend
│   ├── cmd/api/main.go           # API の入口
│   └── internal/                 # 層ごとに分ける。依存の向きは handler → service → domain / repository
│       ├── domain/attendance/    # 勤怠計算のドメインロジック（DB や HTTP を知らない純粋な計算）
│       │   ├── calc.go
│       │   ├── calc_test.go      # テーブル駆動テスト
│       │   └── errors.go         # エラーはここに変数として定義する
│       ├── service/              # 業務の流れ（予定：API の回）
│       ├── handler/              # HTTP の入出力（予定：API の回）
│       └── repository/           # DB アクセス、sqlc の生成コード（予定：sqlc の回）
└── frontend/                     # 予定
```

テストは、テスト対象と同じフォルダに `〜_test.go` として置く。

## コーディングの決めごと

- 変数名はキャメルケース（`clockIn`、`breakMinutes`）。単位がある値は名前に単位を入れる
- 公開する関数には、関数名から始まるドキュメントコメントを書く
- エラーは `errors.go` に `Err〜` という変数でまとめて定義し、メッセージを関数の中に直接書かない
- 時間の長さは `int` の分単位で扱う
- 日時は `time.Time`。タイムゾーンは `time.LoadLocation("Asia/Tokyo")` で日本時間を指定する
- コメントには「何をしているか」より「なぜそうしたか」を書く

## DB の決めごと

- テーブル名に接頭辞を付ける。`m_`：マスタ、`t_`：トランザクション、`s_`：システム用（セッションなど）
- 主キーはすべて `id bigint GENERATED ALWAYS AS IDENTITY`
- 外部キーは `<参照先の単数形>_id`（接頭辞は付けない。例：`user_id`）
- 社員番号は `m_users.employee_no` にユニーク制約付きで持ち、外部キーには使わない
- マスタは `deleted_at` で論理削除する。打刻ログや承認履歴など事実の記録は消さない
- 申請には、申請時点の承認者 ID をコピーして持つ（上長がいない社員の申請は管理者ロールが承認）
- 再雇用は、同じユーザーを復活させて退職日をクリアする

## Git の進め方

- 1回の課題ごとにブランチを作る（例：`lesson4`）。途中でも WIP のコミットで push してよい
- 合格したら GitHub でプルリクエストを作り、**Squash and merge** で `main` に入れる
- `main` には動く状態だけを残す
- マージ後は `git switch main && git pull && git branch -D <ブランチ名>`

## よく使うコマンド

```bash
docker compose up -d                                       # DB を起動
docker compose exec db psql -U postgres -d attendance      # DB に接続
cd backend && go run ./cmd/api                             # API を実行
cd backend && go build ./... && go vet ./...               # コンパイルと静的チェック
cd backend && go test ./...                                # テスト
```

## 設計書

設計の詳細は `docs/` にある。ここに書いた決めごとは、これらの設計書に沿っている。設計を変えるときは、設計書も一緒に直す。

| ファイル | 内容 |
| --- | --- |
| `docs/01_requirements.md` | 要件定義書（目的、スコープ、ロール、業務フロー、機能一覧、勤怠計算ルール、データ方針） |
| `docs/02_table-definitions.md` | テーブル定義書（共通ルール、ER図、全テーブルのカラム） |
| `docs/03_screens.md` | 画面一覧・画面遷移（各画面の表示項目、操作、入力チェック） |
| `docs/04_api.md` | IF一覧（共通仕様、API一覧、主なAPIの入出力、エラーコード） |
| `docs/setup.md` | 開発環境の構築手順（Windows + WSL2） |
