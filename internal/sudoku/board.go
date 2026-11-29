// Package sudoku chứa LOGIC THUẦN của Sudoku (không biết gì về giao diện).
//
// board.go — kiểu dữ liệu bảng và các hàm tiện ích cơ bản.
package sudoku

import (
	"errors"
	"strings"
)

// Grid là bảng 9x9 trải phẳng thành 81 phần tử; 0 = ô trống.
// Chỉ số ô idx = row*9 + col.
type Grid [81]uint8

func Row(idx int) int { return idx / 9 }
func Col(idx int) int { return idx % 9 }
func Box(idx int) int { return (idx/27)*3 + (idx%9)/3 }

// Parse đọc chuỗi 81 ký tự ('1'-'9', '0' hoặc '.' = trống).
func Parse(s string) (Grid, error) {
	var g Grid
	s = strings.TrimSpace(s)
	if len(s) != 81 {
		return g, errors.New("chuỗi phải đúng 81 ký tự")
	}
	for i, ch := range s {
		switch {
		case ch >= '1' && ch <= '9':
			g[i] = uint8(ch - '0')
		case ch == '0' || ch == '.':
		default:
			return g, errors.New("ký tự không hợp lệ")
		}
	}
	return g, nil
}

// String chuyển bảng thành chuỗi 81 ký tự ('0' = trống).
func (g Grid) String() string {
	b := make([]byte, 81)
	for i, v := range g {
		b[i] = '0' + v
	}
	return string(b)
}

// sameUnit cho biết hai ô có chung hàng, cột hoặc khối 3x3 hay không.
func sameUnit(a, b int) bool {
	return Row(a) == Row(b) || Col(a) == Col(b) || Box(a) == Box(b)
}

// peersTable lưu trước 20 ô cùng hàng/cột/khối cho mỗi ô để tránh cấp phát bộ nhớ lặp lại.
var peersTable [81][20]int

func init() {
	for idx := 0; idx < 81; idx++ {
		n := 0
		for i := 0; i < 81; i++ {
			if i != idx && sameUnit(idx, i) {
				peersTable[idx][n] = i
				n++
			}
		}
	}
}

// Peers trả về 20 ô cùng hàng/cột/khối với idx (không gồm idx).
func Peers(idx int) []int {
	out := make([]int, 20)
	copy(out, peersTable[idx][:])
	return out
}

// Candidates trả về bitmask các số khả dụng cho ô idx (bit n = số n, n=1..9).
func Candidates(g *Grid, idx int) uint16 {
	mask := uint16(0x3FE) // bit 1..9
	for _, p := range peersTable[idx] {
		if v := g[p]; v != 0 {
			mask &^= 1 << v
		}
	}
	return mask
}

// IsValidPlacement kiểm tra đặt n vào idx có xung đột hàng/cột/khối không.
func IsValidPlacement(g *Grid, idx int, n uint8) bool {
	return Candidates(g, idx)&(1<<n) != 0
}

// ClueCount trả về số ô đã điền (khác 0) trên bảng.
func ClueCount(g Grid) int {
	n := 0
	for _, v := range g {
		if v != 0 {
			n++
		}
	}
	return n
}
