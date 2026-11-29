package sudoku

import (
	"errors"
	"math/bits"
)

var ErrNotImplemented = errors.New("chưa cài đặt")

// solver.go — bộ giải Sudoku bằng backtracking + MRV và bitmask hàng/cột/khối.

const allDigitsMask uint16 = 0x3FE // bit 1..9

type solverState struct {
	grid    Grid
	rowMask [9]uint16
	colMask [9]uint16
	boxMask [9]uint16
}

func newSolverState(g Grid) (solverState, bool) {
	s := solverState{grid: g}
	for i, v := range g {
		if v == 0 {
			continue
		}
		if v > 9 {
			return s, false
		}
		r, c, b := Row(i), Col(i), Box(i)
		bit := uint16(1) << v
		if (s.rowMask[r]|s.colMask[c]|s.boxMask[b])&bit != 0 {
			return s, false
		}
		s.rowMask[r] |= bit
		s.colMask[c] |= bit
		s.boxMask[b] |= bit
	}
	return s, true
}

func (s *solverState) candidates(idx int) uint16 {
	used := s.rowMask[Row(idx)] | s.colMask[Col(idx)] | s.boxMask[Box(idx)]
	return allDigitsMask &^ used
}

// nextMRV tìm ô trống có ít ứng viên nhất (Minimum Remaining Values).
// Trả về idx = -1 nếu bảng đã được điền đầy.
func (s *solverState) nextMRV() (idx int, cands uint16) {
	idx = -1
	bestCount := 10
	for i, v := range s.grid {
		if v != 0 {
			continue
		}
		m := s.candidates(i)
		cnt := bits.OnesCount16(m)
		if cnt == 0 {
			return i, 0
		}
		if cnt < bestCount {
			bestCount = cnt
			idx = i
			cands = m
			if cnt == 1 {
				return idx, cands
			}
		}
	}
	return idx, cands
}

func (s *solverState) place(idx int, v uint8) {
	bit := uint16(1) << v
	s.grid[idx] = v
	s.rowMask[Row(idx)] |= bit
	s.colMask[Col(idx)] |= bit
	s.boxMask[Box(idx)] |= bit
}

func (s *solverState) remove(idx int, v uint8) {
	bit := uint16(1) << v
	s.grid[idx] = 0
	s.rowMask[Row(idx)] &^= bit
	s.colMask[Col(idx)] &^= bit
	s.boxMask[Box(idx)] &^= bit
}

// Solve trả về bảng đã giải; ok=false nếu vô nghiệm hoặc bảng đầu vào không hợp lệ.
func Solve(g Grid) (solved Grid, ok bool) {
	s, valid := newSolverState(g)
	if !valid {
		return g, false
	}
	if s.solveFirst() {
		return s.grid, true
	}
	return g, false
}

func (s *solverState) solveFirst() bool {
	// Lan truyền naked single trước khi rẽ nhánh để tăng tốc.
	var placed [81]int
	var placedVal [81]uint8
	nPlaced := 0
	defer func() {
		for i := nPlaced - 1; i >= 0; i-- {
			s.remove(placed[i], placedVal[i])
		}
	}()

	for {
		idx, cands := s.nextMRV()
		if idx == -1 {
			// Bảng đã điền đầy; giữ nguyên kết quả trước khi trả về.
			nPlaced = 0
			return true
		}
		if cands == 0 {
			return false
		}
		if bits.OnesCount16(cands) == 1 {
			v := uint8(bits.TrailingZeros16(cands))
			s.place(idx, v)
			placed[nPlaced] = idx
			placedVal[nPlaced] = v
			nPlaced++
			continue
		}
		for cands != 0 {
			v := uint8(bits.TrailingZeros16(cands))
			cands &= cands - 1
			s.place(idx, v)
			if s.solveFirst() {
				nPlaced = 0
				return true
			}
			s.remove(idx, v)
		}
		return false
	}
}

// CountSolutions đếm số nghiệm của g nhưng dừng sớm khi đạt limit.
func CountSolutions(g Grid, limit int) int {
	if limit <= 0 {
		return 0
	}
	s, valid := newSolverState(g)
	if !valid {
		return 0
	}
	count := 0
	s.countRec(limit, &count)
	return count
}

func (s *solverState) countRec(limit int, count *int) {
	if *count >= limit {
		return
	}
	var placed [81]int
	var placedVal [81]uint8
	nPlaced := 0
	defer func() {
		for i := nPlaced - 1; i >= 0; i-- {
			s.remove(placed[i], placedVal[i])
		}
	}()

	for {
		idx, cands := s.nextMRV()
		if idx == -1 {
			*count++
			return
		}
		if cands == 0 {
			return
		}
		if bits.OnesCount16(cands) == 1 {
			v := uint8(bits.TrailingZeros16(cands))
			s.place(idx, v)
			placed[nPlaced] = idx
			placedVal[nPlaced] = v
			nPlaced++
			continue
		}
		for cands != 0 {
			v := uint8(bits.TrailingZeros16(cands))
			cands &= cands - 1
			s.place(idx, v)
			s.countRec(limit, count)
			s.remove(idx, v)
			if *count >= limit {
				return
			}
		}
		return
	}
}
