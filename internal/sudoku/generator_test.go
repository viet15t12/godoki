package sudoku

import (
	"math/rand/v2"
	"testing"
)

func TestGenerateFull(t *testing.T) {
	g1 := GenerateFull()
	if !isValidCompleteGrid(g1) {
		t.Fatalf("GenerateFull tạo bảng không hợp lệ: %s", g1.String())
	}
	g2 := GenerateFull()
	if !isValidCompleteGrid(g2) {
		t.Fatalf("GenerateFull lần 2 tạo bảng không hợp lệ: %s", g2.String())
	}
	if g1 == g2 {
		t.Fatalf("hai lần GenerateFull tạo ra bảng giống hệt nhau")
	}
}

func TestGenerateByDifficulty(t *testing.T) {
	diffs := []Difficulty{Easy, Medium, Hard, Expert}
	for _, d := range diffs {
		t.Run(d.String(), func(t *testing.T) {
			puzzle, sol, err := Generate(d)
			if err != nil {
				t.Fatalf("Generate(%s) lỗi: %v", d, err)
			}
			if !isValidCompleteGrid(sol) {
				t.Fatalf("đáp án không hợp lệ")
			}
			if CountSolutions(puzzle, 2) != 1 {
				t.Fatalf("đề %s không có nghiệm duy nhất", d)
			}
			solved, ok := Solve(puzzle)
			if !ok || solved != sol {
				t.Fatalf("Solve(puzzle) không khớp đáp án")
			}
		})
	}

	if _, _, err := Generate(Difficulty(99)); err == nil {
		t.Fatalf("Generate với độ khó không hợp lệ phải trả lỗi")
	}
}

func TestGenerate50Unique(t *testing.T) {
	diffs := []Difficulty{Easy, Medium, Hard, Expert}
	for i := 0; i < 50; i++ {
		d := diffs[i%len(diffs)]
		puzzle, sol, err := Generate(d)
		if err != nil {
			t.Fatalf("lần %d Generate(%s) lỗi: %v", i, d, err)
		}
		if CountSolutions(puzzle, 2) != 1 {
			t.Fatalf("lần %d đề không có nghiệm duy nhất", i)
		}
		solved, ok := Solve(puzzle)
		if !ok || solved != sol {
			t.Fatalf("lần %d Solve(puzzle) không khớp đáp án", i)
		}
	}
}

func BenchmarkGenerateMedium(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, _, err := Generate(Medium); err != nil {
			b.Fatal(err)
		}
	}
}

func TestGenerate1000FullAndDigUnique(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 1337))
	for i := 0; i < 1000; i++ {
		full := generateFullWithRand(rng)
		if !isValidCompleteGrid(full) {
			t.Fatalf("bàn đầy #%d không hợp lệ", i)
		}
		sym := i%2 == 0
		puzzle, ok := Dig(full, 28, 40, sym, rng)
		if !ok {
			t.Fatalf("Dig #%d (sym=%v) thất bại", i, sym)
		}
		clues := ClueCount(puzzle)
		if clues < MinClues || clues > 40 {
			t.Fatalf("Dig #%d có %d clues ngoài khoảng [%d, 40]", i, clues, MinClues)
		}
		if CountSolutions(puzzle, 2) != 1 {
			t.Fatalf("Dig #%d không có nghiệm duy nhất", i)
		}
		solved, ok := Solve(puzzle)
		if !ok || solved != full {
			t.Fatalf("Solve(Dig #%d) không khớp đáp án gốc", i)
		}
		if sym {
			for k := 0; k < 40; k++ {
				if (puzzle[k] == 0) != (puzzle[80-k] == 0) {
					t.Fatalf("Dig #%d không giữ đối xứng 180 độ ở (%d, %d)", i, k, 80-k)
				}
			}
		}
	}
}
