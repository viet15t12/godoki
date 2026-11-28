// app.go — lớp "cầu nối" giữa frontend (JS) và logic Go.
// Mọi method viết hoa của App đều gọi được từ JS (Wails tự sinh binding).
// Quy tắc: file này KHÔNG chứa luật Sudoku, chỉ chuyển lời gọi xuống internal/game.
// Hợp đồng dữ liệu xem docs/ARCHITECTURE.md (mục "API giữa Go và JS").
package main

import (
	"context"

	"sudoku/internal/game"
)

type App struct {
	ctx  context.Context
	game *game.Game
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) shutdown(ctx context.Context) {
	// TODO (giai đoạn 6): tự lưu ván đang chơi khi đóng cửa sổ.
}

// NewGame tạo ván mới theo độ khó: "easy" | "medium" | "hard" | "expert".
func (a *App) NewGame(difficulty string) (game.View, error) {
	g, err := game.New(difficulty)
	if err != nil {
		return game.View{}, err
	}
	a.game = g
	return g.View(), nil
}

// PlaceNumber điền số n (1-9) vào ô idx (0-80).
func (a *App) PlaceNumber(idx int, n int) (game.View, error) {
	if err := a.game.Place(idx, n); err != nil {
		return a.game.View(), err
	}
	return a.game.View(), nil
}

// ToggleNote bật/tắt ghi chú n (1-9) trong ô idx.
func (a *App) ToggleNote(idx int, n int) (game.View, error) {
	if err := a.game.ToggleNote(idx, n); err != nil {
		return a.game.View(), err
	}
	return a.game.View(), nil
}

// Erase xoá số/ghi chú của ô idx (không xoá ô đề cho sẵn).
func (a *App) Erase(idx int) (game.View, error) {
	if err := a.game.Erase(idx); err != nil {
		return a.game.View(), err
	}
	return a.game.View(), nil
}

func (a *App) Undo() game.View { a.game.Undo(); return a.game.View() }
func (a *App) Redo() game.View { a.game.Redo(); return a.game.View() }

// Hint trả về gợi ý từng bước (chưa điền hộ).
func (a *App) Hint() (game.HintView, error) { return a.game.Hint() }

// SaveGame / LoadGame: lưu và tải ván dở (giai đoạn 6).
func (a *App) SaveGame(elapsedSec int) error { return a.game.Save(elapsedSec) }
func (a *App) LoadGame() (game.View, error) {
	g, err := game.Load()
	if err != nil {
		return game.View{}, err
	}
	a.game = g
	return g.View(), nil
}
