# API実装

このチャプターでは、Echoを使ってREST APIを実装します。


## STEP 1: 依存関係のインストール

```bash
go get github.com/labstack/echo/v4
go get github.com/labstack/echo/v4/middleware
go get github.com/jackc/pgx/v5/pgxpool
go get github.com/ilyakaznacheev/cleanenv
```

**インストールされるパッケージ:**
- Echo: Webフレームワーク
- pgxpool: PostgreSQL接続プール
- cleanenv: 環境変数読み込み


## STEP 2: 設定管理（config.go）

`internal/config/config.go`を作成：

```go
package config

import (
	"fmt"
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	ServerPort string `env:"SERVER_PORT" env-default:"8080"`
	AppEnv     string `env:"APP_ENV" env-default:"development"`
	
	DBHost    string `env:"DB_HOST" env-default:"localhost"`
	DBPort    string `env:"DB_PORT" env-default:"5432"`
	DBUser    string `env:"DB_USER" env-default:"postgres"`
	DBPass    string `env:"DB_PASSWORD" env-default:"postgres"`
	DBName    string `env:"DB_NAME" env-default:"todo_db"`
	DBSSLMode string `env:"DB_SSLMODE" env-default:"disable"`
}

func Load() (Config, error) {
	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) DBURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode)
}
```


## STEP 3: DB接続プール（database/pool.go）

`internal/database/pool.go`を作成：

```go
package database

import (
	"context"
	"fmt"
	"time"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, dbURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return nil, fmt.Errorf("parse db url: %w", err)
	}

	cfg.MaxConns = 20
	cfg.MinConns = 2
	cfg.HealthCheckPeriod = 10 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	ctxPing, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := pool.Ping(ctxPing); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return pool, nil
}
```


## STEP 4: TodoハンドラーStep（handler/todo_handler.go）

`internal/handler/todo_handler.go`を作成：

ポイントだけ抜粋：

```go
package handler

type TodoHandler struct {
	q *generated.Queries
}

func NewTodoHandler(q *generated.Queries) *TodoHandler {
	return &TodoHandler{q: q}
}

// List - TODO一覧取得
func (h *TodoHandler) List(c echo.Context) error {
	todos, err := h.q.ListTodos(c.Request().Context())
	if err != nil {
		return c.JSON(500, map[string]any{"message": "取得失敗"})
	}
	return c.JSON(200, todos)
}

// Create - TODO作成
func (h *TodoHandler) Create(c echo.Context) error {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	
	if err := c.Bind(&req); err != nil {
		return c.JSON(400, map[string]any{"message": "形式エラー"})
	}
	
	// バリデーション
	if len(req.Title) == 0 || len(req.Title) > 100 {
		return c.JSON(400, map[string]any{"message": "titleは1-100文字"})
	}
	
	todo, err := h.q.CreateTodo(c.Request().Context(), CreateTodoParams{
		Title: req.Title,
		Description: req.Description,
	})
	
	return c.JSON(201, todo)
}
```

**完全なコードはecho-tutorial.mdを参照してください。**


## STEP 5: main.go（サーバー起動）

`cmd/server/main.go`を作成：

```go
package main

import (
	"context"
	"log"
	"time"
	
	"example.com/todo-api/internal/config"
	"example.com/todo-api/internal/database"
	"example.com/todo-api/internal/db/generated"
	"example.com/todo-api/internal/handler"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// 1. 設定読み込み
	cfg, _ := config.Load()
	
	// 2. DB接続
	ctx := context.Background()
	pool, _ := database.NewPool(ctx, cfg.DBURL())
	defer pool.Close()
	
	// 3. ハンドラー作成
	q := generated.New(pool)
	todoHandler := handler.NewTodoHandler(q)
	
	// 4. Echoサーバー設定
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	
	// 5. ルーティング
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "OK"})
	})
	
	api := e.Group("/api/v1")
	todos := api.Group("/todos")
	todos.GET("", todoHandler.List)
	todos.POST("", todoHandler.Create)
	todos.PUT("/:id", todoHandler.Update)
	todos.DELETE("/:id", todoHandler.Delete)
	
	// 6. 起動
	e.Start(":" + cfg.ServerPort)
}
```

**完全なコード（グレースフルシャットダウン含む）はecho-tutorial.mdを参照。**


## まとめ

APIの実装が完了しました！

✅ 依存関係インストール
✅ 設定管理
✅ DB接続プール
✅ Todoハンドラー
✅ main.go（サーバー起動）

次のチャプターでは、Dockerコンテナ化します。

**Next →** Chapter 8: Docker化
