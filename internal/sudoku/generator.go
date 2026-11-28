package sudoku

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
)

// generator.go — tạo đề Sudoku.
//
// Giai đoạn 1: GenerateFull (điền bảng đầy ngẫu nhiên) và Generate (xoá ô
// theo số ô gợi ý mục tiêu, luôn giữ nghiệm duy nhất bằng CountSolutions(g, 2) == 1).

// GenerateFull trả về một bảng 9x9 đã điền đầy, hợp lệ, ngẫu nhiên.
func GenerateFull() Grid {
	s, _ := newSolverState(Grid{})
	// Điền ngẫu nhiên hàng đầu tiên để phá đối xứng nhanh hơn.
	for c, v := range rand.Perm(9) {
		s.place(c, uint8(v+1))
	}
	s.solveRandom()
	return s.grid
}

func (s *solverState) solveRandom() bool {
	idx, cands := s.nextMRV()
	if idx == -1 {
		return true
	}
	if cands == 0 {
		return false
	}
	var list [9]uint8
	n := 0
	for cands != 0 {
		list[n] = uint8(bits.TrailingZeros16(cands))
		cands &= cands - 1
		n++
	}
	rand.Shuffle(n, func(i, j int) {
		list[i], list[j] = list[j], list[i]
	})
	for i := 0; i < n; i++ {
		s.place(idx, list[i])
		if s.solveRandom() {
			return true
		}
		s.remove(idx, list[i])
	}
	return false
}

func targetCluesFor(d Difficulty) (int, error) {
	switch d {
	case Easy:
		return 40, nil
	case Medium:
		return 34, nil
	case Hard:
		return 28, nil
	case Expert:
		return 24, nil
	default:
		return 0, fmt.Errorf("độ khó không hợp lệ: %d", d)
	}
}

// Generate trả về (đề, đáp án) theo độ khó yêu cầu.
func Generate(d Difficulty) (puzzle Grid, solution Grid, err error) {
	target, err := targetCluesFor(d)
	if err != nil {
		return Grid{}, Grid{}, err
	}

	solution = GenerateFull()
	puzzle = solution
	clues := 81

	for _, idx := range rand.Perm(81) {
		if clues <= target {
			break
		}
		backup := puzzle[idx]
		puzzle[idx] = 0
		if CountSolutions(puzzle, 2) != 1 {
			puzzle[idx] = backup
			continue
		}
		clues--
	}
	return puzzle, solution, nil
}
