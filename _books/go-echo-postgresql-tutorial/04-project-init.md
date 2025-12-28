# プロジェクト初期化

このチャプターでは、TODO APIプロジェクトの土台を作ります。


## ディレクトリ構成の全体像

最終的に以下の構成になります：

```text
todo-api/
├── cmd/server/main.go          # エントリーポイント
├── internal/                   # プライベートパッケージ
│   ├── config/config.go
│   ├── database/pool.go
│   ├── handler/todo_handler.go
│   └── db/
│       ├── queries.sql
│       ├── sqlc.yaml
│       └── generated/
├── migrations/                 # DBマイグレーション
├── certs/sample_cacert.pem         # 組織証明書
├── .env.example
├── compose.yaml
├── Dockerfile
├── go.mod
└── go.sum
```


## STEP 1: プロジェクトディレクトリ作成

```bash
# プロジェクトルート作成
mkdir -p ~/Desktop/todo-api
cd ~/Desktop/todo-api

# Go Modulesの初期化
go mod init example.com/todo-api
```

**go.modが作成されます:**
```go
module example.com/todo-api

go 1.25
```

**💡 モジュール名について:**
- 実際のプロジェクトでは`github.com/your-name/todo-api`など
- このチュートリアルでは`example.com/todo-api`を使用


## STEP 2: ディレクトリ構造作成

```bash
# 必要なディレクトリを一括作成
mkdir -p cmd/server \
         internal/{config,database,handler,db} \
         migrations \
         certs
```

**確認:**
```bash
tree -L 2
# または
ls -R
```


## STEP 3: 組織CA証明書の配置

```bash
# 証明書を配置（組織から取得したファイル）
cp /path/to/sample_cacert.pem ./certs/sample_cacert.pem

# 確認
ls -la certs/sample_cacert.pem
```

**⚠️ 重要:**
この証明書がないと、Docker ビルド時にHTTPS通信でエラーが発生します。


## STEP 4: 環境変数テンプレート作成

`.env.example`を作成します：

```env
SERVER_PORT=8080
APP_ENV=development

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=todo_db
DB_SSLMODE=disable
```

**用途:**
- Docker Compose環境では不要（compose.yamlで設定）
- ローカル開発時に`.env`としてコピーして使用


## プロジェクト構成の意図

### cmd/ ディレクトリ

**役割**: アプリケーションのエントリーポイント（main関数）

- 複数のコマンドを持つ場合に分離
- 例: `cmd/server/`, `cmd/worker/`, `cmd/cli/`

### internal/ ディレクトリ

**役割**: このプロジェクト専用のパッケージ

**Goの特別なルール:**
- `internal/`配下は外部からimportできない
- カプセル化・情報隠蔽に有効

### migrations/ ディレクトリ

**役割**: データベーススキーマのバージョン管理

- SQLファイルで管理
- up/down両方を用意


## まとめ

プロジェクトの骨格ができました！

✅ Go Modulesの初期化
✅ ディレクトリ構造の作成
✅ 証明書の配置
✅ 環境変数テンプレート作成

次のチャプターでは、データベースとマイグレーションを設定します。

**Next →** Chapter 5: データベース・マイグレーション
