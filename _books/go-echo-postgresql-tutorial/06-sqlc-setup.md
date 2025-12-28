# sqlcセットアップ

このチャプターでは、sqlcを使ってSQLからGoコードを自動生成します。


## sqlcとは

**SQLファイル**からGoの**型安全なコード**を自動生成するツールです。

**メリット:**
- ✅ 完全な型安全性
- ✅ SQLを直接書ける
- ✅ 高速（生SQLを実行）
- ✅ コンパイル時にエラー検出


## STEP 1: SQLクエリの定義

`internal/db/queries.sql`を作成：

```sql
-- name: ListTodos :many
SELECT id, title, description, completed, created_at, updated_at
FROM todos
ORDER BY created_at DESC;

-- name: GetTodo :one
SELECT id, title, description, completed, created_at, updated_at
FROM todos
WHERE id = $1;

-- name: CreateTodo :one
INSERT INTO todos (title, description)
VALUES ($1, $2)
RETURNING id, title, description, completed, created_at, updated_at;

-- name: UpdateTodo :one
UPDATE todos
SET
  title = COALESCE($2, title),
  description = COALESCE($3, description),
  completed = COALESCE($4, completed),
  updated_at = now()
WHERE id = $1
RETURNING id, title, description, completed, created_at, updated_at;

-- name: DeleteTodo :exec
DELETE FROM todos WHERE id = $1;
```

**クエリアノテーション:**
- `:many` → スライスを返す
- `:one` → 単一の結果を返す
- `:exec` → 結果を返さない


## STEP 2: sqlc設定ファイル

`internal/db/sqlc.yaml`を作成：

```yaml
version: "2"
sql:
  - engine: "postgresql"
    schema: "../../migrations"
    queries: "queries.sql"
    gen:
      go:
        package: "generated"
        out: "generated"
        sql_package: "pgx/v5"
```

**設定の意味:**
- `schema`: マイグレーションファイルの場所
- `queries`: SQLクエリファイル
- `out`: 生成コードの出力先
- `sql_package`: pgx/v5を使用


## STEP 3: コード生成

```bash
cd internal/db
sqlc generate
cd ../..
```

**生成されるファイル:**
```
internal/db/generated/
├── db.go          # Queries構造体
├── models.go      # Todo構造体
└── queries.sql.go # クエリメソッド
```

**生成されるコードの例:**

```go
// models.go
type Todo struct {
    ID          int64
    Title       string
    Description string
    Completed   bool
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

// queries.sql.go
func (q *Queries) GetTodo(ctx context.Context, id int64) (Todo, error) {
    // 型安全なクエリ実行
}
```


## COALESCEの理解

`UpdateTodo`クエリで使っている`COALESCE`について：

```sql
title = COALESCE($2, title)
```

**意味:**
- $2がNULLなら現在のtitleを使う
- $2がNULLでなければ$2を使う

**目的:**
- 部分更新を実現
- 指定されたフィールドだけ更新


## sqlcのベストプラクティス

### 1. Gitにコミットする

```bash
git add internal/db/generated/
git commit -m "chore: update generated code"
```

**理由:**
- チーム全員が同じコードを使用
- コードレビューで変更を確認可能

### 2. クエリ名は明確に

```sql
-- Good
-- name: GetTodo :one
-- name: ListCompletedTodos :many

-- Bad
-- name: Get :one
-- name: List :many
```

### 3. RETURNINGを活用

```sql
INSERT INTO todos (...)
VALUES (...)
RETURNING *;  -- 作成されたレコードを返す
```

- 追加のSELECTが不要
- パフォーマンス向上


## まとめ

sqlcのセットアップが完了しました！

✅ SQLクエリの定義
✅ sqlc設定ファイル作成
✅ コード生成
✅ 型安全なDB操作の準備完了

次のチャプターでは、EchoでAPIを実装します。

**Next →** Chapter 7: API実装
