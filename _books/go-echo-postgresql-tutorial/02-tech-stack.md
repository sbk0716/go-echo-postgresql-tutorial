# 技術スタック紹介

このチャプターでは、このプロジェクトで使用する技術スタックを紹介します。


## 全体像

技術スタックの階層構造を図で示します：

```mermaid
graph TD
    A[Client] --> B[Echo Framework]
    B --> C[sqlc生成コード]
    C --> D[pgx/v5 Driver]
    D --> E[PostgreSQL 16]
```

各層が明確な責務を持ち、上から下へ依存関係が流れます。


## 1. Echo Framework

### なぜEchoか？

Go用のWebフレームワークは複数ありますが、Echoを選んだ理由：

**✅ メリット:**
- 高速（Ginには劣るが十分）
- ミドルウェアが豊富
- ドキュメントが充実
- コミュニティが活発

**❌ デメリット:**
- 最速ではない（実用上は問題なし）

### 主な機能

```go
// ミドルウェア
e.Use(middleware.Logger())
e.Use(middleware.Recover())

// ルーティング
e.GET("/api/v1/todos", handler.List)
e.POST("/api/v1/todos", handler.Create)
```


## 2. sqlc - SQL Compiler

### なぜsqlcか？

ORMではなくsqlcを選んだ理由：

**✅ メリット:**
- SQLを直接書ける（複雑なクエリも簡単）
- 完全な型安全性
- 高速（生SQLを実行）
- 学習コストが低い

**❌ デメリット:**
- マイグレーションは別ツール
- コード生成が必要

### 使い方

**SQLを書く:**
```sql
-- name: GetTodo :one
SELECT * FROM todos WHERE id = $1;
```

**Goコードが自動生成:**
```go
func (q *Queries) GetTodo(ctx context.Context, id int64) (Todo, error)
```


## 3. pgx/v5 - PostgreSQL Driver

### なぜpgxか？

標準の`database/sql`ではなくpgxを選んだ理由：

**✅ メリット:**
- PostgreSQL専用に最適化（2-3倍高速）
- 優れたコネクションプール
- PostgreSQL固有の型をサポート

**❌ デメリット:**
- PostgreSQL専用（MySQL等では使えない）

### 主な機能

```go
// コネクションプール
pool, _ := pgxpool.New(ctx, connString)

// 設定
cfg.MaxConns = 20
cfg.HealthCheckPeriod = 10 * time.Second
```


## 4. golang-migrate

### なぜgolang-migrateか？

マイグレーション管理を明示的に行うため：

**✅ メリット:**
- SQLファイルでバージョン管理
- up/downで双方向対応
- 本番環境に適している

**使い方:**

```sql
-- 000001_create_todos.up.sql
CREATE TABLE todos (...);

-- 000001_create_todos.down.sql
DROP TABLE todos;
```


## 5. PostgreSQL 16

### なぜPostgreSQLか？

**✅ 選定理由:**
- ACID準拠（信頼性が高い）
- JSON型サポート
- 豊富な機能
- オープンソース

### このプロジェクトでの使い方

- Docker Composeで簡単にセットアップ
- ボリュームでデータ永続化
- ヘルスチェックで起動確認


## 6. Docker Compose

### なぜDocker Composeか？

**✅ メリット:**
- 複数コンテナを一括管理
- 環境の再現性
- チーム開発で統一された環境

### 構成

```yaml
services:
  db:       # PostgreSQL
  migrate:  # マイグレーション
  api:      # Go API
```


## 技術選定のポイント

### 実務で重要な観点

| 観点 | 選定理由 |
|------|---------|
| **パフォーマンス** | pgx, sqlcで高速化 |
| **型安全性** | sqlcで完全な型チェック |
| **運用性** | マイグレーション管理が明示的 |
| **学習コスト** | SQLの知識が活かせる |
| **拡張性** | レイヤー分割で将来の拡張に対応 |


## まとめ

この技術スタックは：

✅ **モダン**: 2024-2025年時点のベストプラクティス
✅ **実績あり**: 多くの企業で採用
✅ **学習しやすい**: ドキュメントとコミュニティが充実
✅ **実務的**: 本番環境で使える

次のチャプターでは、実際に環境を構築していきます！

**Next →** Chapter 3: 環境構築
