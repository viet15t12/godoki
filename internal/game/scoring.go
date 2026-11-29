package game

import "sudoku/internal/sudoku"

// scoring.go — hằng số và công thức tính điểm theo docs/FEATURES.md mục 4.

const hintPenalty = 20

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

func standardTime(d sudoku.Difficulty) int {
	switch d {
	case sudoku.Easy:
		return 600
	case sudoku.Medium:
		return 900
	case sudoku.Hard:
		return 1500
	case sudoku.Expert:
		return 2400
	case sudoku.Master:
		return 3000
	case sudoku.Extreme:
		return 3600
	default:
		return 600
	}
}

func winBonus(d sudoku.Difficulty, elapsedSec int) int {
	if elapsedSec < 0 {
		elapsedSec = 0
	}
	diff := standardTime(d) - elapsedSec
	if diff <= 0 {
		return 0
	}
	return diff * 2
}
