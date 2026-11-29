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
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return generateFullWithRand(rng)
}

// MinClues là số ô cho sẵn tối thiểu theo giới hạn toán học cho đề có nghiệm duy nhất.
const MinClues = 17

func generateFullWithRand(rng *rand.Rand) Grid {
	s, _ := newSolverState(Grid{})
	// Điền trước 3 khối chéo (0, 4, 8) bằng hoán vị ngẫu nhiên vì chúng độc lập.
	for _, box := range [3]int{0, 4, 8} {
		br := (box / 3) * 3
		bc := (box % 3) * 3
		perm := rng.Perm(9)
		for k, v := range perm {
			idx := (br+k/3)*9 + (bc + k%3)
			s.place(idx, uint8(v+1))
		}
	}
	s.solveRandom(rng)
	return s.grid
}

// Dig đào ô từ một bảng đáp án đầy đủ về khoảng [minClue, maxClue],
// luôn đảm bảo đề có đúng 1 nghiệm và không bao giờ dưới MinClues (17).
// Nếu symmetric = true, đào theo cặp đối xứng xoay 180 độ (r,c) và (8-r,8-c).
func Dig(solution Grid, minClue, maxClue int, symmetric bool, rng *rand.Rand) (Grid, bool) {
	if minClue < MinClues {
		minClue = MinClues
	}
	if maxClue < minClue {
		maxClue = minClue
	}
	puzzle := solution
	clues := 81
	targetClues := minClue
	if maxClue > minClue {
		targetClues = minClue + rng.IntN(maxClue-minClue+1)
	}

	if symmetric {
		// 41 nhóm: 40 cặp đối xứng (i, 80-i) với i < 40 và ô trung tâm 40.
		order := rng.Perm(41)
		for _, idx := range order {
			if clues <= targetClues {
				break
			}
			mirror := 80 - idx
			if idx == mirror {
				if puzzle[idx] == 0 {
					continue
				}
				backup := puzzle[idx]
				puzzle[idx] = 0
				if CountSolutions(puzzle, 2) != 1 {
					puzzle[idx] = backup
					continue
				}
				clues--
			} else {
				if clues-2 < minClue {
					continue
				}
				if puzzle[idx] == 0 || puzzle[mirror] == 0 {
					continue
				}
				b1, b2 := puzzle[idx], puzzle[mirror]
				puzzle[idx], puzzle[mirror] = 0, 0
				if CountSolutions(puzzle, 2) != 1 {
					puzzle[idx], puzzle[mirror] = b1, b2
					continue
				}
				clues -= 2
			}
		}
	} else {
		for _, idx := range rng.Perm(81) {
			if clues <= targetClues {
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
	}

	if clues > maxClue || clues < MinClues {
		return Grid{}, false
	}
	return puzzle, true
}

func (s *solverState) solveRandom(rng *rand.Rand) bool {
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
	rng.Shuffle(n, func(i, j int) {
		list[i], list[j] = list[j], list[i]
	})
	for i := 0; i < n; i++ {
		s.place(idx, list[i])
		if s.solveRandom(rng) {
			return true
		}
		s.remove(idx, list[i])
	}
	return false
}

type clueRange struct {
	min       int
	max       int
	symmetric bool
}

func clueRangeFor(d Difficulty) (clueRange, error) {
	switch d {
	case Easy:
		return clueRange{min: 36, max: 40, symmetric: true}, nil
	case Medium:
		return clueRange{min: 32, max: 35, symmetric: true}, nil
	case Hard:
		return clueRange{min: 28, max: 31, symmetric: true}, nil
	case Expert:
		return clueRange{min: 25, max: 27, symmetric: false}, nil
	case Master:
		return clueRange{min: 22, max: 24, symmetric: false}, nil
	case Extreme:
		return clueRange{min: 17, max: 21, symmetric: false}, nil
	default:
		return clueRange{}, fmt.Errorf("độ khó không hợp lệ: %d", d)
	}
}

func generateCandidateWithRand(cr clueRange, rng *rand.Rand) (puzzle Grid, solution Grid) {
	solution = generateFullWithRand(rng)
	if p, ok := Dig(solution, cr.min, cr.max, cr.symmetric, rng); ok {
		return p, solution
	}
	// Fallback nếu Dig đối xứng không đạt maxClue: thử không đối xứng.
	if p, ok := Dig(solution, cr.min, cr.max, false, rng); ok {
		return p, solution
	}
	// Cuối cùng đào tự do đến cr.min.
	puzzle = solution
	clues := 81
	for _, idx := range rng.Perm(81) {
		if clues <= cr.min {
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
	return puzzle, solution
}

// GenerateWithSeed trả về (đề, đáp án) xác định từ độ khó và seed.
// Cùng (d, seed) luôn tạo ra đúng một ma trận đề và đáp án giống nhau.
func GenerateWithSeed(d Difficulty, seed uint64) (puzzle Grid, solution Grid, err error) {
	cr, err := clueRangeFor(d)
	if err != nil {
		return Grid{}, Grid{}, err
	}

	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	const maxAttempts = 60
	var bestPuzzle, bestSolution Grid
	bestDist := 99

	for attempt := 0; attempt < maxAttempts; attempt++ {
		p, s := generateCandidateWithRand(cr, rng)
		gr, gErr := GradeDetail(p)
		if gErr != nil {
			continue
		}
		if gr.Level == d && (!gr.NeedsGuess || d == Extreme) {
			return p, s, nil
		}
		dist := int(gr.Level) - int(d)
		if dist < 0 {
			dist = -dist
		}
		if dist < bestDist {
			bestDist = dist
			bestPuzzle = p
			bestSolution = s
		}
	}
	return bestPuzzle, bestSolution, nil
}

// GenerateSeeded sinh đề ngẫu nhiên và trả về cả seed đã dùng.
func GenerateSeeded(d Difficulty) (puzzle Grid, solution Grid, seed uint64, err error) {
	seed = rand.Uint64()
	puzzle, solution, err = GenerateWithSeed(d, seed)
	return puzzle, solution, seed, err
}

// Generate trả về (đề, đáp án) khớp độ khó yêu cầu (thử tối đa maxAttempts lần).
func Generate(d Difficulty) (puzzle Grid, solution Grid, err error) {
	p, s, _, err := GenerateSeeded(d)
	return p, s, err
}
