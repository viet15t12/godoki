package storage

import (
	"testing"
	"time"
)

func TestCalculateWeeklyBrainPowerEmpty(t *testing.T) {
	loc := time.FixedZone("ICT", 7*3600)
	now := time.Date(2026, 11, 28, 18, 0, 0, 0, loc) // Saturday

	rep := CalculateWeeklyBrainPower(nil, now, -1)
	if rep.Total != 0 || rep.Consistency != 0 || rep.Accuracy != 0 || rep.Speed != 0 || rep.Difficulty != 0 {
		t.Fatalf("mong muốn toàn bộ điểm = 0 khi chưa có ván, nhận %+v", rep)
	}
	if rep.DateRange != "11.16-11.22" {
		t.Fatalf("DateRange = %q, muốn 11.16-11.22", rep.DateRange)
	}
	if rep.NextUpdateDate != "11/30/2026" {
		t.Fatalf("NextUpdateDate = %q, muốn 11/30/2026", rep.NextUpdateDate)
	}
}

func TestCalculateWeeklyBrainPowerFormulas(t *testing.T) {
	loc := time.FixedZone("ICT", 7*3600)
	now := time.Date(2026, 11, 28, 18, 0, 0, 0, loc) // Week: 2026-11-23 (Mon) .. 2026-11-29 (Sun)

	// 2 ván thắng trong tuần: T2 và T3 -> activeDays = 2 -> D = 2/7
	// Cả 2 đều Hard (par=780s, idx=3 -> H = (3-1)/5 = 0.4), thời gian 780s -> S = (1.0)/1.5 = 2/3
	// Tổng lỗi + gợi ý = 0 -> A = 1.0
	games := []GameRecord{
		{Difficulty: "hard", DurationSec: 780, Mistakes: 0, Hints: 0, IsPerfectWin: true, CompletedAt: time.Date(2026, 11, 23, 9, 0, 0, 0, loc).Format(time.RFC3339)},
		{Difficulty: "hard", DurationSec: 780, Mistakes: 0, Hints: 0, IsPerfectWin: true, CompletedAt: time.Date(2026, 11, 24, 9, 0, 0, 0, loc).Format(time.RFC3339)},
		// 1 ván tuần trước không được tính:
		{Difficulty: "easy", DurationSec: 100, IsPerfectWin: true, CompletedAt: time.Date(2026, 11, 18, 10, 0, 0, 0, loc).Format(time.RFC3339)},
	}

	rep := CalculateWeeklyBrainPower(games, now, 0)
	// D = 2/7 -> 30*D = 8.571 -> 9
	// A = 1.0 -> 25*A = 25
	// S = 1/1.5 = 0.6667 -> 25*S = 16.667 -> 17
	// H = 0.4 -> 20*H = 8
	// Total = round(8.5714 + 25 + 16.6667 + 8) = round(58.238) = 58
	if rep.GamesCompleted != 2 || rep.ActiveDays != 2 {
		t.Fatalf("chỉ số đầu vào sai: %+v", rep)
	}
	if rep.Consistency != 9 || rep.Accuracy != 25 || rep.Speed != 17 || rep.Difficulty != 8 || rep.Total != 58 {
		t.Fatalf("điểm tính sai: got %+v, muốn Con=9 Acc=25 Spd=17 Diff=8 Total=58", rep)
	}
}

func TestUpdateStreakAndFreezes(t *testing.T) {
	// Xây chuỗi 7 ngày liên tiếp -> nhận 1 thẻ bảo vệ.
	streak, freezes := 0, 0
	last := ""
	dates := []string{"2026-11-01", "2026-11-02", "2026-11-03", "2026-11-04", "2026-11-05", "2026-11-06", "2026-11-07"}
	for _, d := range dates {
		streak, freezes, _ = UpdateStreak(d, last, streak, freezes)
		last = d
	}
	if streak != 7 || freezes != 1 {
		t.Fatalf("sau 7 ngày: streak=%d freezes=%d, muốn 7 và 1", streak, freezes)
	}

	// Đổi giờ lùi về quá khứ -> không đổi streak/freezes.
	sBack, fBack, _ := UpdateStreak("2026-11-05", last, streak, freezes)
	if sBack != 7 || fBack != 1 {
		t.Fatalf("lùi ngày làm thay đổi streak: %d, %d", sBack, fBack)
	}

	// Bỏ lỡ ngày 08, thắng ngày 09 -> tự tiêu 1 thẻ bảo vệ và giữ chuỗi lên 8!
	streak, freezes, frozen := UpdateStreak("2026-11-09", last, streak, freezes)
	if streak != 8 || freezes != 0 || frozen != "2026-11-08" {
		t.Fatalf("dùng freeze sai: streak=%d freezes=%d frozen=%q", streak, freezes, frozen)
	}

	// Bỏ lỡ ngày 10, thắng ngày 11 khi hết freeze -> mất chuỗi về 1.
	streak, freezes, frozen = UpdateStreak("2026-11-11", "2026-11-09", streak, freezes)
	if streak != 1 || freezes != 0 || frozen != "" {
		t.Fatalf("hết freeze phải reset về 1: streak=%d freezes=%d frozen=%q", streak, freezes, frozen)
	}
}

func TestCalculateStreak(t *testing.T) {
	loc := time.FixedZone("ICT", 7*3600)
	now := time.Date(2026, 11, 28, 18, 0, 0, 0, loc) // Saturday

	games := []GameRecord{
		// Chuỗi cũ dài 4 ngày: Nov 10, 11, 12, 13
		{CompletedAt: time.Date(2026, 11, 10, 12, 0, 0, 0, loc).Format(time.RFC3339)},
		{CompletedAt: time.Date(2026, 11, 11, 12, 0, 0, 0, loc).Format(time.RFC3339)},
		{CompletedAt: time.Date(2026, 11, 12, 12, 0, 0, 0, loc).Format(time.RFC3339)},
		{CompletedAt: time.Date(2026, 11, 13, 12, 0, 0, 0, loc).Format(time.RFC3339)},
		// Chuỗi hiện tại 2 ngày (hôm kia + hôm qua, hôm nay chưa chơi): Nov 26, 27
		{CompletedAt: time.Date(2026, 11, 26, 15, 0, 0, 0, loc).Format(time.RFC3339)},
		{CompletedAt: time.Date(2026, 11, 27, 15, 0, 0, 0, loc).Format(time.RFC3339)},
	}

	s := CalculateStreak(games, now)
	if s.CurrentStreak != 2 || s.BestStreak != 4 || s.PlayedToday || s.TodayCount != 0 {
		t.Fatalf("streak trước khi chơi hôm nay sai: %+v", s)
	}

	games = append(games,
		GameRecord{CompletedAt: time.Date(2026, 11, 28, 9, 0, 0, 0, loc).Format(time.RFC3339)},
		GameRecord{CompletedAt: time.Date(2026, 11, 28, 11, 0, 0, 0, loc).Format(time.RFC3339)},
	)
	s2 := CalculateStreak(games, now)
	if s2.CurrentStreak != 3 || s2.BestStreak != 4 || !s2.PlayedToday || s2.TodayCount != 2 {
		t.Fatalf("streak sau khi chơi hôm nay sai: %+v", s2)
	}
	if len(s2.WeekDays) != 7 || !s2.WeekDays[5].IsToday || s2.WeekDays[5].Count != 2 {
		t.Fatalf("WeekDays sai: %+v", s2.WeekDays)
	}
}
