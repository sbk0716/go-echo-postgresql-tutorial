# Docker化

このチャプターでは、APIをDockerコンテナ化します。


## Dockerfileの作成

`Dockerfile`を作成：

```dockerfile
# ===== ビルドステージ =====
FROM golang:1.25-alpine AS builder

RUN apk --no-cache add ca-certificates git

# 組織固有の証明書を組み込み
COPY certs/sample_cacert.pem /usr/local/share/ca-certificates/nscacert.crt
RUN update-ca-certificates

ENV GOPROXY=https://proxy.golang.org,direct
ENV GOPRIVATE=""

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o todo-api ./cmd/server

# ===== 実行ステージ =====
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

# 実行ステージにも証明書を反映
COPY certs/sample_cacert.pem /usr/local/share/ca-certificates/nscacert.crt
RUN update-ca-certificates

ENV TZ=Asia/Tokyo
WORKDIR /app

COPY --from=builder /app/todo-api ./todo-api

RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser && \
    chown -R appuser:appuser /app
USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

CMD ["./todo-api"]
```

**ポイント:**
- マルチステージビルド（イメージサイズ削減）
- CA証明書をビルド・実行両ステージで設定
- 非rootユーザーで実行（セキュリティ）
- ヘルスチェック機能


## Docker Compose更新

`compose.yaml`にapiサービスを追加：

```yaml
services:
  # ... db, migrate（既存）
  
  api:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    environment:
      SERVER_PORT: 8080
      APP_ENV: development
      DB_HOST: db  # ← サービス名
      DB_PORT: 5432
      DB_USER: postgres
      DB_PASSWORD: postgres
      DB_NAME: todo_db
      DB_SSLMODE: disable
      TZ: Asia/Tokyo
    depends_on:
      migrate:
        condition: service_completed_successfully
      db:
        condition: service_healthy
```

**重要な設定:**
- `DB_HOST: db` - Docker内部ではサービス名でアクセス
- `depends_on` - 起動順序を制御

### 起動順序の可視化

Docker Composeによるサービスの起動順序を図で確認しましょう：

```mermaid
sequenceDiagram
    autonumber
    participant DB as PostgreSQL
    participant M as Migrate
    participant API as API Server
    
    Note over DB: コンテナ起動
    DB->>DB: ヘルスチェック待機
    Note over DB: healthy状態に
    
    Note over M: マイグレーション開始
    M->>DB: テーブル作成
    DB-->>M: 完了応答
    Note over M: 正常終了
    
    Note over API: API起動開始
    API->>DB: DB接続確認
    DB-->>API: 接続成功
    Note over API: サーバー起動完了
```

この順序により、API起動時には必ずDBとテーブルが準備された状態になります。


## マルチステージビルドの仕組み

### ビルドステージ

```dockerfile
FROM golang:1.25-alpine AS builder
# Go SDKでバイナリをビルド（約500MB）
```

### 実行ステージ

```dockerfile
FROM alpine:latest
COPY --from=builder /app/todo-api ./
# バイナリだけコピー（約20MB）
```

**効果:**
- イメージサイズ: 500MB → 20MB（約25分の1）
- デプロイ高速化
- セキュリティ向上


## CA証明書の組み込み

### なぜ2箇所で設定？

**ビルドステージ:**
```dockerfile
COPY certs/sample_cacert.pem /usr/local/share/ca-certificates/nscacert.crt
RUN update-ca-certificates
```
→ `go mod download`時のHTTPS通信用

**実行ステージ:**
```dockerfile
COPY certs/sample_cacert.pem /usr/local/share/ca-certificates/nscacert.crt
RUN update-ca-certificates
```
→ アプリが外部APIにリクエストする場合用


## ヘルスチェック

```dockerfile
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --spider http://localhost:8080/health || exit 1
```

**設定の意味:**
- 30秒ごとにチェック
- 3秒でタイムアウト
- 起動後5秒は猶予期間
- 3回失敗でunhealthy

**確認方法:**
```bash
docker ps
# STATUS列に(healthy)と表示されれば成功
```


## まとめ

Docker化が完了しました！

✅ Dockerfile作成（マルチステージビルド）
✅ CA証明書の組み込み
✅ compose.yamlへのapi追加
✅ ヘルスチェック設定

次のチャプターでは、実際に起動して動作確認します。

**Next →** Chapter 9: 動作確認
