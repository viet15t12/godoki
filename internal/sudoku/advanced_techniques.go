package sudoku

import (
	"fmt"
	"math/bits"
)

// advanced_techniques.go — các kỹ thuật suy luận nâng cao bậc 9..18:
// Swordfish, Jellyfish, XY-Wing, XYZ-Wing, Unique Rectangle (loại 1 & 2),
// Simple Coloring / X-Chain, AIC, và Forcing Chain / Nishio.

// findFish tìm X-Wing (n=2), Swordfish (n=3), Jellyfish (n=4).
func findFish(g Grid, cands [81]uint16, n int, tech Technique) (Step, bool) {
	for v := 1; v <= 9; v++ {
		bit := uint16(1 << v)

		// 1) Cơ sở theo hàng -> loại trên cột.
		var rowMasks [9]uint16
		var availRows []int
		for r := 0; r < 9; r++ {
			var m uint16
			for c := 0; c < 9; c++ {
				idx := r*9 + c
				if g[idx] == 0 && cands[idx]&bit != 0 {
					m |= 1 << c
				}
			}
			cnt := bits.OnesCount16(m)
			if cnt >= 2 && cnt <= n {
				rowMasks[r] = m
				availRows = append(availRows, r)
			}
		}
		if len(availRows) >= n {
			var chosen [4]int
			var searchRows func(start, depth int, colUnion uint16) (Step, bool)
			searchRows = func(start, depth int, colUnion uint16) (Step, bool) {
				if depth == n {
					if bits.OnesCount16(colUnion) != n {
						return Step{}, false
					}
					var rowSet [9]bool
					for i := 0; i < n; i++ {
						rowSet[chosen[i]] = true
					}
					elim := make(map[int][]int)
					for r := 0; r < 9; r++ {
						if rowSet[r] {
							continue
						}
						for c := 0; c < 9; c++ {
							if colUnion&(1<<c) == 0 {
								continue
							}
							idx := r*9 + c
							if g[idx] == 0 && cands[idx]&bit != 0 {
								elim[idx] = []int{v}
							}
						}
					}
					if len(elim) > 0 {
						var hl []int
						for i := 0; i < n; i++ {
							r := chosen[i]
							for c := 0; c < 9; c++ {
								if rowMasks[r]&(1<<c) != 0 {
									hl = append(hl, r*9+c)
								}
							}
						}
						return Step{
							Technique: tech.String(),
							Cell:      -1,
							Eliminate: elim,
							Highlight: hl,
							Reason:    fmt.Sprintf("%s cho số %d theo hàng loại các ứng viên cùng cột", tech.String(), v),
						}, true
					}
					return Step{}, false
				}
				for i := start; i <= len(availRows)-(n-depth); i++ {
					r := availRows[i]
					next := colUnion | rowMasks[r]
					if bits.OnesCount16(next) > n {
						continue
					}
					chosen[depth] = r
					if s, ok := searchRows(i+1, depth+1, next); ok {
						return s, true
					}
				}
				return Step{}, false
			}
			if s, ok := searchRows(0, 0, 0); ok {
				return s, true
			}
		}

		// 2) Cơ sở theo cột -> loại trên hàng.
		var colMasks [9]uint16
		var availCols []int
		for c := 0; c < 9; c++ {
			var m uint16
			for r := 0; r < 9; r++ {
				idx := r*9 + c
				if g[idx] == 0 && cands[idx]&bit != 0 {
					m |= 1 << r
				}
			}
			cnt := bits.OnesCount16(m)
			if cnt >= 2 && cnt <= n {
				colMasks[c] = m
				availCols = append(availCols, c)
			}
		}
		if len(availCols) >= n {
			var chosen [4]int
			var searchCols func(start, depth int, rowUnion uint16) (Step, bool)
			searchCols = func(start, depth int, rowUnion uint16) (Step, bool) {
				if depth == n {
					if bits.OnesCount16(rowUnion) != n {
						return Step{}, false
					}
					var colSet [9]bool
					for i := 0; i < n; i++ {
						colSet[chosen[i]] = true
					}
					elim := make(map[int][]int)
					for c := 0; c < 9; c++ {
						if colSet[c] {
							continue
						}
						for r := 0; r < 9; r++ {
							if rowUnion&(1<<r) == 0 {
								continue
							}
							idx := r*9 + c
							if g[idx] == 0 && cands[idx]&bit != 0 {
								elim[idx] = []int{v}
							}
						}
					}
					if len(elim) > 0 {
						var hl []int
						for i := 0; i < n; i++ {
							c := chosen[i]
							for r := 0; r < 9; r++ {
								if colMasks[c]&(1<<r) != 0 {
									hl = append(hl, r*9+c)
								}
							}
						}
						return Step{
							Technique: tech.String(),
							Cell:      -1,
							Eliminate: elim,
							Highlight: hl,
							Reason:    fmt.Sprintf("%s cho số %d theo cột loại các ứng viên cùng hàng", tech.String(), v),
						}, true
					}
					return Step{}, false
				}
				for i := start; i <= len(availCols)-(n-depth); i++ {
					c := availCols[i]
					next := rowUnion | colMasks[c]
					if bits.OnesCount16(next) > n {
						continue
					}
					chosen[depth] = c
					if s, ok := searchCols(i+1, depth+1, next); ok {
						return s, true
					}
				}
				return Step{}, false
			}
			if s, ok := searchCols(0, 0, 0); ok {
				return s, true
			}
		}
	}
	return Step{}, false
}

// findXYWing tìm mẫu XY-Wing: pivot {x,y}, hai cánh {x,z} và {y,z} đều nhìn thấy pivot.
func findXYWing(g Grid, cands [81]uint16) (Step, bool) {
	for pivot := 0; pivot < 81; pivot++ {
		if g[pivot] != 0 || bits.OnesCount16(cands[pivot]) != 2 {
			continue
		}
		pMask := cands[pivot]
		var wings []int
		for _, p := range peersTable[pivot] {
			if g[p] == 0 && bits.OnesCount16(cands[p]) == 2 && bits.OnesCount16(cands[p]&pMask) == 1 {
				wings = append(wings, p)
			}
		}
		for i := 0; i < len(wings); i++ {
			for j := i + 1; j < len(wings); j++ {
				w1, w2 := wings[i], wings[j]
				if sameUnit(w1, w2) {
					continue
				}
				m1, m2 := cands[w1], cands[w2]
				// Hai cánh phải chia sẻ đúng 1 số z không nằm trong pivot, và cùng phủ đủ {x,y}.
				if (m1&pMask) == (m2&pMask) {
					continue
				}
				zMask := (m1 & m2) &^ pMask
				if bits.OnesCount16(zMask) != 1 {
					continue
				}
				z := bits.TrailingZeros16(zMask)
				elim := make(map[int][]int)
				for _, idx := range peersTable[w1] {
					if idx == pivot || idx == w2 || g[idx] != 0 {
						continue
					}
					if sameUnit(idx, w2) && cands[idx]&zMask != 0 {
						elim[idx] = []int{z}
					}
				}
				if len(elim) > 0 {
					return Step{
						Technique: TechXYWing.String(),
						Cell:      -1,
						Eliminate: elim,
						Highlight: []int{pivot, w1, w2},
						Reason:    fmt.Sprintf("XY-Wing tâm (%d,%d) với hai cánh (%d,%d) và (%d,%d) loại số %d", Row(pivot)+1, Col(pivot)+1, Row(w1)+1, Col(w1)+1, Row(w2)+1, Col(w2)+1, z),
					}, true
				}
			}
		}
	}
	return Step{}, false
}

// findXYZWing tìm mẫu XYZ-Wing: pivot {x,y,z}, hai cánh {x,z} và {y,z} đều nhìn thấy pivot.
// Loại z khỏi mọi ô nhìn thấy đồng thời cả pivot lẫn hai cánh.
func findXYZWing(g Grid, cands [81]uint16) (Step, bool) {
	for pivot := 0; pivot < 81; pivot++ {
		if g[pivot] != 0 || bits.OnesCount16(cands[pivot]) != 3 {
			continue
		}
		pMask := cands[pivot]
		var wings []int
		for _, p := range peersTable[pivot] {
			if g[p] == 0 && bits.OnesCount16(cands[p]) == 2 && (cands[p]&^pMask) == 0 {
				wings = append(wings, p)
			}
		}
		for i := 0; i < len(wings); i++ {
			for j := i + 1; j < len(wings); j++ {
				w1, w2 := wings[i], wings[j]
				m1, m2 := cands[w1], cands[w2]
				if (m1 | m2) != pMask {
					continue
				}
				zMask := m1 & m2
				if bits.OnesCount16(zMask) != 1 {
					continue
				}
				z := bits.TrailingZeros16(zMask)
				elim := make(map[int][]int)
				for _, idx := range peersTable[pivot] {
					if idx == w1 || idx == w2 || g[idx] != 0 {
						continue
					}
					if sameUnit(idx, w1) && sameUnit(idx, w2) && cands[idx]&zMask != 0 {
						elim[idx] = []int{z}
					}
				}
				if len(elim) > 0 {
					return Step{
						Technique: TechXYZWing.String(),
						Cell:      -1,
						Eliminate: elim,
						Highlight: []int{pivot, w1, w2},
						Reason:    fmt.Sprintf("XYZ-Wing tâm (%d,%d) với cánh (%d,%d), (%d,%d) loại số %d", Row(pivot)+1, Col(pivot)+1, Row(w1)+1, Col(w1)+1, Row(w2)+1, Col(w2)+1, z),
					}, true
				}
			}
		}
	}
	return Step{}, false
}

// findUniqueRectangle tìm Unique Rectangle loại 1 và loại 2 trên 4 ô trải đúng 2 khối.
func findUniqueRectangle(g Grid, cands [81]uint16) (Step, bool) {
	for r1 := 0; r1 < 9; r1++ {
		for r2 := r1 + 1; r2 < 9; r2++ {
			for c1 := 0; c1 < 9; c1++ {
				for c2 := c1 + 1; c2 < 9; c2++ {
					corners := [4]int{r1*9 + c1, r1*9 + c2, r2*9 + c1, r2*9 + c2}
					// Phải đều là ô trống.
					allEmpty := true
					for _, idx := range corners {
						if g[idx] != 0 {
							allEmpty = false
							break
						}
					}
					if !allEmpty {
						continue
					}
					// 4 góc phải nằm trong đúng 2 khối.
					var boxMask uint16
					for _, idx := range corners {
						boxMask |= 1 << Box(idx)
					}
					if bits.OnesCount16(boxMask) != 2 {
						continue
					}

					// Tìm cặp {a,b} chung của cả 4 góc (từ các góc chỉ có đúng 2 ứng viên).
					var pairMask uint16
					var exactCount int
					for _, idx := range corners {
						if bits.OnesCount16(cands[idx]) == 2 {
							if pairMask == 0 {
								pairMask = cands[idx]
							}
							if cands[idx] == pairMask {
								exactCount++
							}
						}
					}
					if pairMask == 0 || exactCount < 2 {
						continue
					}
					// Cả 4 góc phải chứa cặp {a,b}.
					validAll := true
					for _, idx := range corners {
						if (cands[idx] & pairMask) != pairMask {
							validAll = false
							break
						}
					}
					if !validAll {
						continue
					}

					// Loại 1: 3 góc đúng {a,b}, 1 góc có thêm ứng viên -> loại a, b ở góc thứ 4.
					if exactCount == 3 {
						for _, idx := range corners {
							if cands[idx] != pairMask {
								elim := map[int][]int{idx: maskDigits(pairMask)}
								return Step{
									Technique: TechUniqueRect.String(),
									Cell:      -1,
									Eliminate: elim,
									Highlight: corners[:],
									Reason:    fmt.Sprintf("Unique Rectangle loại 1 loại cặp %v tại ô (%d,%d)", maskDigits(pairMask), Row(idx)+1, Col(idx)+1),
								}, true
							}
						}
					}

					// Loại 2: 2 góc đúng {a,b}, 2 góc còn lại (roof) cùng hàng/cột và có chung đúng 1 số dư x -> loại x khỏi các ô nhìn thấy cả 2 roof.
					if exactCount == 2 {
						var roofs [2]int
						rn := 0
						for _, idx := range corners {
							if cands[idx] != pairMask {
								roofs[rn] = idx
								rn++
							}
						}
						if rn == 2 && sameUnit(roofs[0], roofs[1]) {
							ex1 := cands[roofs[0]] &^ pairMask
							ex2 := cands[roofs[1]] &^ pairMask
							if ex1 == ex2 && bits.OnesCount16(ex1) == 1 {
								x := bits.TrailingZeros16(ex1)
								elim := make(map[int][]int)
								for _, idx := range peersTable[roofs[0]] {
									if idx == roofs[1] || g[idx] != 0 {
										continue
									}
									if sameUnit(idx, roofs[1]) && cands[idx]&ex1 != 0 {
										elim[idx] = []int{x}
									}
								}
								if len(elim) > 0 {
									return Step{
										Technique: TechUniqueRect.String(),
										Cell:      -1,
										Eliminate: elim,
										Highlight: corners[:],
										Reason:    fmt.Sprintf("Unique Rectangle loại 2 loại số %d ở các ô nhìn thấy (%d,%d) và (%d,%d)", x, Row(roofs[0])+1, Col(roofs[0])+1, Row(roofs[1])+1, Col(roofs[1])+1),
									}, true
								}
							}
						}
					}
				}
			}
		}
	}
	return Step{}, false
}

// findSimpleColoring (X-Chain / Simple Coloring): tô 2 màu đồ thị liên kết mạnh cho từng chữ số.
func findSimpleColoring(g Grid, cands [81]uint16) (Step, bool) {
	for d := 1; d <= 9; d++ {
		bit := uint16(1 << d)
		var adj [81][]int
		hasEdge := false
		for _, u := range allUnits {
			var cells []int
			for _, idx := range u.cells {
				if g[idx] == 0 && cands[idx]&bit != 0 {
					cells = append(cells, idx)
				}
			}
			if len(cells) == 2 {
				a, b := cells[0], cells[1]
				adj[a] = append(adj[a], b)
				adj[b] = append(adj[b], a)
				hasEdge = true
			}
		}
		if !hasEdge {
			continue
		}

		var color [81]int8 // 0 = chưa thăm, 1 / 2 = hai màu
		for start := 0; start < 81; start++ {
			if len(adj[start]) == 0 || color[start] != 0 {
				continue
			}
			var comp [2][]int
			queue := []int{start}
			color[start] = 1
			comp[0] = append(comp[0], start)

			for len(queue) > 0 {
				cur := queue[0]
				queue = queue[1:]
				nextColor := int8(3 - color[cur])
				for _, nb := range adj[cur] {
					if color[nb] == 0 {
						color[nb] = nextColor
						comp[nextColor-1] = append(comp[nextColor-1], nb)
						queue = append(queue, nb)
					}
				}
			}

			// Quy tắc 1 (Color Wrap): hai ô cùng màu nhìn thấy nhau -> màu đó sai, loại d khỏi cả màu đó.
			for ci := 0; ci < 2; ci++ {
				conflict := false
				for i := 0; i < len(comp[ci]) && !conflict; i++ {
					for j := i + 1; j < len(comp[ci]); j++ {
						if sameUnit(comp[ci][i], comp[ci][j]) {
							conflict = true
							break
						}
					}
				}
				if conflict {
					elim := make(map[int][]int)
					for _, idx := range comp[ci] {
						elim[idx] = []int{d}
					}
					return Step{
						Technique: TechSimpleColoring.String(),
						Cell:      -1,
						Eliminate: elim,
						Highlight: append(comp[0], comp[1]...),
						Reason:    fmt.Sprintf("X-Chain (tô màu trùng) cho số %d loại toàn bộ một nhánh màu", d),
					}, true
				}
			}

			// Quy tắc 2 (Color Trap): ô ngoài thành phần nhìn thấy cả hai màu -> loại d khỏi ô đó.
			if len(comp[0]) > 0 && len(comp[1]) > 0 {
				elim := make(map[int][]int)
				for idx := 0; idx < 81; idx++ {
					if g[idx] != 0 || cands[idx]&bit == 0 || color[idx] != 0 {
						continue
					}
					sees0, sees1 := false, false
					for _, c0 := range comp[0] {
						if sameUnit(idx, c0) {
							sees0 = true
							break
						}
					}
					if !sees0 {
						continue
					}
					for _, c1 := range comp[1] {
						if sameUnit(idx, c1) {
							sees1 = true
							break
						}
					}
					if sees0 && sees1 {
						elim[idx] = []int{d}
					}
				}
				if len(elim) > 0 {
					return Step{
						Technique: TechSimpleColoring.String(),
						Cell:      -1,
						Eliminate: elim,
						Highlight: append(comp[0], comp[1]...),
						Reason:    fmt.Sprintf("X-Chain (bẫy màu) cho số %d loại ứng viên nhìn thấy cả hai màu", d),
					}, true
				}
			}
		}
	}
	return Step{}, false
}

// aicNode mã hóa ứng viên (cell, digit) thành số nguyên cell*10 + digit (0..809).
type aicNode int

func makeAICNode(cell, digit int) aicNode { return aicNode(cell*10 + digit) }
func (n aicNode) cell() int               { return int(n) / 10 }
func (n aicNode) digit() int              { return int(n) % 10 }

// findAIC tìm chuỗi xen kẽ mạnh-yếu (Alternating Inference Chain) giới hạn độ dài <= 8.
func findAIC(g Grid, cands [81]uint16) (Step, bool) {
	const maxNodes = 810
	var strong [maxNodes][]aicNode
	var weak [maxNodes][]aicNode
	var active []aicNode

	// Liên kết mạnh trong cùng ô (bivalue cell) và liên kết yếu trong cùng ô.
	for cell := 0; cell < 81; cell++ {
		if g[cell] != 0 || cands[cell] == 0 {
			continue
		}
		ds := maskDigits(cands[cell])
		for _, d := range ds {
			active = append(active, makeAICNode(cell, d))
		}
		if len(ds) == 2 {
			a, b := makeAICNode(cell, ds[0]), makeAICNode(cell, ds[1])
			strong[a] = append(strong[a], b)
			strong[b] = append(strong[b], a)
		}
		for i := 0; i < len(ds); i++ {
			for j := i + 1; j < len(ds); j++ {
				a, b := makeAICNode(cell, ds[i]), makeAICNode(cell, ds[j])
				weak[a] = append(weak[a], b)
				weak[b] = append(weak[b], a)
			}
		}
	}

	// Liên kết mạnh/yếu cùng chữ số trong cùng đơn vị.
	for _, u := range allUnits {
		for d := 1; d <= 9; d++ {
			bit := uint16(1 << d)
			var cells []int
			for _, idx := range u.cells {
				if g[idx] == 0 && cands[idx]&bit != 0 {
					cells = append(cells, idx)
				}
			}
			if len(cells) == 2 {
				a, b := makeAICNode(cells[0], d), makeAICNode(cells[1], d)
				strong[a] = append(strong[a], b)
				strong[b] = append(strong[b], a)
			}
			for i := 0; i < len(cells); i++ {
				for j := i + 1; j < len(cells); j++ {
					a, b := makeAICNode(cells[i], d), makeAICNode(cells[j], d)
					weak[a] = append(weak[a], b)
					weak[b] = append(weak[b], a)
				}
			}
		}
	}

	const maxDepth = 6 // 3 cặp mạnh-yếu (<= 8 node)
	var visited [maxNodes]bool
	for _, start := range active {
		if len(strong[start]) == 0 {
			continue
		}
		// DFS xen kẽ: bước 0 đi mạnh, bước 1 đi yếu, bước 2 đi mạnh...
		var path [maxDepth + 2]aicNode
		path[0] = start
		visited[start] = true

		var dfs func(cur aicNode, depth int, needStrong bool) (Step, bool)
		dfs = func(cur aicNode, depth int, needStrong bool) (Step, bool) {
			if depth > maxDepth {
				return Step{}, false
			}
			if needStrong {
				for _, nxt := range strong[cur] {
					if visited[nxt] {
						continue
					}
					path[depth+1] = nxt
					// Khi vừa kết thúc bằng một liên kết mạnh (depth >= 2 -> ít nhất 4 node: start == a -- b == nxt):
					if depth >= 2 {
						sc, sd := start.cell(), start.digit()
						ec, ed := nxt.cell(), nxt.digit()
						// AIC loại 1: hai đầu cùng chữ số, khác ô -> loại sd khỏi ô nhìn thấy cả sc và ec.
						if sd == ed && sc != ec {
							bit := uint16(1 << sd)
							elim := make(map[int][]int)
							for _, idx := range peersTable[sc] {
								if idx == ec || g[idx] != 0 {
									continue
								}
								if sameUnit(idx, ec) && cands[idx]&bit != 0 {
									elim[idx] = []int{sd}
								}
							}
							if len(elim) > 0 {
								hl := make([]int, 0, depth+2)
								for k := 0; k <= depth+1; k++ {
									hl = append(hl, path[k].cell())
								}
								return Step{
									Technique: TechAIC.String(),
									Cell:      -1,
									Eliminate: elim,
									Highlight: hl,
									Reason:    fmt.Sprintf("Chuỗi AIC cho số %d nối (%d,%d) và (%d,%d)", sd, Row(sc)+1, Col(sc)+1, Row(ec)+1, Col(ec)+1),
								}, true
							}
						}
					}
					visited[nxt] = true
					if s, ok := dfs(nxt, depth+1, false); ok {
						visited[nxt] = false
						return s, true
					}
					visited[nxt] = false
				}
			} else {
				for _, nxt := range weak[cur] {
					if visited[nxt] {
						continue
					}
					visited[nxt] = true
					path[depth+1] = nxt
					if s, ok := dfs(nxt, depth+1, true); ok {
						visited[nxt] = false
						return s, true
					}
					visited[nxt] = false
				}
			}
			return Step{}, false
		}

		if s, ok := dfs(start, 0, true); ok {
			visited[start] = false
			return s, true
		}
		visited[start] = false
	}
	return Step{}, false
}

// propagateSingles lan truyền Naked Single và Hidden Single trên bản sao trạng thái.
// Trả về false nếu gặp mâu thuẫn (ô trống hết ứng viên hoặc đơn vị thiếu chữ số).
func propagateSingles(g Grid, cands [81]uint16) bool {
	for {
		progressed := false
		// 1) Kiểm tra mâu thuẫn và đặt Naked Single.
		for i := 0; i < 81; i++ {
			if g[i] != 0 {
				continue
			}
			m := cands[i]
			if m == 0 {
				return false
			}
			if bits.OnesCount16(m) == 1 {
				v := uint8(bits.TrailingZeros16(m))
				g[i] = v
				cands[i] = 0
				bit := uint16(1 << v)
				for _, p := range peersTable[i] {
					cands[p] &^= bit
				}
				progressed = true
			}
		}
		if progressed {
			continue
		}
		// 2) Hidden Single và kiểm tra mâu thuẫn đơn vị.
		for _, u := range allUnits {
			var present uint16
			for _, idx := range u.cells {
				if g[idx] != 0 {
					present |= 1 << g[idx]
				}
			}
			for v := 1; v <= 9; v++ {
				bit := uint16(1 << v)
				if present&bit != 0 {
					continue
				}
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
				if count == 0 {
					return false
				}
				if count == 1 {
					g[target] = uint8(v)
					cands[target] = 0
					for _, p := range peersTable[target] {
						cands[p] &^= bit
					}
					progressed = true
					break
				}
			}
			if progressed {
				break
			}
		}
		if !progressed {
			return true
		}
	}
}

// findForcingChain (Nishio / Forcing Chain):
// Giả sử ứng viên d tại ô idx là đúng; lan truyền bằng Naked/Hidden Single (bậc 1-2).
// Nếu dẫn đến mâu thuẫn thì loại d khỏi ô idx.
func findForcingChain(g Grid, cands [81]uint16) (Step, bool) {
	// Ưu tiên thử các ô có ít ứng viên trước (nhanh tìm thấy mâu thuẫn).
	for targetCount := 2; targetCount <= 9; targetCount++ {
		for idx := 0; idx < 81; idx++ {
			if g[idx] != 0 || bits.OnesCount16(cands[idx]) != targetCount {
				continue
			}
			m := cands[idx]
			for m != 0 {
				d := bits.TrailingZeros16(m)
				m &= m - 1

				gCopy := g
				cCopy := cands
				gCopy[idx] = uint8(d)
				cCopy[idx] = 0
				bit := uint16(1 << d)
				for _, p := range peersTable[idx] {
					cCopy[p] &^= bit
				}
				if !propagateSingles(gCopy, cCopy) {
					return Step{
						Technique: TechForcingChain.String(),
						Cell:      -1,
						Eliminate: map[int][]int{idx: {d}},
						Highlight: []int{idx},
						Reason:    fmt.Sprintf("Forcing Chain/Nishio: giả sử ô (%d,%d) = %d dẫn đến mâu thuẫn nên loại %d", Row(idx)+1, Col(idx)+1, d, d),
					}, true
				}
			}
		}
	}
	return Step{}, false
}

