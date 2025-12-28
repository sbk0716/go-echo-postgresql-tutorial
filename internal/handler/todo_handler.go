package handler

import (
	"errors"
	"net/http"
	"strconv"

	"example.com/todo-api/internal/db/generated"
	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

type TodoHandler struct {
	q *generated.Queries
}

func NewTodoHandler(q *generated.Queries) *TodoHandler {
	return &TodoHandler{q: q}
}

type createTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type updateTodoRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Completed   *bool   `json:"completed"`
}

func (h *TodoHandler) List(c echo.Context) error {
	todos, err := h.q.ListTodos(c.Request().Context())
	if err != nil {
		return c.JSON(500, map[string]any{"message": "TODOの取得に失敗しました", "error": err.Error()})
	}
	return c.JSON(200, todos)
}

func (h *TodoHandler) Get(c echo.Context) error {
	id64, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id64 <= 0 {
		return c.JSON(400, map[string]any{"message": "無効なIDです"})
	}

	todo, err := h.q.GetTodo(c.Request().Context(), id64)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.JSON(404, map[string]any{"message": "TODOが見つかりません"})
		}
		return c.JSON(500, map[string]any{"message": "TODOの取得に失敗しました", "error": err.Error()})
	}

	return c.JSON(200, todo)
}

func (h *TodoHandler) Create(c echo.Context) error {
	var req createTodoRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(400, map[string]any{"message": "リクエストの形式が正しくありません", "error": err.Error()})
	}

	if len(req.Title) == 0 || len(req.Title) > 100 {
		return c.JSON(400, map[string]any{"message": "title は1〜100文字で入力してください"})
	}
	if len(req.Description) > 500 {
		return c.JSON(400, map[string]any{"message": "description は500文字以内で入力してください"})
	}

	todo, err := h.q.CreateTodo(c.Request().Context(), generated.CreateTodoParams{
		Title:       req.Title,
		Description: req.Description,
	})
	if err != nil {
		return c.JSON(500, map[string]any{"message": "TODOの作成に失敗しました", "error": err.Error()})
	}

	return c.JSON(http.StatusCreated, todo)
}

func (h *TodoHandler) Update(c echo.Context) error {
	id64, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id64 <= 0 {
		return c.JSON(400, map[string]any{"message": "無効なIDです"})
	}

	var req updateTodoRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(400, map[string]any{"message": "リクエストの形式が正しくありません", "error": err.Error()})
	}

	if req.Title != nil && (len(*req.Title) == 0 || len(*req.Title) > 100) {
		return c.JSON(400, map[string]any{"message": "title は1〜100文字で入力してください"})
	}
	if req.Description != nil && len(*req.Description) > 500 {
		return c.JSON(400, map[string]any{"message": "description は500文字以内で入力してください"})
	}

	// 既存のTODOを取得
	existingTodo, err := h.q.GetTodo(c.Request().Context(), id64)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.JSON(404, map[string]any{"message": "TODOが見つかりません"})
		}
		return c.JSON(500, map[string]any{"message": "TODOの取得に失敗しました", "error": err.Error()})
	}

	// ポインタ型から実際の値を取得（nilの場合は既存の値を使用）
	title := existingTodo.Title
	if req.Title != nil {
		title = *req.Title
	}
	description := existingTodo.Description
	if req.Description != nil {
		description = *req.Description
	}
	completed := existingTodo.Completed
	if req.Completed != nil {
		completed = *req.Completed
	}

	todo, err := h.q.UpdateTodo(c.Request().Context(), generated.UpdateTodoParams{
		ID:          id64,
		Title:       title,
		Description: description,
		Completed:   completed,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.JSON(404, map[string]any{"message": "TODOが見つかりません"})
		}
		return c.JSON(500, map[string]any{"message": "TODOの更新に失敗しました", "error": err.Error()})
	}

	return c.JSON(200, todo)
}

func (h *TodoHandler) Delete(c echo.Context) error {
	id64, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id64 <= 0 {
		return c.JSON(400, map[string]any{"message": "無効なIDです"})
	}

	if err := h.q.DeleteTodo(c.Request().Context(), id64); err != nil {
		return c.JSON(500, map[string]any{"message": "TODOの削除に失敗しました", "error": err.Error()})
	}

	return c.JSON(200, map[string]any{"message": "TODOを削除しました"})
}
