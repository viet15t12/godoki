package game

import (
	"testing"

	"sudoku/internal/sudoku"
)

func TestCalculateGameScoreSpecExample(t *testing.T) {
	// Ví dụ mục 6.5: Khó (B=700, par=780), 600s, 1 lỗi, 0 gợi ý, chuỗi 3 ngày -> 921.
	got := CalculateGameScore(sudoku.Hard, 600, 1, 0, 3)
	if got != 921 {
		t.Fatalf("CalculateGameScore = %d, muốn 921", got)
	}
}

func TestCalculateGameScoreEdgeCases(t *testing.T) {
	// Thắng hoàn hảo rất nhanh (< 30s) -> timeFactor bị chặn ở 2.0, streakBonus chặn ở 1.25.
	got := CalculateGameScore(sudoku.Easy, 5, 0, 0, 10)
	// 200 * 2.0 * 1.0 * 1.15 * 1.25 = 575
	if got != 575 {
		t.Fatalf("fast perfect easy = %d, muốn 575", got)
	}

	// Nhiều lỗi & gợi ý -> accuracyMul không xuống dưới 0.2.
	slow := CalculateGameScore(sudoku.Extreme, 10000, 10, 10, 0)
	// 2300 * 0.5 * 0.2 * 1.0 * 1.0 = 230
	if slow != 230 {
		t.Fatalf("high penalty extreme = %d, muốn 230", slow)
	}
}

