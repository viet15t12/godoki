package sudoku

import (
	"fmt"
	"math/bits"
)

// Technique biểu diễn bậc kỹ thuật suy luận kiểu người (1..18 theo thang độ khó).
type Technique int

const (
	TechNone Technique = iota
	TechNakedSingle
	TechHiddenSingle
	TechPointing
	TechClaiming
	TechNakedPair
	TechHiddenPair
	TechNakedTriple
	TechHiddenTriple
	TechXWing
	TechNakedQuad
	TechHiddenQuad
	TechSwordfish
	TechXYWing
	TechXYZWing
	TechUniqueRect
	TechJellyfish
	TechSimpleColoring
	TechAIC
	TechForcingChain
)

var techMeta = [...]struct {
	code   string
	weight int
}{
	TechNone:           {"none", 0},
	TechNakedSingle:    {"naked_single", 1},
	TechHiddenSingle:   {"hidden_single", 2},
	TechPointing:       {"pointing_pair", 5},
	TechClaiming:       {"locked_claiming", 6},
	TechNakedPair:      {"naked_pair", 8},
	TechHiddenPair:     {"hidden_pair", 10},
	TechNakedTriple:    {"naked_triple", 12},
	TechHiddenTriple:   {"hidden_triple", 14},
	TechXWing:          {"x_wing", 20},
	TechNakedQuad:      {"naked_quad", 24},
	TechHiddenQuad:     {"hidden_quad", 24},
	TechSwordfish:      {"swordfish", 28},
	TechXYWing:         {"xy_wing", 32},
	TechXYZWing:        {"xyz_wing", 35},
	TechUniqueRect:     {"unique_rectangle", 38},
	TechJellyfish:      {"jellyfish", 42},
	TechSimpleColoring: {"x_chain", 50},
	TechAIC:            {"aic", 60},
	TechForcingChain:   {"forcing_chain", 75},
}

func (t Technique) String() string {
	if int(t) >= 0 && int(t) < len(techMeta) {
		return techMeta[t].code
	}
	return "unknown"
}

func (t Technique) Weight() int {
	if int(t) >= 0 && int(t) < len(techMeta) {
		return techMeta[t].weight
	}
	return 0
}

// ParseTechnique chuyển mã chuỗi kỹ thuật thành Technique.
func ParseTechnique(code string) Technique {
	for i := 1; i < len(techMeta); i++ {
		if techMeta[i].code == code {
			return Technique(i)
		}
	}
	return TechNone
}

// HumanResult là kết quả giải đề theo thang kỹ thuật người.
type HumanResult struct {
	Solved  bool
	Steps   []Step
	Hardest Technique
	Score   int
}

// HumanSolve giải đề bằng các kỹ thuật suy luận kiểu người theo thứ tự từ rẻ đến đắt.
func HumanSolve(puzzle Grid) HumanResult {
	g := puzzle
	cands := InitCandidates(g)
	var res HumanResult

	for {
		solved := true
		for i := 0; i < 81; i++ {
			if g[i] == 0 {
				solved = false
				break
			}
		}
		if solved {
			res.Solved = true
			return res
		}

		step, ok := NextStepWithCandidates(g, cands)
		if !ok {
			return res
		}

		tech := ParseTechnique(step.Technique)
		if tech > res.Hardest {
			res.Hardest = tech
		}
		res.Score += tech.Weight()
		res.Steps = append(res.Steps, step)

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

// findClaiming (Locked Candidates - Claiming / Box-Line Reduction):
// Trong một hàng (hoặc cột), nếu mọi vị trí còn lại của số v đều nằm trong cùng một khối,
// thì loại v khỏi các ô khác của khối đó ngoài hàng/cột đó.
func findClaiming(g Grid, cands [81]uint16) (Step, bool) {
	// Duyệt 9 hàng (0..8) và 9 cột (9..17).
	for uIdx := 0; uIdx < 18; uIdx++ {
		u := allUnits[uIdx]
		for v := 1; v <= 9; v++ {
			bit := uint16(1 << v)
			var cells []int
			for _, idx := range u.cells {
				if g[idx] == 0 && cands[idx]&bit != 0 {
					cells = append(cells, idx)
				}
			}
			if len(cells) < 2 || len(cells) > 3 {
				continue
			}
			b0 := Box(cells[0])
			sameBox := true
			for _, idx := range cells[1:] {
				if Box(idx) != b0 {
					sameBox = false
					break
				}
			}
			if !sameBox {
				continue
			}
			elim := make(map[int][]int)
			for _, idx := range allUnits[18+b0].cells {
				if g[idx] != 0 || cands[idx]&bit == 0 {
					continue
				}
				if u.kind == unitRow && Row(idx) == u.index {
					continue
				}
				if u.kind == unitCol && Col(idx) == u.index {
					continue
				}
				elim[idx] = []int{v}
			}
			if len(elim) > 0 {
				return Step{
					Technique: TechClaiming.String(),
					Cell:      -1,
					Eliminate: elim,
					Highlight: cells,
					Reason:    fmt.Sprintf("Số %d trong %s chỉ nằm ở khối %d, loại khỏi phần còn lại của khối", v, u.name(), b0+1),
				}, true
			}
		}
	}
	return Step{}, false
}

// findHiddenSubset tìm Hidden Pair (n=2), Hidden Triple (n=3), Hidden Quad (n=4).
func findHiddenSubset(g Grid, cands [81]uint16, n int, tech Technique) (Step, bool) {
	for _, u := range allUnits {
		// Với mỗi chữ số 1..9, tính bitmask 9-bit các vị trí trong đơn vị (0..8).
		var digitPos [10]uint16
		var availDigits []int
		for d := 1; d <= 9; d++ {
			bit := uint16(1 << d)
			var posMask uint16
			for k, idx := range u.cells {
				if g[idx] == 0 && cands[idx]&bit != 0 {
					posMask |= 1 << k
				}
			}
			cnt := bits.OnesCount16(posMask)
			if cnt >= 2 && cnt <= n {
				digitPos[d] = posMask
				availDigits = append(availDigits, d)
			}
		}
		if len(availDigits) < n {
			continue
		}

		var chosen [4]int
		var search func(start, depth int, unionPos uint16) (Step, bool)
		search = func(start, depth int, unionPos uint16) (Step, bool) {
			if depth == n {
				if bits.OnesCount16(unionPos) != n {
					return Step{}, false
				}
				var digitMask uint16
				for i := 0; i < n; i++ {
					digitMask |= 1 << chosen[i]
				}
				elim := make(map[int][]int)
				var hl []int
				for k := 0; k < 9; k++ {
					if unionPos&(1<<k) == 0 {
						continue
					}
					idx := u.cells[k]
					hl = append(hl, idx)
					if extra := cands[idx] &^ digitMask; extra != 0 {
						elim[idx] = maskDigits(extra)
					}
				}
				if len(elim) > 0 {
					return Step{
						Technique: tech.String(),
						Cell:      -1,
						Eliminate: elim,
						Highlight: hl,
						Reason:    fmt.Sprintf("Bộ %d ẩn %v trong %s loại các ứng viên thừa", n, chosen[:n], u.name()),
					}, true
				}
				return Step{}, false
			}
			for i := start; i <= len(availDigits)-(n-depth); i++ {
				d := availDigits[i]
				nextUnion := unionPos | digitPos[d]
				if bits.OnesCount16(nextUnion) > n {
					continue
				}
				chosen[depth] = d
				if step, ok := search(i+1, depth+1, nextUnion); ok {
					return step, true
				}
			}
			return Step{}, false
		}
		if step, ok := search(0, 0, 0); ok {
			return step, true
		}
	}
	return Step{}, false
}

// findNakedSubset tìm Naked Triple (n=3) hoặc Naked Quad (n=4).
func findNakedSubset(g Grid, cands [81]uint16, n int, tech Technique) (Step, bool) {
	for _, u := range allUnits {
		var eligible []int
		for _, idx := range u.cells {
			if g[idx] != 0 {
				continue
			}
			cnt := bits.OnesCount16(cands[idx])
			if cnt >= 2 && cnt <= n {
				eligible = append(eligible, idx)
			}
		}
		if len(eligible) < n {
			continue
		}

		var chosen [4]int
		var search func(start, depth int, unionMask uint16) (Step, bool)
		search = func(start, depth int, unionMask uint16) (Step, bool) {
			if depth == n {
				if bits.OnesCount16(unionMask) != n {
					return Step{}, false
				}
				elim := make(map[int][]int)
				for _, idx := range u.cells {
					if g[idx] != 0 {
						continue
					}
					inSet := false
					for i := 0; i < n; i++ {
						if chosen[i] == idx {
							inSet = true
							break
						}
					}
					if inSet {
						continue
					}
					if overlap := cands[idx] & unionMask; overlap != 0 {
						elim[idx] = maskDigits(overlap)
					}
				}
				if len(elim) > 0 {
					hl := make([]int, n)
					copy(hl, chosen[:n])
					return Step{
						Technique: tech.String(),
						Cell:      -1,
						Eliminate: elim,
						Highlight: hl,
						Reason:    fmt.Sprintf("Bộ %d trần %v trong %s loại bỏ ứng viên trùng", n, maskDigits(unionMask), u.name()),
					}, true
				}
				return Step{}, false
			}
			for i := start; i <= len(eligible)-(n-depth); i++ {
				idx := eligible[i]
				nextUnion := unionMask | cands[idx]
				if bits.OnesCount16(nextUnion) > n {
					continue
				}
				chosen[depth] = idx
				if step, ok := search(i+1, depth+1, nextUnion); ok {
					return step, true
				}
			}
			return Step{}, false
		}
		if step, ok := search(0, 0, 0); ok {
			return step, true
		}
	}
	return Step{}, false
}

