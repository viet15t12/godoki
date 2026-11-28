package sudoku

// hints.go — suy luận "kiểu người" để gợi ý từng bước và chấm độ khó.
//
// Mỗi kỹ thuật là một hàm: nhận trạng thái hiện tại (số đã điền + ghi chú ứng
// viên) và trả về một Step mô tả nước đi kèm LÝ DO bằng tiếng Việt.
// Giai đoạn 7 cài: Naked Single, Hidden Single, Naked Pair, Pointing Pair, X-Wing.

// Step là một bước suy luận.
type Step struct {
	Technique string        // "naked_single", "hidden_single", ...
	Cell      int           // ô sẽ điền (nếu là bước điền số), -1 nếu chỉ loại ứng viên
	Value     int           // số sẽ điền, 0 nếu chỉ loại ứng viên
	Eliminate map[int][]int // ô -> các ứng viên bị loại (nếu có)
	Highlight []int         // các ô liên quan, để giao diện tô sáng
	Reason    string        // giải thích cho người chơi
}

// NextStep tìm bước suy luận dễ nhất có thể làm ở trạng thái g.
func NextStep(g Grid) (Step, bool) {
	// TODO (giai đoạn 7)
	return Step{}, false
}
