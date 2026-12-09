package storage

import (
	"testing"
	"time"
)

func TestAchievementEngineEvaluations(t *testing.T) {
	loc := time.FixedZone("ICT", 7*3600)
	now := time.Date(2026, 11, 29, 2, 30, 0, 0, loc) // 02:30 sáng -> night_owl!

	games := []GameRecord{
		{
			Difficulty:       "easy",
			DurationSec:      150, // <= 180s -> speed_easy_3 & speed_par
			Mistakes:         0,
			Hints:            0,
			IsPerfectWin:     true,
			CompletedAt:      time.Date(2026, 11, 27, 10, 0, 0, 0, loc).Format(time.RFC3339),
			UsedManualPencil: true,
		},
		{
			Difficulty:       "medium",
			DurationSec:      200, // <= 50% par (240s) -> speed_half
			Mistakes:         0,
			Hints:            0,
			IsPerfectWin:     true,
			CompletedAt:      time.Date(2026, 11, 28, 10, 0, 0, 0, loc).Format(time.RFC3339),
			UsedManualPencil: true,
		},
		{
			Difficulty:       "extreme",
			DurationSec:      1200,
			Mistakes:         2, // comeback!
			Hints:            0, // tech_chain!
			IsPerfectWin:     false,
			HardestTech:      "x_wing", // tech_xwing!
			CompletedAt:      now.Format(time.RFC3339),
			StartedAt:        now.Add(-8 * 24 * time.Hour).Format(time.RFC3339),
			Resumed:          true, // resume_old!
			UsedManualPencil: true,
			NotesCorrect:     true, // note_clean!
		},
	}

	store := NewAchievementStore()
	ev := &GameEvent{
		Record:           games[2],
		NewBestTime:      true,
		PriorWinsAtLevel: 3, // speed_pb!
	}
	unlocked := EvaluateAchievementsInStore(&store, games, ev, now, false)

	got := make(map[string]bool)
	for _, a := range unlocked {
		got[a.ID] = true
	}

	wantIDs := []string{
		"streak_3",
		"speed_par",
		"speed_half",
		"speed_easy_3",
		"speed_pb",
		"perfect_1",
		"lv_extreme_1",
		"note_clean",
		"tech_xwing",
		"tech_chain",
		"night_owl",
		"comeback",
		"resume_old",
	}
	for _, id := range wantIDs {
		if !got[id] {
			t.Errorf("mong muốn mở khóa thành tựu %q nhưng chưa mở", id)
		}
	}

	// Đánh giá lần 2 không được mở trùng!
	unlockedAgain := EvaluateAchievementsInStore(&store, games, ev, now, false)
	if len(unlockedAgain) != 0 {
		t.Fatalf("mở trùng thành tựu: %+v", unlockedAgain)
	}

	// Kiểm tra backfill không trả về toast và đánh dấu seen=true.
	store2 := NewAchievementStore()
	backfilled := EvaluateAchievementsInStore(&store2, games, nil, now, true)
	if len(backfilled) != 0 {
		t.Fatalf("backfill không được trả toast, nhận %d", len(backfilled))
	}
	if !store2.Items["streak_3"].Seen || store2.Items["streak_3"].UnlockedAt == "" {
		t.Fatalf("backfill không lưu trạng thái seen=true cho streak_3: %+v", store2.Items["streak_3"])
	}

	// Kiểm tra thành tựu bí mật chưa mở bị che bằng "???".
	views := BuildAchievementViews(store)
	for _, v := range views {
		if v.ID == "early_bird" {
			if v.Unlocked || v.Name != "???" {
				t.Fatalf("thành tựu bí mật chưa mở phải hiện '???', nhận %+v", v)
			}
		}
	}
}

