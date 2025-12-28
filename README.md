# TODO API

Echo Framework、sqlc、PostgreSQLを使った型安全なREST APIのサンプル実装です。

---

## 技術スタック

- **Go**: 1.25
- **Echo**: v4.14（Webフレームワーク）
- **sqlc**: v1.30（型安全なDB操作）
- **PostgreSQL**: 16（データベース）
- **pgx/v5**: PostgreSQLドライバ
- **golang-migrate**: マイグレーション管理
- **Docker Compose**: コンテナオーケストレーション

---

## クイックスタート

### 前提条件

- Docker Desktop
- Go 1.25以上（ローカル開発時）
- 組織CA証明書（`certs/nscacert.pem`）

### 起動方法

```bash
# リポジトリをクローン
git clone <repository-url>
cd todo-api

# 証明書を配置（組織から取得）
cp /path/to/nscacert.pem ./certs/

# Docker Composeで起動
docker compose up --build -d

# ログ確認
docker compose logs -f api
```

### 動作確認

```bash
# ヘルスチェック
curl http://localhost:8080/health

# TODO作成
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"買い物","description":"牛乳とパンを買う"}'

# TODO一覧
curl http://localhost:8080/api/v1/todos
```

---

## API仕様

| メソッド | エンドポイント | 説明 |
|---------|--------------|------|
| GET | `/health` | ヘルスチェック |
| GET | `/api/v1/todos` | TODO一覧取得 |
| GET | `/api/v1/todos/:id` | TODO詳細取得 |
| POST | `/api/v1/todos` | TODO作成 |
| PUT | `/api/v1/todos/:id` | TODO更新 |
| DELETE | `/api/v1/todos/:id` | TODO削除 |

---

## ディレクトリ構成

```
todo-api/
├── cmd/server/main.go          # エントリーポイント
├── internal/
│   ├── config/                 # 設定管理
│   ├── database/               # DB接続プール
│   ├── handler/                # HTTPハンドラー
│   └── db/
│       ├── queries.sql         # SQLクエリ定義
│       ├── sqlc.yaml           # sqlc設定
│       └── generated/          # sqlc生成コード
├── migrations/                 # DBマイグレーション
├── certs/                      # CA証明書（Git管理外）
├── compose.yaml                # Docker Compose設定
├── Dockerfile                  # Dockerイメージ定義
├── .env.example                # 環境変数テンプレート
└── .gitignore
```

---

## 開発方法

### ローカル開発（Dockerなし）

```bash
# PostgreSQLを起動（別途インストール必要）
brew install postgresql@16
brew services start postgresql@16

# DBとマイグレーション
createdb todo_db
brew install golang-migrate
migrate -path ./migrations -database "postgres://localhost/todo_db?sslmode=disable" up

# .env作成
cp .env.example .env
# DB_HOST=localhost に編集

# 起動
go run ./cmd/server
```

### sqlc コード生成

SQLクエリを変更した場合：

```bash
cd internal/db
sqlc generate
cd ../..
```

### マイグレーション追加

```bash
# 新しいマイグレーションファイル作成
cd migrations
touch 000002_add_priority.up.sql
touch 000002_add_priority.down.sql
```

---

## トラブルシューティング

### ポート競合

```bash
lsof -i:8080
kill <PID>
```

### 証明書エラー

- `certs/nscacert.pem`が配置されているか確認
- Dockerfileで正しくコピーされているか確認

### DB接続エラー

- Docker Composeのログを確認
- `DB_HOST=db`（Docker環境）/ `localhost`（ローカル）

---

## 本番運用

### 環境変数

```env
SERVER_PORT=8080
APP_ENV=production
DB_HOST=<production-db-host>
DB_PASSWORD=<secure-password>
DB_SSLMODE=require  # SSL必須
```

### デプロイ

- Kubernetesの場合：Secretsで証明書と環境変数を管理
- ECS/Cloud Runの場合：環境変数とボリュームマウント

---

## ライセンス

MIT License

---

## 作成者

shibatoki

---

## 参考資料

- [Echo Documentation](https://echo.labstack.com/)
- [sqlc Documentation](https://docs.sqlc.dev/)
- [pgx Documentation](https://github.com/jackc/pgx)
