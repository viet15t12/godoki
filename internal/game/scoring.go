package game

import (
	"math"

	"sudoku/internal/sudoku"
)

// scoring.go — hằng số và công thức tính điểm ván theo mục 6.5.

const hintPenalty = 20

// BaseGameScore trả về điểm cơ sở B theo cấp độ (mục 6.5).
func BaseGameScore(d sudoku.Difficulty) int {
	switch d {
	case sudoku.Easy:
		return 200
	case sudoku.Medium:
		return 400
	case sudoku.Hard:
		return 700
	case sudoku.Expert:
		return 1100
	case sudoku.Master:
		return 1600
	case sudoku.Extreme:
		return 2300
	default:
		return 200
	}
}

// ParTime trả về thời gian chuẩn T_par (giây) theo cấp độ (mục 6.5).
func ParTime(d sudoku.Difficulty) int {
	switch d {
	case sudoku.Easy:
		return 300
	case sudoku.Medium:
		return 480
	case sudoku.Hard:
		return 780
	case sudoku.Expert:
		return 1200
	case sudoku.Master:
		return 1800
	case sudoku.Extreme:
		return 2700
	default:
		return 300
	}
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// CalculateGameScore tính điểm ván thắng theo công thức mục 6.5:
//
//	timeFactor   = clamp(T_par / max(T, 30), 0.5, 2.0)
//	accuracyMul  = max(0.2, 1 - 0.12*mistakes - 0.10*hints)
//	perfectBonus = 1.15 nếu mistakes == 0 && hints == 0, ngược lại 1.0
//	streakBonus  = 1 + min(0.05*streakDays, 0.25)
//	score        = round(B * timeFactor * accuracyMul * perfectBonus * streakBonus)
func CalculateGameScore(d sudoku.Difficulty, timeSec, mistakes, hints, streakDays int) int {
	if mistakes < 0 {
		mistakes = 0
	}
	if hints < 0 {
		hints = 0
	}
	if streakDays < 0 {
		streakDays = 0
	}
	t := float64(timeSec)
	if t < 30 {
		t = 30
	}
	timeFactor := clampFloat(float64(ParTime(d))/t, 0.5, 2.0)
	accuracyMul := math.Max(0.2, 1.0-0.12*float64(mistakes)-0.10*float64(hints))
	perfectBonus := 1.0
	if mistakes == 0 && hints == 0 {
		perfectBonus = 1.15
	}
	streakBonus := 1.0 + math.Min(0.05*float64(streakDays), 0.25)
	return int(math.Round(float64(BaseGameScore(d)) * timeFactor * accuracyMul * perfectBonus * streakBonus))
}

func baseScore(d sudoku.Difficulty) int {
	switch d {
	case sudoku.Easy:
		return 10
	case sudoku.Medium:
		return 15
	case sudoku.Hard:
		return 20
	case sudoku.Expert:
		return 30
	case sudoku.Master:
		return 40
	case sudoku.Extreme:
		return 55
	default:
		return 10
	}
}

func placeScore(d sudoku.Difficulty, combo int) int {
	bonusSteps := combo - 1
	if bonusSteps < 0 {
		bonusSteps = 0
	}
	if bonusSteps > 5 {
		bonusSteps = 5
	}
	return baseScore(d) + 2*bonusSteps
}
