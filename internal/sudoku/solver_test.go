package sudoku

import "testing"

const (
	sampleSolution = "534678912672195348198342567859761423426853791713924856961537284287419635345286179"
	hardPuzzle     = "800000000003600000070090200050007000000045700000100030001000068008500010090000400"
)

func isValidCompleteGrid(g Grid) bool {
	var row, col, box [9]uint16
	for i, v := range g {
		if v < 1 || v > 9 {
			return false
		}
		bit := uint16(1) << v
		r, c, b := Row(i), Col(i), Box(i)
		if (row[r]|col[c]|box[b])&bit != 0 {
			return false
		}
		row[r] |= bit
		col[c] |= bit
		box[b] |= bit
	}
	return true
}

func TestSolve(t *testing.T) {
	tests := []struct {
		name   string
		puzzle string
		wantOK bool
		want   string
	}{
		{
			name:   "đề mẫu",
			puzzle: samplePuzzle,
			wantOK: true,
			want:   sampleSolution,
		},
		{
			name:   "đề đã giải sẵn",
			puzzle: sampleSolution,
			wantOK: true,
			want:   sampleSolution,
		},
		{
			name:   "đề khó (AI Escargot)",
			puzzle: hardPuzzle,
			wantOK: true,
		},
		{
			name:   "bảng trống vẫn giải được",
			puzzle: "000000000000000000000000000000000000000000000000000000000000000000000000000000000",
			wantOK: true,
		},
		{
			name:   "xung đột trực tiếp ở hàng đầu",
			puzzle: "550070000600195000098000060800060003400803001700020006060000280000419005000080079",
			wantOK: false,
		},
		{
			name:   "vô nghiệm (ô đầu không còn ứng viên)",
			puzzle: "023456789100000000000000000000000000000000000000000000000000000000000000000000000",
			wantOK: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, err := Parse(tc.puzzle)
			if err != nil {
				t.Fatalf("Parse lỗi: %v", err)
			}
			solved, ok := Solve(g)
			if ok != tc.wantOK {
				t.Fatalf("Solve ok = %v, muốn %v", ok, tc.wantOK)
			}
			if !ok {
				return
			}
			if !isValidCompleteGrid(solved) {
				t.Fatalf("kết quả Solve không hợp lệ: %s", solved.String())
			}
			for i, v := range g {
				if v != 0 && solved[i] != v {
					t.Fatalf("ô %d bị đổi từ %d thành %d", i, v, solved[i])
				}
			}
			if tc.want != "" && solved.String() != tc.want {
				t.Fatalf("nghiệm = %s, muốn %s", solved.String(), tc.want)
			}
		})
	}
}

func TestCountSolutions(t *testing.T) {
	tests := []struct {
		name   string
		puzzle string
		limit  int
		want   int
	}{
		{
			name:   "nghiệm duy nhất",
			puzzle: samplePuzzle,
			limit:  2,
			want:   1,
		},
		{
			name:   "vô nghiệm",
			puzzle: "550070000600195000098000060800060003400803001700020006060000280000419005000080079",
			limit:  2,
			want:   0,
		},
		{
			name:   "nhiều nghiệm dừng ở limit=2",
			puzzle: "000000000000000000000000000000000000000000000000000000000000000000000000000000000",
			limit:  2,
			want:   2,
		},
		{
			name:   "limit <= 0 trả về 0",
			puzzle: samplePuzzle,
			limit:  0,
			want:   0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, err := Parse(tc.puzzle)
			if err != nil {
				t.Fatalf("Parse lỗi: %v", err)
			}
			got := CountSolutions(g, tc.limit)
			if got != tc.want {
				t.Fatalf("CountSolutions = %d, muốn %d", got, tc.want)
			}
		})
	}
}

func BenchmarkSolveHard(b *testing.B) {
	g, _ := Parse(hardPuzzle)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := Solve(g); !ok {
			b.Fatal("không giải được đề khó")
		}
	}
}
