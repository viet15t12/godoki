// app.go — lớp "cầu nối" giữa frontend (JS) và logic Go.
// Mọi method viết hoa của App đều gọi được từ JS (Wails tự sinh binding).
// Quy tắc: file này KHÔNG chứa luật Sudoku, chỉ chuyển lời gọi xuống internal/game.
// Hợp đồng dữ liệu xem docs/ARCHITECTURE.md (mục "API giữa Go và JS").
package main

import (
	"context"
	"encoding/base64"
	"os"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"sudoku/internal/audio"
	"sudoku/internal/game"
	"sudoku/internal/storage"
	"sudoku/internal/sudoku"
)

type App struct {
	ctx  context.Context
	game *game.Game
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	_, _ = storage.MigrateIfNeeded(time.Now())
	go audio.Default()
	sudoku.DefaultPool().Start()
}

func (a *App) shutdown(ctx context.Context) {
	sudoku.DefaultPool().Stop()
	if a.game != nil && a.game.Status() == "playing" {
		_ = a.game.Save(a.game.ElapsedSec())
	}
}

// NewGame tạo ván mới theo độ khó: "easy" | "medium" | "hard" | "expert".
func (a *App) NewGame(difficulty string) (game.View, error) {
	settings := storage.LoadSettings()
	g, err := game.NewWithMaxMistakes(difficulty, settings.MaxMistakes)
	if err != nil {
		return game.View{}, err
	}
	g.SetAutoClearNotes(settings.AutoClearNotes)
	_ = game.DeleteSave()
	a.game = g
	return g.View(), nil
}

// NewGameFromCode tạo ván mới từ mã chia sẻ Base62 (13 ký tự).
func (a *App) NewGameFromCode(code string) (game.View, error) {
	settings := storage.LoadSettings()
	g, err := game.NewFromCode(code, settings.MaxMistakes)
	if err != nil {
		return game.View{}, err
	}
	g.SetAutoClearNotes(settings.AutoClearNotes)
	_ = game.DeleteSave()
	a.game = g
	return g.View(), nil
}

// SaveShareImage mở hộp thoại lưu ảnh PNG thành tích ra đĩa. Trả về đường dẫn đã lưu (hoặc rỗng nếu người dùng huỷ).
func (a *App) SaveShareImage(dataURL string, defaultName string) (string, error) {
	raw := strings.TrimPrefix(dataURL, "data:image/png;base64,")
	imgBytes, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return "", err
	}
	if defaultName == "" {
		defaultName = "godoki-share.png"
	}
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Lưu ảnh chia sẻ thành tích",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: "PNG Image (*.png)", Pattern: "*.png"},
		},
	})
	if err != nil || savePath == "" {
		return "", err
	}
	if err := os.WriteFile(savePath, imgBytes, 0o644); err != nil {
		return "", err
	}
	return savePath, nil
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

// AutoNotes tự động điền ghi chú nháp cho mọi ô trống.
func (a *App) AutoNotes(overwrite bool) (game.View, error) {
	if err := a.game.AutoNotes(overwrite); err != nil {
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

// Hint trả về gợi ý từng bước.
func (a *App) Hint() (game.HintView, error) { return a.game.Hint() }

// ApplyHint điền giúp một ô từ gợi ý (trừ điểm gợi ý).
func (a *App) ApplyHint(idx int, n int) (game.View, error) {
	if err := a.game.ApplyHint(idx, n); err != nil {
		return a.game.View(), err
	}
	return a.game.View(), nil
}

// AutoComplete tự động điền nốt bảng khi chỉ còn Naked Single liên tiếp.
func (a *App) AutoComplete() (game.View, error) {
	if err := a.game.AutoComplete(); err != nil {
		return a.game.View(), err
	}
	return a.game.View(), nil
}

// SaveGame / LoadGame: lưu và tải ván dở.
func (a *App) SaveGame(elapsedSec int) error {
	if a.game == nil {
		return nil
	}
	return a.game.Save(elapsedSec)
}

func (a *App) LoadGame() (game.View, error) {
	g, err := game.Load()
	if err != nil {
		return game.View{}, err
	}
	g.SetAutoClearNotes(storage.LoadSettings().AutoClearNotes)
	a.game = g
	return g.View(), nil
}

// HasSavedGame kiểm tra có ván dở đang lưu hay không.
func (a *App) HasSavedGame() bool { return game.HasSavedGame() }

// FinishGame chốt điểm thắng/thua và cập nhật thống kê.
func (a *App) FinishGame(elapsedSec int) (game.FinishResult, error) {
	if a.game == nil {
		return game.FinishResult{}, nil
	}
	return a.game.Finish(elapsedSec)
}

// GetStats trả về thống kê theo độ khó.
func (a *App) GetStats() storage.Stats { return storage.LoadStats() }

// GetDashboard trả về dữ liệu tổng quan cho Dashboard quản lý chính (chuỗi, báo cáo tuần, thống kê).
func (a *App) GetDashboard() storage.DashboardData {
	return storage.BuildDashboard(game.HasSavedGame(), time.Now())
}

// GetBrainPowerReport trả về báo cáo Năng lực trí não theo tuần (0 = tuần này, -1 = tuần trước).
func (a *App) GetBrainPowerReport(weekOffset int) storage.BrainPowerReport {
	h := storage.LoadHistory()
	return storage.CalculateWeeklyBrainPower(h.Games, time.Now(), weekOffset)
}

// GetAchievements trả về toàn bộ danh sách thành tựu cùng tiến độ và trạng thái mở khóa.
func (a *App) GetAchievements() []storage.AchievementView {
	return storage.BuildAchievementViews(storage.LoadAchievements())
}

// ResetStats xoá toàn bộ dữ liệu thống kê.
func (a *App) ResetStats() error { return storage.ResetStats() }

// GetSettings trả về cài đặt người dùng.
func (a *App) GetSettings() storage.Settings { return storage.LoadSettings() }

// SaveSettings lưu cài đặt người dùng.
func (a *App) SaveSettings(s storage.Settings) error {
	if a.game != nil {
		a.game.SetAutoClearNotes(s.AutoClearNotes)
	}
	return storage.SaveSettings(s)
}

// HasNativeAudio trả về true nếu backend Go hỗ trợ phát âm thanh bản địa (Linux).
func (a *App) HasNativeAudio() bool {
	return audio.Default().Available()
}

// PlaySound phát hiệu ứng âm thanh qua backend bản địa.
func (a *App) PlaySound(name string, arg int) bool {
	return audio.Default().Play(name, arg)
}
