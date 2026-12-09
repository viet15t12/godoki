package storage

import (
	"testing"
	"time"
)

func TestMigrate4To6Levels(t *testing.T) {
	dir := t.TempDir()
	loc := time.FixedZone("ICT", 7*3600)
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, loc)

	// Tạo dữ liệu cũ 4 cấp: 1 ván có puzzle (đề Arto Inkala -> extreme), 1 ván không có puzzle (expert -> expert).
	oldStats := Stats{
		Version: CurrentVersion,
		ByDiff: map[string]DiffStats{
			"easy":   {Played: 5, Won: 4, BestTime: 180, BestScore: 2203, TotalTime: 900},
			"expert": {Played: 2, Won: 1, BestTime: 1100, BestScore: 1500, TotalTime: 1100},
		},
	}
	if err := WriteJSONInDir(dir, "stats.json", oldStats); err != nil {
		t.Fatalf("ghi stats cũ lỗi: %v", err)
	}

	oldHist := History{
		Version: CurrentVersion,
		Games: []GameRecord{
			{
				Difficulty:   "expert",
				DurationSec:  1200,
				Score:        1800,
				Mistakes:     0,
				IsPerfectWin: true,
				CompletedAt:  time.Date(2026, 11, 28, 10, 0, 0, 0, loc).Format(time.RFC3339),
				Puzzle:       "800000000003600000070090200050007000000045700000100030001000068008500010090000400",
			},
			{
				Difficulty:   "expert",
				DurationSec:  1100,
				Score:        1500,
				Mistakes:     0,
				IsPerfectWin: true,
				CompletedAt:  time.Date(2026, 11, 29, 10, 0, 0, 0, loc).Format(time.RFC3339),
			},
		},
	}
	if err := WriteJSONInDir(dir, historyFileName, oldHist); err != nil {
		t.Fatalf("ghi history cũ lỗi: %v", err)
	}

	// Chạy di chuyển lần 1.
	migrated, err := MigrateInDir(dir, now)
	if err != nil || !migrated {
		t.Fatalf("MigrateInDir thất bại: migrated=%v err=%v", migrated, err)
	}

	// 1. Kiểm tra file sao lưu đã được tạo.
	if !ExistsInDir(dir, "stats.json.bak-20261129") || !ExistsInDir(dir, "history.json.bak-20261129") {
		t.Fatalf("thiếu file sao lưu .bak-20261129")
	}

	// 2. Kiểm tra ván có puzzle được chấm lại thành extreme và có difficultyScore/hardestTech.
	var newHist History
	if err := ReadJSONInDir(dir, historyFileName, &newHist); err != nil {
		t.Fatalf("đọc history mới lỗi: %v", err)
	}
	if newHist.Games[0].Difficulty != "extreme" || newHist.Games[0].DifficultyScore <= 0 || newHist.Games[0].HardestTech == "" {
		t.Fatalf("ván 0 chấm lại sai: %+v", newHist.Games[0])
	}
	if newHist.Games[1].Difficulty != "expert" {
		t.Fatalf("ván 1 ánh xạ tạm sai: %+v", newHist.Games[1])
	}

	// 3. Kiểm tra điểm cao nhất cũ (2203) được giữ nguyên.
	var newStats Stats
	if err := ReadJSONInDir(dir, "stats.json", &newStats); err != nil {
		t.Fatalf("đọc stats mới lỗi: %v", err)
	}
	if newStats.ByDiff["easy"].BestScore != 2203 {
		t.Fatalf("BestScore cũ bị mất: got %d, muốn 2203", newStats.ByDiff["easy"].BestScore)
	}
	if newStats.ByDiff["extreme"].Won != 1 {
		t.Fatalf("extreme.Won = %d, muốn 1", newStats.ByDiff["extreme"].Won)
	}

	// 4. Kiểm tra thành tựu được backfill với seen=true.
	var ach AchievementStore
	if err := ReadJSONInDir(dir, achievementsFileName, &ach); err != nil {
		t.Fatalf("đọc achievements sau backfill lỗi: %v", err)
	}
	if ach.Items["perfect_1"].UnlockedAt == "" || !ach.Items["perfect_1"].Seen {
		t.Fatalf("perfect_1 chưa được backfill đúng: %+v", ach.Items["perfect_1"])
	}
	if ach.Items["lv_extreme_1"].UnlockedAt == "" || !ach.Items["lv_extreme_1"].Seen {
		t.Fatalf("lv_extreme_1 chưa được backfill đúng: %+v", ach.Items["lv_extreme_1"])
	}

	// 5. Chạy lần 2 phải là no-op (idempotent).
	migrated2, err2 := MigrateInDir(dir, now)
	if err2 != nil || migrated2 {
		t.Fatalf("lần chạy thứ 2 không idempotent: migrated=%v err=%v", migrated2, err2)
	}
}

