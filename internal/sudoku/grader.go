package sudoku

import "fmt"

// grader.go — chấm độ khó của một đề.
//
// Giai đoạn 5: chạy bộ giải "kiểu người" (hints.go) lặp lại cho tới khi hết
// nước đi; kỹ thuật khó nhất phải dùng quyết định độ khó:
//
//	Easy   : chỉ Naked Single, Hidden Single
//	Medium : thêm Naked Pair, Pointing Pair
//	Hard   : thêm X-Wing và các kỹ thuật tương đương
//	Expert : cần Swordfish trở lên hoặc phải đoán (backtracking)

type Difficulty int

const (
	Easy Difficulty = iota
	Medium
	Hard
	Expert
)

func (d Difficulty) String() string {
	return [...]string{"easy", "medium", "hard", "expert"}[d]
}

// ParseDifficulty chuyển "easy" | "medium" | "hard" | "expert" thành Difficulty.
func ParseDifficulty(s string) (Difficulty, error) {
	for d := Easy; d <= Expert; d++ {
		if d.String() == s {
			return d, nil
		}
	}
	return Easy, fmt.Errorf("độ khó không hợp lệ: %q", s)
}

func difficultyForTechnique(tech string) Difficulty {
	switch tech {
	case "naked_single", "hidden_single":
		return Easy
	case "naked_pair", "pointing_pair":
		return Medium
	case "x_wing":
		return Hard
	default:
		return Expert
	}
}

// Grade trả về độ khó của đề dựa trên kỹ thuật khó nhất mà bộ giải kiểu người phải dùng.
func Grade(puzzle Grid) (Difficulty, error) {
	g := puzzle
	cands := InitCandidates(g)
	maxDiff := Easy

	for {
		solved := true
		for i := 0; i < 81; i++ {
			if g[i] == 0 {
				solved = false
				break
			}
		}
		if solved {
			return maxDiff, nil
		}

		step, ok := NextStepWithCandidates(g, cands)
		if !ok {
			return Expert, nil
		}

		if d := difficultyForTechnique(step.Technique); d > maxDiff {
			maxDiff = d
		}

		if step.Cell >= 0 {
			g[step.Cell] = uint8(step.Value)
			cands[step.Cell] = 0
			bit := uint16(1 << step.Value)
			for _, p := range peersTable[step.Cell] {
				cands[p] &^= bit
			}
		} else {
			for idx, digits := range step.Eliminate {
				for _, d := range digits {
					cands[idx] &^= uint16(1 << d)
				}
			}
		}
	}
}
