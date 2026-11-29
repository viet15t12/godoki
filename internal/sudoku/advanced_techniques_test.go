package sudoku

import (
	"math/rand/v2"
	"testing"
)

func TestAdvancedTechniquesUnit(t *testing.T) {
	t.Run("swordfish", func(t *testing.T) {
		var g Grid
		var cands [81]uint16
		bit := uint16(1 << 7)
		// Hàng 0: cột 0, 3; Hàng 3: cột 3, 6; Hàng 6: cột 0, 6 -> Swordfish trên cột 0, 3, 6.
		cands[0*9+0] = bit | (1 << 1)
		cands[0*9+3] = bit | (1 << 2)
		cands[3*9+3] = bit | (1 << 3)
		cands[3*9+6] = bit | (1 << 4)
		cands[6*9+0] = bit | (1 << 5)
		cands[6*9+6] = bit | (1 << 6)
		// Ô mục tiêu ở hàng 1, cột 0 có ứng viên 7 -> bị loại.
		cands[1*9+0] = bit | (1 << 9)

		step, ok := findFish(g, cands, 3, TechSwordfish)
		if !ok || step.Technique != TechSwordfish.String() {
			t.Fatalf("Swordfish thất bại: ok=%v tech=%s", ok, step.Technique)
		}
		if len(step.Eliminate[1*9+0]) != 1 || step.Eliminate[1*9+0][0] != 7 {
			t.Fatalf("Swordfish loại sai: %v", step.Eliminate)
		}
	})

	t.Run("xy_wing", func(t *testing.T) {
		var g Grid
		var cands [81]uint16
		// Pivot (0,0) = {1,2}; Wing1 (0,4) = {1,3}; Wing2 (4,0) = {2,3}.
		// Ô (4,4) nhìn thấy cả (0,4) và (4,0) và có {3,9} -> loại 3.
		cands[0*9+0] = (1 << 1) | (1 << 2)
		cands[0*9+4] = (1 << 1) | (1 << 3)
		cands[4*9+0] = (1 << 2) | (1 << 3)
		cands[4*9+4] = (1 << 3) | (1 << 9)

		step, ok := findXYWing(g, cands)
		if !ok || step.Technique != TechXYWing.String() {
			t.Fatalf("XY-Wing thất bại: ok=%v tech=%s", ok, step.Technique)
		}
		if len(step.Eliminate[4*9+4]) != 1 || step.Eliminate[4*9+4][0] != 3 {
			t.Fatalf("XY-Wing loại sai: %v", step.Eliminate)
		}
	})

	t.Run("xyz_wing", func(t *testing.T) {
		var g Grid
		var cands [81]uint16
		// Pivot (0,0) = {1,2,3}; Wing1 (0,1) = {1,3} (cùng khối 0 & hàng 0); Wing2 (4,0) = {2,3} (cùng cột 0).
		// Ô (1,0) nhìn thấy pivot (0,0), wing1 (0,1) (cùng khối 0), wing2 (4,0) (cùng cột 0) -> loại 3.
		cands[0*9+0] = (1 << 1) | (1 << 2) | (1 << 3)
		cands[0*9+1] = (1 << 1) | (1 << 3)
		cands[4*9+0] = (1 << 2) | (1 << 3)
		cands[1*9+0] = (1 << 3) | (1 << 8)

		step, ok := findXYZWing(g, cands)
		if !ok || step.Technique != TechXYZWing.String() {
			t.Fatalf("XYZ-Wing thất bại: ok=%v tech=%s", ok, step.Technique)
		}
		if len(step.Eliminate[1*9+0]) != 1 || step.Eliminate[1*9+0][0] != 3 {
			t.Fatalf("XYZ-Wing loại sai: %v", step.Eliminate)
		}
	})

	t.Run("unique_rectangle_type1", func(t *testing.T) {
		var g Grid
		var cands [81]uint16
		// 4 góc trải trên 2 khối (khối 0 và khối 1): (0,0), (0,3), (1,0), (1,3).
		pair := uint16((1 << 4) | (1 << 5))
		cands[0*9+0] = pair
		cands[0*9+3] = pair
		cands[1*9+0] = pair
		cands[1*9+3] = pair | (1 << 9)

		step, ok := findUniqueRectangle(g, cands)
		if !ok || step.Technique != TechUniqueRect.String() {
			t.Fatalf("Unique Rectangle thất bại: ok=%v tech=%s", ok, step.Technique)
		}
		if len(step.Eliminate[1*9+3]) != 2 {
			t.Fatalf("Unique Rectangle loại sai: %v", step.Eliminate)
		}
	})

	t.Run("simple_coloring_trap", func(t *testing.T) {
		var g Grid
		var cands [81]uint16
		bit := uint16(1 << 6)
		// Liên kết mạnh số 6:
		// Hàng 0: (0,0) == (0,4) [màu 1, màu 2]
		// Cột 4:  (0,4) == (4,4) [màu 2, màu 1]
		// Hàng 4: (4,4) == (4,8) [màu 1, màu 2]
		// Ô (0,8) nhìn thấy (0,0) [màu 1] và (4,8) [màu 2] -> loại 6!
		// Để hàng 0 vẫn là liên kết mạnh cho 6, đặt (0,8) không nằm hàng 0:
		// Thực ra ô (4,0) nhìn thấy (0,0) [cột 0, màu 1] và (4,8) [hàng 4, màu 2]!
		// Không, hàng 4 chỉ được có 2 ô có 6; nên dùng thêm 1 cạnh:
		// Cột 0: (0,0)[1] == (3,0)[2]
		// Hàng 3: (3,0)[2] == (3,5)[1]
		// Cột 5: (3,5)[1] == (7,5)[2]
		// Ô (0,5) nhìn thấy (0,0)[1] (hàng 0) và (7,5)[2] (cột 5) -> nhưng cột 5 chỉ được có 2 ô!
		// Dùng 2 ô khác hàng/cột: (0,0)[1] == (0,3)[2] (hàng 0), (0,3)[2] == (4,3)[1] (cột 3), (4,3)[1] == (4,7)[2] (hàng 4), (4,7)[2] == (7,7)[1] (cột 7)
		// Ô (7,0) nhìn thấy (0,0)[1] và (7,7)[1] -> cùng màu; ô (0,7) nhìn thấy (0,0)[1] và (4,7)[2] (cột 7 có 3 ô? Không).
		// Đơn giản nhất: dùng khối cho cạnh đầu tiên!
		// Khối 0: (0,0)[1] == (1,1)[2]
		// Hàng 1: (1,1)[2] == (1,5)[1]
		// Cột 5:  (1,5)[1] == (5,5)[2]
		// Ô (0,5) nhìn thấy (0,0)[1] (hàng 0) và (5,5)[2] (cột 5) — không được vì cột 5 cần đúng 2 ô.
		// Vậy dùng (5,0): nhìn thấy (0,0)[1] (cột 0) và (5,5)[2] (hàng 5)! Cột 0, hàng 5 không phải liên kết mạnh!
		cands[0*9+0] = bit | (1 << 1)
		cands[1*9+1] = bit | (1 << 2)
		cands[1*9+5] = bit | (1 << 3)
		cands[5*9+5] = bit | (1 << 4)
		cands[5*9+0] = bit | (1 << 9) // bẫy màu: thấy (0,0)[1] qua cột 0 và (5,5)[2] qua hàng 5
		// Phá liên kết mạnh ngoài ý muốn ở cột 0 và hàng 5 (có 3 ô ứng viên 6):
		cands[8*9+0] = bit | (1 << 7)
		cands[5*9+8] = bit | (1 << 8)

		step, ok := findSimpleColoring(g, cands)
		if !ok || step.Technique != TechSimpleColoring.String() {
			t.Fatalf("Simple Coloring thất bại: ok=%v tech=%s", ok, step.Technique)
		}
		if len(step.Eliminate[5*9+0]) != 1 || step.Eliminate[5*9+0][0] != 6 {
			t.Fatalf("Simple Coloring loại sai: %v", step.Eliminate)
		}
	})
}

func TestAdvancedTechniquesNeverEliminateSolution(t *testing.T) {
	// Kiểm tra trên các đề khó (20-26 clues) rằng toàn bộ thang kỹ thuật 1..18 không bao giờ loại sai đáp án.
	rng := rand.New(rand.NewPCG(777, 888))
	solvedByHuman := 0
	for i := 0; i < 20; i++ {
		full := generateFullWithRand(rng)
		p, ok := Dig(full, 22, 26, false, rng)
		if !ok {
			continue
		}
		res := HumanSolve(p)
		verifyStepsSafe(t, p, full, res.Steps)
		if res.Solved {
			solvedByHuman++
		}
	}
	if solvedByHuman == 0 {
		t.Fatalf("HumanSolve không giải được đề nào trong 20 đề khó")
	}
}
