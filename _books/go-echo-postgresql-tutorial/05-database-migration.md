# データベース・マイグレーション

このチャプターでは、PostgreSQLのセットアップとマイグレーションを行います。


## Docker Compose設定

`compose.yaml`を作成します：

```yaml
services:
  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: todo_db
      TZ: Asia/Tokyo
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 5s
      timeout: 3s
      retries: 10

  migrate:
    image: migrate/migrate:v4.17.1
    depends_on:
      db:
        condition: service_healthy
    volumes:
      - ./migrations:/migrations:ro
    command:
      [
        "-path", "/migrations",
        "-database", "postgres://postgres:postgres@db:5432/todo_db?sslmode=disable",
        "up"
      ]

volumes:
  postgres_data:
```

**ポイント:**
- `depends_on`でdbがhealthyになってから実行
- マイグレーションは`:ro`（読み取り専用）でマウント


## マイグレーションファイル作成

### up ファイル（テーブル作成）

`migrations/000001_create_todos.up.sql`

```sql
CREATE TABLE IF NOT EXISTS todos (
  id BIGSERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  completed BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_todos_created_at ON todos(created_at DESC);
```

**解説:**
- `BIGSERIAL`: 自動採番されるID
- `TIMESTAMPTZ`: タイムゾーン付きタイムスタンプ
- `DEFAULT now()`: レコード作成時に自動設定
- `INDEX`: 作成日時での検索を高速化


### down ファイル（ロールバック用）

`migrations/000001_create_todos.down.sql`

```sql
DROP TABLE IF EXISTS todos;
```

**なぜdownが必要？**
- マイグレーションを戻す必要がある場合に使用
- テスト環境のリセット
- 本番でのロールバック


## マイグレーションのテスト

### ローカルでテスト（オプション）

```bash
# DBコンテナだけ起動
docker compose up db -d

# マイグレーション実行
docker compose up migrate

# 成功したら以下が表示:
# migrate-1 | 1/u create_todos (xx.xxms)
# migrate-1 exited with code 0
```


## マイグレーションの仕組み

### バージョン管理

```
000001_create_todos.up.sql   # バージョン1
000002_add_priority.up.sql   # バージョン2
000003_add_user_id.up.sql    # バージョン3
```

**命名規則:**
- `000001_`: バージョン番号（6桁）
- `create_todos`: 説明（アンダースコア区切り）
- `.up.sql`: アップマイグレーション

### schema_migrationsテーブル

golang-migrateは自動的に管理テーブルを作成：

```sql
SELECT * FROM schema_migrations;
```

| version | dirty |
|---------|-------|
| 1 | false |

- `version`: 現在のバージョン
- `dirty`: マイグレーション失敗時にtrue


## まとめ

データベースとマイグレーションのセットアップが完了しました！

✅ Docker Composeでの設定
✅ マイグレーションファイル作成（up/down）
✅ インデックスの設定
✅ バージョン管理の理解

次のチャプターでは、sqlcをセットアップしてSQLからGoコードを生成します。

**Next →** Chapter 6: sqlcセットアップ
