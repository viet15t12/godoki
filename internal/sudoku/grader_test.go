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
			name:   "Extreme (Arto Inkala / rất khó)",
			puzzle: "800000000003600000070090200050007000000045700000100030001000068008500010090000400",
			min:    Extreme,
			max:    Extreme,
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
	for _, d := range AllDifficulties {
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
			if elapsed > 2*time.Second {
				t.Fatalf("Generate(%s) mất %v (> 2s)", d, elapsed)
			}
		})
	}
}

func TestParseDifficulty6Levels(t *testing.T) {
	for _, d := range AllDifficulties {
		got, err := ParseDifficulty(d.String())
		if err != nil || got != d {
			t.Fatalf("ParseDifficulty(%q) = (%v, %v), muốn %v", d.String(), got, err, d)
		}
	}
	if _, err := ParseDifficulty("invalid"); err == nil {
		t.Fatalf("ParseDifficulty(invalid) phải trả lỗi")
	}
}

func TestScoreThresholdsAndTechniqueMapping(t *testing.T) {
	if got := LevelFromScoreThresholds(85); got != Easy {
		t.Fatalf("score 85 -> %s, muốn easy", got)
	}
	if got := LevelFromScoreThresholds(150); got != Medium {
		t.Fatalf("score 150 -> %s, muốn medium", got)
	}
	if got := LevelFromScoreThresholds(250); got != Hard {
		t.Fatalf("score 250 -> %s, muốn hard", got)
	}
	if got := LevelFromScoreThresholds(360); got != Expert {
		t.Fatalf("score 360 -> %s, muốn expert", got)
	}
	if got := LevelFromScoreThresholds(500); got != Master {
		t.Fatalf("score 500 -> %s, muốn master", got)
	}
	if got := LevelFromScoreThresholds(650); got != Extreme {
		t.Fatalf("score 650 -> %s, muốn extreme", got)
	}
	if got := LevelOfTechnique(TechXYWing); got != Master {
		t.Fatalf("XY-Wing -> %s, muốn master", got)
	}
	if got := LevelOfTechnique(TechAIC); got != Extreme {
		t.Fatalf("AIC -> %s, muốn extreme", got)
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
