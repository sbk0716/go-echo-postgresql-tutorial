# 動作確認

このチャプターでは、作成したAPIを起動して全エンドポイントをテストします。


## APIリクエストの流れ

全エンドポイントをテストする前に、リクエストがどのように処理されるか確認しましょう：

```mermaid
sequenceDiagram
    autonumber
    participant C as Client
    participant E as Echo API
    participant S as sqlc
    participant D as PostgreSQL
    
    C->>E: TODO作成を依頼
    E->>E: バリデーション実行
    E->>S: CreateTodo呼び出し
    S->>D: INSERTクエリ実行
    D-->>S: 作成結果を返却
    S-->>E: Todo構造体で応答
    E-->>C: JSON形式で応答
```

この流れを理解した上で、各エンドポイントをテストしていきます。


## 起動

```bash
docker compose up --build -d
```

**ログ確認:**
```bash
docker compose logs -f migrate  # マイグレーション確認
docker compose logs -f api      # API起動確認
```

**期待されるログ:**
- migrate: `1/u create_todos (xx.xxms)`
- api: `⇨ http server started on [::]:8080`


## コンテナ状態確認

```bash
docker ps
```

**期待される出力:**
```
CONTAINER ID   IMAGE            STATUS
xxx            todo-api-api     Up (healthy)
xxx            postgres:16      Up (healthy)
```


## 全エンドポイントのテスト

### 1. ヘルスチェック

```bash
curl http://localhost:8080/health
```

**期待される出力:**
```json
{"status":"OK","time":"2025-12-29T04:00:00+09:00"}
```


### 2. TODO作成

```bash
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"買い物に行く","description":"牛乳とパンを買う"}'
```

**期待される出力:**
```json
{
  "ID":1,
  "Title":"買い物に行く",
  "Description":"牛乳とパンを買う",
  "Completed":false,
  "CreatedAt":"2025-12-29T04:00:00+09:00",
  "UpdatedAt":"2025-12-29T04:00:00+09:00"
}
```


### 3. TODO一覧取得

```bash
curl http://localhost:8080/api/v1/todos
```

**期待される出力:**
```json
[
  {
    "ID":1,
    "Title":"買い物に行く",
    "Description":"牛乳とパンを買う",
    "Completed":false,
    "CreatedAt":"...",
    "UpdatedAt":"..."
  }
]
```


### 4. TODO詳細取得

```bash
curl http://localhost:8080/api/v1/todos/1
```

**期待される出力:**
```json
{
  "ID":1,
  "Title":"買い物に行く",
  "Description":"牛乳とパンを買う",
  "Completed":false,
  "CreatedAt":"...",
  "UpdatedAt":"..."
}
```


### 5. TODO更新（完了にする）

```bash
curl -X PUT http://localhost:8080/api/v1/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"completed":true}'
```

**期待される出力:**
```json
{
  "ID":1,
  "Title":"買い物に行く",
  "Description":"牛乳とパンを買う",
  "Completed":true,
  "CreatedAt":"...",
  "UpdatedAt":"2025-12-29T04:01:00+09:00"
}
```

**💡 ポイント:** `UpdatedAt`が更新されていることに注目！


### 6. TODO削除

```bash
curl -X DELETE http://localhost:8080/api/v1/todos/1
```

**期待される出力:**
```json
{"message":"TODOを削除しました"}
```


### 7. 削除後の確認

```bash
curl http://localhost:8080/api/v1/todos
```

**期待される出力:**
```json
null
```

または空の配列`[]`


## トラブルシューティング

### コンテナが起動しない

```bash
# ログを確認
docker compose logs api

# よくある原因:
# - ポート競合
# - DB接続エラー
# - 環境変数の設定ミス
```

### ポート競合

```bash
# 既存プロセスの確認
lsof -i:8080

# 停止
docker compose down
```

### 証明書エラー

```
x509: certificate signed by unknown authority
```

→ `certs/sample_cacert.pem`が正しく配置されているか確認


## コンテナの停止

```bash
# 停止（データは残る）
docker compose down

# データごと削除
docker compose down -v
```


## まとめ

全エンドポイントの動作確認が完了しました！

✅ ヘルスチェック
✅ TODO作成
✅ TODO一覧取得
✅ TODO詳細取得
✅ TODO更新
✅ TODO削除

次のチャプターでは、アーキテクチャを深掘りします。

**Next →** Chapter 10: アーキテクチャ深掘り
