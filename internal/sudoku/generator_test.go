package sudoku

import "testing"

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
