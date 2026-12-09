package sudoku

import (
	"testing"
	"time"
)

func TestFallbackPuzzlesAllValidAndUnique(t *testing.T) {
	for _, d := range AllDifficulties {
		list := fallbackPuzzleStrings[d]
		if len(list) == 0 {
			t.Fatalf("thiếu đề dự phòng cho %s", d)
		}
		for i, raw := range list {
			p, err := Parse(raw)
			if err != nil {
				t.Fatalf("fallback %s[%d] Parse lỗi: %v", d, i, err)
			}
			if CountSolutions(p, 2) != 1 {
				t.Fatalf("fallback %s[%d] không có nghiệm duy nhất", d, i)
			}
		}
	}
}

func TestDailySeedDeterministic(t *testing.T) {
	s1 := DailySeed(Hard, "2026-11-29")
	s2 := DailySeed(Hard, "2026-11-29")
	s3 := DailySeed(Hard, "2026-11-30")
	if s1 != s2 {
		t.Fatalf("DailySeed không ổn định: %d vs %d", s1, s2)
	}
	if s1 == s3 {
		t.Fatalf("DailySeed trùng giữa 2 ngày khác nhau")
	}

	d1, err := GenerateDaily(Easy, "2026-11-29")
	if err != nil {
		t.Fatalf("GenerateDaily lỗi: %v", err)
	}
	d2, err := GenerateDaily(Easy, "2026-11-29")
	if err != nil {
		t.Fatalf("GenerateDaily lần 2 lỗi: %v", err)
	}
	if d1.Puzzle != d2.Puzzle || d1.Solution != d2.Solution {
		t.Fatalf("GenerateDaily không tạo cùng một đề cho cùng ngày")
	}
}

func TestPoolBackgroundWarmAndFastAcquire(t *testing.T) {
	pool := NewPool(2)
	pool.Start()
	defer pool.Stop()

	// Chờ pool sinh ít nhất 1 đề Easy và Medium.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if pool.Len(Easy) >= 1 && pool.Len(Medium) >= 1 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	if pool.Len(Easy) < 1 {
		t.Fatalf("pool chưa kịp sinh đề Easy sau 5s")
	}

	start := time.Now()
	item, err := pool.Acquire(Easy)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("Acquire(Easy) lỗi: %v", err)
	}
	if elapsed > 100*time.Millisecond {
		t.Fatalf("Acquire từ pool mất %v (> 100ms)", elapsed)
	}
	if CountSolutions(item.Puzzle, 2) != 1 {
		t.Fatalf("đề từ pool không có nghiệm duy nhất")
	}
}

