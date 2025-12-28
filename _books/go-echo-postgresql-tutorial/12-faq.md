# FAQ - よくある質問

このチャプターでは、実装中によく出る質問をまとめています。


## 技術選定について

### Q. なぜORMではなくsqlcを使うのですか？

**パフォーマンス重視**だからです：

- sqlcは生SQLを実行（ORMより2-3倍高速）
- 複雑なクエリも自由に書ける
- SQLの知識があればすぐ使える

ただし、チームがSQLに不慣れな場合はGORMなどのORMも良い選択です。


### Q. Echoとgin、どちらを選ぶべきですか？

どちらも excellent な選択です：

| 項目 | Echo | Gin |
|------|------|-----|
| **速度** | 高速 | 最速 |
| **ミドルウェア** | 豊富 | シンプル |
| **学習曲線** | 緩やか | 緩やか |

パフォーマンス差は微々たるもの。チームの好みで選んでOKです。


## 開発環境について

### Q. Dockerを使わずローカルだけで開発できますか？

できます！

```bash
# PostgreSQLインストール
brew install postgresql@16
brew services start postgresql@16

# DB作成
createdb todo_db

# マイグレーション
brew install golang-migrate
migrate -path ./migrations -database "postgres://localhost/todo_db?sslmode=disable" up

# .env作成
cp .env.example .env

# 起動
go run ./cmd/server
```


### Q. sqlc generateはいつ実行しますか？

以下のタイミングで実行：

1. SQLクエリを変更した時
2. マイグレーションを追加した時
3. 初回セットアップ時

```bash
cd internal/db
sqlc generate
cd ../..
```

生成されたコードはGitにコミットしてチームで共有します。


## エラー対処について

### Q. "bind: address already in use" エラーが出ます

ポート8080が使用中です：

```bash
# プロセス確認
lsof -i:8080

# 停止
kill <PID>

# またはポート変更
ports:
  - "8081:8080"
```


### Q. "could not import .../generated" エラー

sqlc generateを実行していません：

```bash
cd internal/db
sqlc generate
```


### Q. 証明書エラーが出ます

```
x509: certificate signed by unknown authority
```

**チェック項目:**
1. `certs/sample_cacert.pem`が存在するか
2. Dockerfileでコピーされているか
3. `update-ca-certificates`が実行されているか


## データベースについて

### Q. コネクションプールの設定値は？

基本的な考え方：

```
MaxConns = CPU数 × 2〜4
MinConns = 2〜5
```

例: 4コアサーバー → MaxConns=8〜16

実測してチューニングするのがベスト。


### Q. トランザクションはどう扱う？

pgx/v5のトランザクションを使用：

```go
tx, _ := pool.Begin(ctx)
defer tx.Rollback(ctx)

qtx := q.WithTx(tx)
qtx.CreateTodo(ctx, params)
qtx.UpdateUser(ctx, userParams)

tx.Commit(ctx)
```


## 本番運用について

### Q. マイグレーションは自動実行すべき？

環境によって異なります：

- **開発**: ✅ 自動OK
- **ステージング**: △ 慎重に
- **本番**: ❌ 手動推奨

本番では必ずレビュー＋承認プロセスを経てください。


### Q. 本番デプロイの注意点は？

**セキュリティ:**
- [ ] パスワードはSecrets Manager等で管理
- [ ] SSL/TLS有効化（`DB_SSLMODE=require`）
- [ ] 認証・認可の実装
- [ ] レート制限

**監視:**
- [ ] ヘルスチェック監視
- [ ] メトリクス収集（Prometheus）
- [ ] ログ集約（ELK）

**バックアップ:**
- [ ] 定期バックアップ
- [ ] リストア手順の確認


## 次のステップについて

### Q. 認証機能を追加するには？

JWT推奨：

```bash
go get github.com/golang-jwt/jwt/v5
```

```go
todos := api.Group("/todos")
todos.Use(middleware.JWT([]byte("secret")))
```


### Q. ページネーションは？

LIMIT/OFFSETを使用：

```sql
-- name: ListTodosWithPagination :many
SELECT * FROM todos
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;
```

```go
page, _ := strconv.Atoi(c.QueryParam("page"))
limit := 10
offset := page * limit
```


### Q. テストはどう書く？

モックを使ったユニットテスト：

```go
type MockQueries struct {
    mock.Mock
}

func TestListTodos(t *testing.T) {
    mockQ := new(MockQueries)
    mockQ.On("ListTodos", mock.Anything).Return([]Todo{}, nil)
    
    handler := NewTodoHandler(mockQ)
    // テスト...
}
```


## まとめ

その他の質問は：

- 公式ドキュメントを確認
- Stack Overflowで検索
- GitHubでIssueを作成
- 先輩エンジニアに相談

**わからないことは恥ずかしいことではありません。どんどん質問しましょう！**

**Next →** Chapter 13: おわりに
