package storage

import (
	"testing"
	"time"
)

func TestCalculateWeeklyBrainPowerEmpty(t *testing.T) {
	loc := time.FixedZone("ICT", 7*3600)
	now := time.Date(2026, 11, 28, 18, 0, 0, 0, loc) // Saturday

	rep := CalculateWeeklyBrainPower(nil, now, -1)
	if rep.Total != 0 || rep.Accuracy != 0 || rep.Speed != 0 || rep.Intensity != 0 || rep.Endurance != 0 || rep.Burst != 0 {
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

	// Tạo 5 ván trong tuần hiện tại:
	// - 3 ván vào thứ Hai (2026-11-23), 2 ván vào thứ Ba (2026-11-24) -> activeDays = 2, maxInOneDay = 3
	// - Toàn bộ là hard (weight 2.2, ref 900s), hoàn thành 900s -> v_i = 1.0, avgWeight = 2.2
	// - 4/5 ván là perfect win -> P = 4, N = 5
	games := []GameRecord{
		{Difficulty: "hard", DurationSec: 900, IsPerfectWin: true, CompletedAt: time.Date(2026, 11, 23, 9, 0, 0, 0, loc).Format(time.RFC3339)},
		{Difficulty: "hard", DurationSec: 900, IsPerfectWin: true, CompletedAt: time.Date(2026, 11, 23, 10, 0, 0, 0, loc).Format(time.RFC3339)},
		{Difficulty: "hard", DurationSec: 900, IsPerfectWin: true, CompletedAt: time.Date(2026, 11, 23, 11, 0, 0, 0, loc).Format(time.RFC3339)},
		{Difficulty: "hard", DurationSec: 900, IsPerfectWin: true, CompletedAt: time.Date(2026, 11, 24, 9, 0, 0, 0, loc).Format(time.RFC3339)},
		{Difficulty: "hard", DurationSec: 900, IsPerfectWin: false, CompletedAt: time.Date(2026, 11, 24, 10, 0, 0, 0, loc).Format(time.RFC3339)},
		// 1 ván ngoài tuần (tuần trước) không được tính vào tuần này:
		{Difficulty: "easy", DurationSec: 100, IsPerfectWin: true, CompletedAt: time.Date(2026, 11, 18, 10, 0, 0, 0, loc).Format(time.RFC3339)},
	}

	rep := CalculateWeeklyBrainPower(games, now, 0)
	// Accuracy = 30 * (0.7*(4/5) + 0.3*(4/10)) = 30 * (0.56 + 0.12) = 20.4 -> round = 20
	// Speed = 25 * 1.0 * (0.8 + 0.2*(5/10)) = 25 * 0.9 = 22.5 -> round = 23
	// Intensity = 20 * min(1, 2.2/2.2) = 20
	// Endurance = 15 * (2/7) = 4.2857 -> round = 4
	// Burst = 10 * (3/5) = 6
	// Raw total = 20.4 + 22.5 + 20 + 4.2857 + 6 = 73.1857 -> round = 73
	if rep.GamesCompleted != 5 || rep.PerfectWins != 4 || rep.ActiveDays != 2 || rep.MaxInOneDay != 3 {
		t.Fatalf("chỉ số đầu vào sai: %+v", rep)
	}
	if rep.Accuracy != 20 || rep.Speed != 23 || rep.Intensity != 20 || rep.Endurance != 4 || rep.Burst != 6 || rep.Total != 73 {
		t.Fatalf("điểm tính sai: got %+v, muốn Acc=20 Spd=23 Int=20 End=4 Bst=6 Total=73", rep)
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

	// Thêm 2 ván thắng hôm nay (Nov 28) -> chuỗi tăng lên 3, PlayedToday=true, TodayCount=2.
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

