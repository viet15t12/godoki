package sudoku

import (
	"math/rand/v2"
	"testing"
)

func TestHumanSolveBasicPuzzles(t *testing.T) {
	puzzles := []struct {
		name string
		raw  string
	}{
		{
			name: "easy_sample",
			raw:  "530070000600195000098000060800060003400803001700020006060000280000419005000080079",
		},
		{
			name: "medium_locked_candidates",
			raw:  "000000907000420180000705026100904000050000040000507009920108000034059000507000000",
		},
		{
			name: "hard_subsets",
			raw:  "000006000059000008200008000045000000003000000006003054000325006000000000000000000",
		},
	}

	for _, tc := range puzzles {
		t.Run(tc.name, func(t *testing.T) {
			g, err := Parse(tc.raw)
			if err != nil {
				t.Fatalf("Parse lỗi: %v", err)
			}
			sol, ok := Solve(g)
			if !ok {
				t.Fatalf("đề %s vô nghiệm", tc.name)
			}
			res := HumanSolve(g)
			if tc.name == "hard_subsets" {
				// Đề này có thể cần kỹ thuật cao hơn 1-8; vẫn kiểm tra không loại sai đáp án.
				verifyStepsSafe(t, g, sol, res.Steps)
				return
			}
			if !res.Solved {
				t.Fatalf("HumanSolve(%s) không giải được", tc.name)
			}
			if res.Score <= 0 {
				t.Fatalf("HumanSolve(%s) score = %d, muốn > 0", tc.name, res.Score)
			}
			verifyStepsSafe(t, g, sol, res.Steps)
		})
	}
}

// verifyStepsSafe kiểm tra bất biến 9.2: mọi bước không bao giờ điền sai hoặc loại chữ số thuộc đáp án thật.
func verifyStepsSafe(t *testing.T, puzzle, sol Grid, steps []Step) {
	t.Helper()
	for i, s := range steps {
		if s.Cell >= 0 {
			if uint8(s.Value) != sol[s.Cell] {
				t.Fatalf("bước %d (%s) điền sai ô %d: đặt %d, đáp án %d", i, s.Technique, s.Cell, s.Value, sol[s.Cell])
			}
		} else {
			for idx, digits := range s.Eliminate {
				for _, d := range digits {
					if uint8(d) == sol[idx] {
						t.Fatalf("bước %d (%s) loại nhầm đáp án %d tại ô %d", i, s.Technique, d, idx)
					}
				}
			}
		}
	}
}

func TestTechniques1To8Unit(t *testing.T) {
	t.Run("claiming", func(t *testing.T) {
		var g Grid
		var cands [81]uint16
		// Hàng 0: số 5 chỉ xuất hiện ở ô (0,0) và (0,1) -> đều thuộc khối 0.
		// Ô (1,0) trong khối 0 cũng có ứng viên 5 -> phải bị loại.
		cands[0] = (1 << 5) | (1 << 2)
		cands[1] = (1 << 5) | (1 << 3)
		cands[9] = (1 << 5) | (1 << 4)
		step, ok := findClaiming(g, cands)
		if !ok || step.Technique != TechClaiming.String() {
			t.Fatalf("findClaiming thất bại: ok=%v, tech=%s", ok, step.Technique)
		}
		if len(step.Eliminate[9]) != 1 || step.Eliminate[9][0] != 5 {
			t.Fatalf("findClaiming loại sai: %v", step.Eliminate)
		}
	})

	t.Run("hidden_pair", func(t *testing.T) {
		var g Grid
		var cands [81]uint16
		// Hàng 0: số 1 và 2 chỉ xuất hiện ở ô 0 và ô 1, nhưng ô 0 còn thêm 3, ô 1 còn thêm 4.
		cands[0] = (1 << 1) | (1 << 2) | (1 << 3)
		cands[1] = (1 << 1) | (1 << 2) | (1 << 4)
		cands[2] = (1 << 3) | (1 << 4) | (1 << 5)
		step, ok := findHiddenSubset(g, cands, 2, TechHiddenPair)
		if !ok || step.Technique != TechHiddenPair.String() {
			t.Fatalf("findHiddenPair thất bại: ok=%v, tech=%s", ok, step.Technique)
		}
		if len(step.Eliminate[0]) != 1 || step.Eliminate[0][0] != 3 || len(step.Eliminate[1]) != 1 || step.Eliminate[1][0] != 4 {
			t.Fatalf("findHiddenPair loại sai: %v", step.Eliminate)
		}
	})

	t.Run("naked_triple", func(t *testing.T) {
		var g Grid
		var cands [81]uint16
		// Hàng 0: 3 ô {1,2}, {2,3}, {1,3} tạo Naked Triple, loại 1,2,3 khỏi ô 3.
		cands[0] = (1 << 1) | (1 << 2)
		cands[1] = (1 << 2) | (1 << 3)
		cands[2] = (1 << 1) | (1 << 3)
		cands[3] = (1 << 1) | (1 << 4) | (1 << 5)
		step, ok := findNakedSubset(g, cands, 3, TechNakedTriple)
		if !ok || step.Technique != TechNakedTriple.String() {
			t.Fatalf("findNakedTriple thất bại: ok=%v, tech=%s", ok, step.Technique)
		}
		if len(step.Eliminate[3]) != 1 || step.Eliminate[3][0] != 1 {
			t.Fatalf("findNakedTriple loại sai: %v", step.Eliminate)
		}
	})

	t.Run("hidden_triple", func(t *testing.T) {
		var g Grid
		var cands [81]uint16
		// Hàng 0: số 1,2,3 chỉ xuất hiện ở 3 ô 0,1,2; ô 0 có thêm số 9 cần loại.
		cands[0] = (1 << 1) | (1 << 2) | (1 << 9)
		cands[1] = (1 << 2) | (1 << 3)
		cands[2] = (1 << 1) | (1 << 3)
		cands[3] = (1 << 4) | (1 << 5) | (1 << 9)
		step, ok := findHiddenSubset(g, cands, 3, TechHiddenTriple)
		if !ok || step.Technique != TechHiddenTriple.String() {
			t.Fatalf("findHiddenTriple thất bại: ok=%v, tech=%s", ok, step.Technique)
		}
		if len(step.Eliminate[0]) != 1 || step.Eliminate[0][0] != 9 {
			t.Fatalf("findHiddenTriple loại sai: %v", step.Eliminate)
		}
	})
}

func TestHumanSolveNeverEliminatesTrueSolution(t *testing.T) {
	rng := rand.New(rand.NewPCG(101, 202))
	for i := 0; i < 40; i++ {
		full := generateFullWithRand(rng)
		p, ok := Dig(full, 28, 38, true, rng)
		if !ok {
			continue
		}
		res := HumanSolve(p)
		verifyStepsSafe(t, p, full, res.Steps)
	}
}

