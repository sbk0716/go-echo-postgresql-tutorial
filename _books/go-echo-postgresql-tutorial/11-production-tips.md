# 本番運用Tips

このチャプターでは、本番環境への展開時の注意点とベストプラクティスを紹介します。


## セキュリティ

### 1. 環境変数の管理

**❌ ダメな例:**
```yaml
environment:
  DB_PASSWORD: "plaintext-password"  # ハードコード
```

**✅ 良い例:**
```yaml
environment:
  DB_PASSWORD: ${DB_PASSWORD}  # 環境変数から取得
```

または、AWS Secrets Manager、HashiCorp Vaultなどを使用。


### 2. SSL/TLS通信

**開発環境:**
```env
DB_SSLMODE=disable
```

**本番環境:**
```env
DB_SSLMODE=require  # SSL必須
```


### 3. レート制限

```go
import "github.com/labstack/echo/v4/middleware"

e.Use(middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(20)))
// 1秒あたり20リクエストまで
```


## パフォーマンス

### 1. コネクションプールの調整

```go
cfg.MaxConns = runtime.NumCPU() * 4  // CPU数に応じて調整
cfg.MinConns = 5
```

**モニタリング:**
```sql
SELECT count(*) FROM pg_stat_activity WHERE datname = 'todo_db';
```


### 2. インデックスの最適化

```sql
-- 頻繁に検索されるカラムにインデックス
CREATE INDEX idx_todos_completed ON todos(completed);

-- 複合インデックス
CREATE INDEX idx_todos_user_created ON todos(user_id, created_at DESC);
```

**EXPLAIN ANALYZEで分析:**
```sql
EXPLAIN ANALYZE SELECT * FROM todos WHERE completed = true;
```


### 3. ログレベルの調整

```go
if cfg.AppEnv == "production" {
    e.Logger.SetLevel(log.WARN)  // 本番はWARN以上のみ
} else {
    e.Logger.SetLevel(log.DEBUG)  // 開発はDEBUG
}
```


## 監視・可観測性

### 1. ヘルスチェックエンドポイント

```go
e.GET("/health", func(c echo.Context) error {
    // DB接続確認
    if err := pool.Ping(ctx); err != nil {
        return c.JSON(503, map[string]string{"status": "unhealthy"})
    }
    return c.JSON(200, map[string]string{"status": "OK"})
})
```


### 2. メトリクス収集（Prometheus）

```go
import "github.com/labstack/echo-contrib/prometheus"

p := prometheus.NewPrometheus("echo", nil)
p.Use(e)
```

**収集されるメトリクス:**
- リクエスト数
- レスポンスタイム
- エラー率


### 3. 構造化ログ

```go
import "github.com/rs/zerolog/log"

log.Info().
    Str("method", "GET").
    Str("path", "/api/v1/todos").
    Int("status", 200).
    Dur("latency", duration).
    Msg("request completed")
```

**メリット:**
- JSON形式で出力
- ログ分析ツール（ELK, Datadog）で解析可能


## バックアップ・リカバリ

### 定期バックアップ

```bash
#!/bin/bash
# backup.sh

DATE=$(date +%Y%m%d_%H%M%S)
docker exec todo-api-db-1 pg_dump -U postgres todo_db > backup_$DATE.sql

# 7日以上古いバックアップを削除
find . -name "backup_*.sql" -mtime +7 -delete
```

**cron設定:**
```
0 2 * * * /path/to/backup.sh
```


### リストア手順

```bash
# バックアップから復元
docker exec -i todo-api-db-1 psql -U postgres todo_db < backup_20251229.sql
```


## マイグレーション管理

### 本番での実行手順

**❌ 自動実行は避ける:**
- リスクが高い
- ロールバックが困難

**✅ 手動実行を推奨:**

```bash
# 1. バックアップ
./backup.sh

# 2. ステージング環境でテスト
migrate -path ./migrations -database "postgres://staging/..." up

# 3. レビュー・承認

# 4. 本番実行（ピーク時間外）
migrate -path ./migrations -database "postgres://prod/..." up

# 5. 動作確認

# 6. 問題があればロールバック
migrate -path ./migrations -database "postgres://prod/..." down 1
```


## デプロイ戦略

### ブルーグリーンデプロイ

```
[Blue環境] ← 現在稼働中
[Green環境] ← 新バージョンをデプロイ

↓ テスト成功

[Blue環境] ← 切り離し
[Green環境] ← トラフィック切り替え
```

**メリット:**
- ダウンタイムゼロ
- 簡単にロールバック可能


## チェックリスト

### デプロイ前

- [ ] すべてのテストがパス
- [ ] ステージング環境で動作確認
- [ ] DBマイグレーションのレビュー
- [ ] バックアップの取得
- [ ] ロールバック手順の確認

### デプロイ後

- [ ] ヘルスチェック確認
- [ ] ログ監視（エラーがないか）
- [ ] メトリクス確認（レスポンスタイム等）
- [ ] 主要APIの動作確認


## まとめ

本番運用の準備ができました！

✅ セキュリティ対策
✅ パフォーマンス最適化
✅ 監視・ロギング
✅ バックアップ・リカバリ
✅ マイグレーション管理
✅ デプロイ戦略

次のチャプターでは、よくある質問をまとめています。

**Next →** Chapter 12: FAQ
