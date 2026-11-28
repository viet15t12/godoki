package sudoku

import (
	"testing"
	"time"
)

func TestGradeKnownPuzzles(t *testing.T) {
	cases := []struct {
		name   string
		puzzle string
		min    Difficulty
		max    Difficulty
	}{
		{
			name:   "Easy (Naked/Hidden Single)",
			puzzle: "530070000600195000098000060800060003400803001700020006060000280000419005000080079",
			min:    Easy,
			max:    Easy,
		},
		{
			name:   "Hard/Expert (Arto Inkala / khó)",
			puzzle: "800000000003600000070090200050007000000045700000100030001000068008500010090000400",
			min:    Expert,
			max:    Expert,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, err := Parse(tc.puzzle)
			if err != nil {
				t.Fatalf("Parse lỗi: %v", err)
			}
			d, err := Grade(g)
			if err != nil {
				t.Fatalf("Grade lỗi: %v", err)
			}
			if d < tc.min || d > tc.max {
				t.Fatalf("độ khó = %s, mong muốn trong [%s, %s]", d, tc.min, tc.max)
			}
		})
	}
}

func TestGenerateAllDifficultiesUnder1s(t *testing.T) {
	for _, d := range []Difficulty{Easy, Medium, Hard, Expert} {
		t.Run(d.String(), func(t *testing.T) {
			start := time.Now()
			p, s, err := Generate(d)
			elapsed := time.Since(start)
			if err != nil {
				t.Fatalf("Generate(%s) lỗi: %v", d, err)
			}
			if CountSolutions(p, 2) != 1 {
				t.Fatalf("đề %s không có nghiệm duy nhất", d)
			}
			solved, ok := Solve(p)
			if !ok || solved != s {
				t.Fatalf("đáp án %s không khớp Solve", d)
			}
			if elapsed > time.Second {
				t.Fatalf("Generate(%s) mất %v (> 1s)", d, elapsed)
			}
		})
	}
}

func BenchmarkGenerate(b *testing.B) {
	for _, d := range []Difficulty{Easy, Medium, Hard, Expert} {
		b.Run(d.String(), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if _, _, err := Generate(d); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
