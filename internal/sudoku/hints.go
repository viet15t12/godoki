package sudoku

import (
	"fmt"
	"math/bits"
)

// hints.go — suy luận "kiểu người" để gợi ý từng bước và chấm độ khó.
//
// Các kỹ thuật theo thứ tự từ dễ đến khó:
// Naked Single, Hidden Single, Naked Pair, Pointing Pair/Triple, X-Wing.

// Step là một bước suy luận.
type Step struct {
	Technique string        // "naked_single", "hidden_single", "naked_pair", "pointing_pair", "x_wing"
	Cell      int           // ô sẽ điền (nếu là bước điền số), -1 nếu chỉ loại ứng viên
	Value     int           // số sẽ điền, 0 nếu chỉ loại ứng viên
	Eliminate map[int][]int // ô -> các ứng viên bị loại (nếu có)
	Highlight []int         // các ô liên quan, để giao diện tô sáng
	Reason    string        // giải thích cho người chơi
}

type unitKind int

const (
	unitRow unitKind = iota
	unitCol
	unitBox
)

type unitInfo struct {
	kind  unitKind
	index int // 0..8
	cells [9]int
}

var allUnits [27]unitInfo

func init() {
	u := 0
	for r := 0; r < 9; r++ {
		var cells [9]int
		for c := 0; c < 9; c++ {
			cells[c] = r*9 + c
		}
		allUnits[u] = unitInfo{kind: unitRow, index: r, cells: cells}
		u++
	}
	for c := 0; c < 9; c++ {
		var cells [9]int
		for r := 0; r < 9; r++ {
			cells[r] = r*9 + c
		}
		allUnits[u] = unitInfo{kind: unitCol, index: c, cells: cells}
		u++
	}
	for b := 0; b < 9; b++ {
		var cells [9]int
		br := (b / 3) * 3
		bc := (b % 3) * 3
		for k := 0; k < 9; k++ {
			cells[k] = (br+k/3)*9 + (bc + k%3)
		}
		allUnits[u] = unitInfo{kind: unitBox, index: b, cells: cells}
		u++
	}
}

func (u unitInfo) name() string {
	switch u.kind {
	case unitRow:
		return fmt.Sprintf("hàng %d", u.index+1)
	case unitCol:
		return fmt.Sprintf("cột %d", u.index+1)
	default:
		return fmt.Sprintf("khối %d", u.index+1)
	}
}

// InitCandidates tính bitmask ứng viên ban đầu cho mọi ô trống trên bảng.
func InitCandidates(g Grid) [81]uint16 {
	var cands [81]uint16
	for i := 0; i < 81; i++ {
		if g[i] == 0 {
			cands[i] = Candidates(&g, i)
		}
	}
	return cands
}

// NextStep tìm bước suy luận dễ nhất có thể làm ở trạng thái g.
func NextStep(g Grid) (Step, bool) {
	return NextStepWithCandidates(g, InitCandidates(g))
}

// NextStepWithCandidates tìm bước suy luận dễ nhất dựa trên bảng ứng viên hiện có.
func NextStepWithCandidates(g Grid, cands [81]uint16) (Step, bool) {
	if s, ok := findNakedSingle(g, cands); ok {
		return s, true
	}
	if s, ok := findHiddenSingle(g, cands); ok {
		return s, true
	}
	if s, ok := findPointing(g, cands); ok {
		return s, true
	}
	if s, ok := findClaiming(g, cands); ok {
		return s, true
	}
	if s, ok := findNakedPair(g, cands); ok {
		return s, true
	}
	if s, ok := findHiddenSubset(g, cands, 2, TechHiddenPair); ok {
		return s, true
	}
	if s, ok := findNakedSubset(g, cands, 3, TechNakedTriple); ok {
		return s, true
	}
	if s, ok := findHiddenSubset(g, cands, 3, TechHiddenTriple); ok {
		return s, true
	}
	if s, ok := findXWing(g, cands); ok {
		return s, true
	}
	if s, ok := findNakedSubset(g, cands, 4, TechNakedQuad); ok {
		return s, true
	}
	if s, ok := findHiddenSubset(g, cands, 4, TechHiddenQuad); ok {
		return s, true
	}
	if s, ok := findFish(g, cands, 3, TechSwordfish); ok {
		return s, true
	}
	if s, ok := findXYWing(g, cands); ok {
		return s, true
	}
	if s, ok := findXYZWing(g, cands); ok {
		return s, true
	}
	if s, ok := findUniqueRectangle(g, cands); ok {
		return s, true
	}
	if s, ok := findFish(g, cands, 4, TechJellyfish); ok {
		return s, true
	}
	if s, ok := findSimpleColoring(g, cands); ok {
		return s, true
	}
	if s, ok := findAIC(g, cands); ok {
		return s, true
	}
	if s, ok := findForcingChain(g, cands); ok {
		return s, true
	}
	return Step{}, false
}

func maskDigits(mask uint16) []int {
	var out []int
	for d := 1; d <= 9; d++ {
		if mask&(1<<d) != 0 {
			out = append(out, d)
		}
	}
	return out
}

func findNakedSingle(g Grid, cands [81]uint16) (Step, bool) {
	for i := 0; i < 81; i++ {
		if g[i] != 0 {
			continue
		}
		m := cands[i]
		if bits.OnesCount16(m) == 1 {
			v := bits.TrailingZeros16(m)
			return Step{
				Technique: "naked_single",
				Cell:      i,
				Value:     v,
				Highlight: []int{i},
				Reason:    fmt.Sprintf("Ô (%d,%d) chỉ còn duy nhất ứng viên %d", Row(i)+1, Col(i)+1, v),
			}, true
		}
	}
	return Step{}, false
}

func findHiddenSingle(g Grid, cands [81]uint16) (Step, bool) {
	for _, u := range allUnits {
		for v := 1; v <= 9; v++ {
			bit := uint16(1 << v)
			target := -1
			count := 0
			for _, idx := range u.cells {
				if g[idx] == 0 && cands[idx]&bit != 0 {
					target = idx
					count++
					if count > 1 {
						break
					}
				}
			}
			if count == 1 {
				hl := make([]int, 9)
				copy(hl, u.cells[:])
				return Step{
					Technique: "hidden_single",
					Cell:      target,
					Value:     v,
					Highlight: hl,
					Reason:    fmt.Sprintf("Trong %s, chỉ ô (%d,%d) có thể là số %d", u.name(), Row(target)+1, Col(target)+1, v),
				}, true
			}
		}
	}
	return Step{}, false
}

func findNakedPair(g Grid, cands [81]uint16) (Step, bool) {
	for _, u := range allUnits {
		var pairs []int
		for _, idx := range u.cells {
			if g[idx] == 0 && bits.OnesCount16(cands[idx]) == 2 {
				pairs = append(pairs, idx)
			}
		}
		for i := 0; i < len(pairs); i++ {
			for j := i + 1; j < len(pairs); j++ {
				a, b := pairs[i], pairs[j]
				if cands[a] != cands[b] {
					continue
				}
				pairMask := cands[a]
				elim := make(map[int][]int)
				for _, idx := range u.cells {
					if idx == a || idx == b || g[idx] != 0 {
						continue
					}
					if overlap := cands[idx] & pairMask; overlap != 0 {
						elim[idx] = maskDigits(overlap)
					}
				}
				if len(elim) > 0 {
					ds := maskDigits(pairMask)
					return Step{
						Technique: "naked_pair",
						Cell:      -1,
						Eliminate: elim,
						Highlight: []int{a, b},
						Reason:    fmt.Sprintf("Cặp %d/%d trong %s ở (%d,%d) và (%d,%d) loại bỏ các ứng viên trùng", ds[0], ds[1], u.name(), Row(a)+1, Col(a)+1, Row(b)+1, Col(b)+1),
					}, true
				}
			}
		}
	}
	return Step{}, false
}

func findPointing(g Grid, cands [81]uint16) (Step, bool) {
	for b := 0; b < 9; b++ {
		box := allUnits[18+b]
		for v := 1; v <= 9; v++ {
			bit := uint16(1 << v)
			var cells []int
			for _, idx := range box.cells {
				if g[idx] == 0 && cands[idx]&bit != 0 {
					cells = append(cells, idx)
				}
			}
			if len(cells) < 2 || len(cells) > 3 {
				continue
			}

			sameRow, sameCol := true, true
			r0, c0 := Row(cells[0]), Col(cells[0])
			for _, idx := range cells[1:] {
				if Row(idx) != r0 {
					sameRow = false
				}
				if Col(idx) != c0 {
					sameCol = false
				}
			}

			if sameRow {
				elim := make(map[int][]int)
				for _, idx := range allUnits[r0].cells {
					if Box(idx) != b && g[idx] == 0 && cands[idx]&bit != 0 {
						elim[idx] = []int{v}
					}
				}
				if len(elim) > 0 {
					return Step{
						Technique: "pointing_pair",
						Cell:      -1,
						Eliminate: elim,
						Highlight: cells,
						Reason:    fmt.Sprintf("Số %d trong khối %d chỉ nằm ở hàng %d, loại khỏi phần còn lại của hàng", v, b+1, r0+1),
					}, true
				}
			}

			if sameCol {
				elim := make(map[int][]int)
				for _, idx := range allUnits[9+c0].cells {
					if Box(idx) != b && g[idx] == 0 && cands[idx]&bit != 0 {
						elim[idx] = []int{v}
					}
				}
				if len(elim) > 0 {
					return Step{
						Technique: "pointing_pair",
						Cell:      -1,
						Eliminate: elim,
						Highlight: cells,
						Reason:    fmt.Sprintf("Số %d trong khối %d chỉ nằm ở cột %d, loại khỏi phần còn lại của cột", v, b+1, c0+1),
					}, true
				}
			}
		}
	}
	return Step{}, false
}

func findXWing(g Grid, cands [81]uint16) (Step, bool) {
	for v := 1; v <= 9; v++ {
		bit := uint16(1 << v)

		// Theo hàng: hai hàng chỉ có ứng viên v ở đúng hai cột giống nhau.
		type linePair struct {
			line int
			p1   int
			p2   int
		}
		var rowPairs []linePair
		for r := 0; r < 9; r++ {
			var cols []int
			for c := 0; c < 9; c++ {
				idx := r*9 + c
				if g[idx] == 0 && cands[idx]&bit != 0 {
					cols = append(cols, c)
				}
			}
			if len(cols) == 2 {
				rowPairs = append(rowPairs, linePair{r, cols[0], cols[1]})
			}
		}
		for i := 0; i < len(rowPairs); i++ {
			for j := i + 1; j < len(rowPairs); j++ {
				a, b := rowPairs[i], rowPairs[j]
				if a.p1 != b.p1 || a.p2 != b.p2 {
					continue
				}
				elim := make(map[int][]int)
				for r := 0; r < 9; r++ {
					if r == a.line || r == b.line {
						continue
					}
					for _, c := range []int{a.p1, a.p2} {
						idx := r*9 + c
						if g[idx] == 0 && cands[idx]&bit != 0 {
							elim[idx] = []int{v}
						}
					}
				}
				if len(elim) > 0 {
					return Step{
						Technique: "x_wing",
						Cell:      -1,
						Eliminate: elim,
						Highlight: []int{a.line*9 + a.p1, a.line*9 + a.p2, b.line*9 + b.p1, b.line*9 + b.p2},
						Reason:    fmt.Sprintf("X-Wing cho số %d ở hàng %d, %d và cột %d, %d", v, a.line+1, b.line+1, a.p1+1, a.p2+1),
					}, true
				}
			}
		}

		// Theo cột: hai cột chỉ có ứng viên v ở đúng hai hàng giống nhau.
		var colPairs []linePair
		for c := 0; c < 9; c++ {
			var rows []int
			for r := 0; r < 9; r++ {
				idx := r*9 + c
				if g[idx] == 0 && cands[idx]&bit != 0 {
					rows = append(rows, r)
				}
			}
			if len(rows) == 2 {
				colPairs = append(colPairs, linePair{c, rows[0], rows[1]})
			}
		}
		for i := 0; i < len(colPairs); i++ {
			for j := i + 1; j < len(colPairs); j++ {
				a, b := colPairs[i], colPairs[j]
				if a.p1 != b.p1 || a.p2 != b.p2 {
					continue
				}
				elim := make(map[int][]int)
				for c := 0; c < 9; c++ {
					if c == a.line || c == b.line {
						continue
					}
					for _, r := range []int{a.p1, a.p2} {
						idx := r*9 + c
						if g[idx] == 0 && cands[idx]&bit != 0 {
							elim[idx] = []int{v}
						}
					}
				}
				if len(elim) > 0 {
					return Step{
						Technique: "x_wing",
						Cell:      -1,
						Eliminate: elim,
						Highlight: []int{a.p1*9 + a.line, a.p2*9 + a.line, b.p1*9 + b.line, b.p2*9 + b.line},
						Reason:    fmt.Sprintf("X-Wing cho số %d ở cột %d, %d và hàng %d, %d", v, a.line+1, b.line+1, a.p1+1, a.p2+1),
					}, true
				}
			}
		}
	}
	return Step{}, false
}
