# アーキテクチャ深掘り

このチャプターでは、実装したAPIの設計思想を深掘りします。


## レイヤーアーキテクチャ

### 構造

アプリケーションは3つのレイヤーに分かれています：

```mermaid
graph TD
    A[Handler Layer<br/>HTTPリクエスト処理] --> B[Data Access Layer<br/>DB操作]
    B --> C[Infrastructure Layer<br/>DB接続・設定]
```

各レイヤーは上位から下位への一方向の依存関係を持ちます。

### 各層の責務

| 層 | 責務 | やってはいけないこと |
|---|------|------------------|
| Handler | HTTPリクエスト処理 | 直接SQL実行 |
| Data Access | DB操作 | HTTPレスポンス生成 |
| Infrastructure | 設定・接続管理 | ビジネスロジック |


## 依存性注入（DI）

### なぜDIか？

**悪い例:**
```go
func (h *TodoHandler) List(c echo.Context) error {
    // ハンドラー内でDB接続作成
    pool, _ := pgxpool.New(...)  // テストできない！
}
```

**良い例:**
```go
type TodoHandler struct {
    q *generated.Queries  // 外から注入
}

func NewTodoHandler(q *generated.Queries) *TodoHandler {
    return &TodoHandler{q: q}
}
```

**メリット:**
- テスト時にモックを注入可能
- 依存関係が明確
- 疎結合な設計


## cmd/ vs internal/

### internal/の特別なルール

Goの言語仕様で定められた特別なディレクトリ：

```
// ✅ OK: 同じモジュール内
example.com/todo-api/cmd/server → example.com/todo-api/internal/handler

// ❌ NG: 別モジュールから
github.com/other/project → example.com/todo-api/internal/handler
// → コンパイルエラー
```

**効果:**
- カプセル化
- 外部への影響を限定


## エラーハンドリング戦略

### エラーの分類

```go
todo, err := h.q.GetTodo(ctx, id)
if err != nil {
    // ケース1: データなし → 404
    if errors.Is(err, pgx.ErrNoRows) {
        return c.JSON(404, ...)
    }
    // ケース2: その他 → 500
    return c.JSON(500, ...)
}
```

**ステータスコードの使い分け:**
- 400: クライアントエラー（バリデーション等）
- 404: リソースが見つからない
- 500: サーバーエラー


## Context の使い方

### 2種類のContext

```go
func (h *TodoHandler) List(c echo.Context) error {
    // 1. echo.Context: HTTPリクエスト/レスポンス
    c.Bind(...)
    c.JSON(...)
    
    // 2. context.Context: タイムアウト・キャンセル
    todos, err := h.q.ListTodos(c.Request().Context())
}
```

**なぜ分ける？**
- 責務の分離
- Echoに依存しないDB操作


## グレースフルシャットダウン

### 実装の流れ

```go
// 1. サーバーをgoroutineで起動
go func() {
    e.Start(":8080")
}()

// 2. シグナル待機
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

// 3. シャットダウン（10秒以内）
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
e.Shutdown(ctx)
```

**重要性:**
- 処理中のリクエストを完了
- DB接続を正しくクローズ
- データの一貫性を保つ


## スケーラビリティ

### 現在の構成

```
handler → db/generated
```

シンプルで小規模プロジェクトに最適。

### 将来の拡張

```
handler → service → repository → db/generated
```

**いつ拡張するか:**
- ビジネスロジックが複雑化
- 複数テーブルを横断する処理が増加
- テストの複雑さが増加


## まとめ

アーキテクチャの設計思想を理解しました！

✅ レイヤーアーキテクチャ
✅ 依存性注入
✅ エラーハンドリング戦略
✅ Contextの使い分け
✅ グレースフルシャットダウン
✅ 将来の拡張性

次のチャプターでは、本番運用のTipsを紹介します。

**Next →** Chapter 11: 本番運用Tips
