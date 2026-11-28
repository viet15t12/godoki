package storage

import (
	"math"
	"sort"
	"time"
)

const historyFileName = "history.json"

// GameRecord lưu thông tin một ván thắng để tính chuỗi ngày và Năng lực trí não theo tuần.
type GameRecord struct {
	Difficulty   string `json:"difficulty"`
	DurationSec  int    `json:"durationSec"`
	Score        int    `json:"score"`
	Mistakes     int    `json:"mistakes"`
	IsPerfectWin bool   `json:"isPerfectWin"`
	CompletedAt  string `json:"completedAt"` // RFC3339
}

// History lưu danh sách lịch sử ván đã hoàn thành.
type History struct {
	Version int          `json:"version"`
	Games   []GameRecord `json:"games"`
}

// NewHistory khởi tạo lịch sử rỗng.
func NewHistory() History {
	return History{
		Version: CurrentVersion,
		Games:   []GameRecord{},
	}
}

// LoadHistory đọc lịch sử ván thắng hoặc trả về rỗng nếu chưa có/hỏng.
func LoadHistory() History {
	h := NewHistory()
	if err := ReadJSON(historyFileName, &h); err != nil || h.Version != CurrentVersion {
		return NewHistory()
	}
	if h.Games == nil {
		h.Games = []GameRecord{}
	}
	return h
}

// SaveHistory lưu lịch sử xuống đĩa.
func SaveHistory(h History) error {
	h.Version = CurrentVersion
	if h.Games == nil {
		h.Games = []GameRecord{}
	}
	return WriteJSON(historyFileName, h)
}

// AppendGameRecord thêm một bản ghi ván thắng vào lịch sử.
func AppendGameRecord(rec GameRecord) error {
	h := LoadHistory()
	h.Games = append(h.Games, rec)
	return SaveHistory(h)
}

// ResetHistory xoá toàn bộ lịch sử ván chơi.
func ResetHistory() error {
	return Remove(historyFileName)
}

// BrainPowerReport là báo cáo điểm Năng lực trí não cho một tuần (tối đa 100 điểm).
type BrainPowerReport struct {
	WeekStart      string `json:"weekStart"`      // MM.DD
	WeekEnd        string `json:"weekEnd"`        // MM.DD
	DateRange      string `json:"dateRange"`      // MM.DD-MM.DD
	NextUpdateDate string `json:"nextUpdateDate"` // MM/DD/YYYY (thứ Hai kế tiếp)
	GamesCompleted int    `json:"gamesCompleted"`
	PerfectWins    int    `json:"perfectWins"`
	ActiveDays     int    `json:"activeDays"`
	MaxInOneDay    int    `json:"maxInOneDay"`
	Total          int    `json:"total"`     // 0..100
	Accuracy       int    `json:"accuracy"`  // 0..30
	Speed          int    `json:"speed"`     // 0..25
	Intensity      int    `json:"intensity"` // 0..20
	Endurance      int    `json:"endurance"` // 0..15
	Burst          int    `json:"burst"`     // 0..10
}

// DayActivity mô tả trạng thái hoàn thành câu đố của một ngày trong tuần hiện tại.
type DayActivity struct {
	Label   string `json:"label"`   // T2..CN
	Date    string `json:"date"`    // YYYY-MM-DD
	Count   int    `json:"count"`   // số ván thắng trong ngày
	Active  bool   `json:"active"`  // count > 0
	IsToday bool   `json:"isToday"` // có phải hôm nay không
}

// StreakSummary mô tả hệ thống chuỗi ngày chơi liên tiếp.
type StreakSummary struct {
	CurrentStreak int           `json:"currentStreak"`
	BestStreak    int           `json:"bestStreak"`
	PlayedToday   bool          `json:"playedToday"`
	TodayCount    int           `json:"todayCount"`
	WeekDays      []DayActivity `json:"weekDays"`
}

// DashboardData gom toàn bộ dữ liệu cho Dashboard quản lý chính.
type DashboardData struct {
	HasSavedGame bool             `json:"hasSavedGame"`
	Streak       StreakSummary    `json:"streak"`
	CurrentWeek  BrainPowerReport `json:"currentWeek"`
	LastWeek     BrainPowerReport `json:"lastWeek"`
	TotalPlayed  int              `json:"totalPlayed"`
	TotalWon     int              `json:"totalWon"`
	TotalPerfect int              `json:"totalPerfect"`
	BestScore    int              `json:"bestScore"`
	Stats        Stats            `json:"stats"`
}

func refTimeByDifficulty(diff string) float64 {
	switch diff {
	case "easy":
		return 300
	case "medium":
		return 600
	case "hard":
		return 900
	case "expert":
		return 1500
	default:
		return 600
	}
}

func difficultyWeight(diff string) float64 {
	switch diff {
	case "easy":
		return 1.0
	case "medium":
		return 1.5
	case "hard":
		return 2.2
	case "expert":
		return 3.0
	default:
		return 1.0
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// startOfISOWeek trả về 00:00:00 ngày thứ Hai của tuần chứa t (theo múi giờ của t).
func startOfISOWeek(t time.Time) time.Time {
	wd := int(t.Weekday())
	// Sunday = 0 -> lùi 6 ngày; Monday = 1 -> lùi 0 ngày; ...
	daysFromMonday := (wd + 6) % 7
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location()).AddDate(0, 0, -daysFromMonday)
}

// CalculateWeeklyBrainPower tính điểm Năng lực trí não theo đúng công thức 5 hạng mục (tối đa 100 điểm).
// weekOffset = 0 là tuần hiện tại; weekOffset = -1 là tuần trước.
func CalculateWeeklyBrainPower(games []GameRecord, now time.Time, weekOffset int) BrainPowerReport {
	loc := now.Location()
	thisMonday := startOfISOWeek(now)
	weekStart := thisMonday.AddDate(0, 0, weekOffset*7)
	weekEnd := weekStart.AddDate(0, 0, 6)
	weekEndExclusive := weekStart.AddDate(0, 0, 7)
	nextMonday := thisMonday.AddDate(0, 0, 7)

	report := BrainPowerReport{
		WeekStart:      weekStart.Format("01.02"),
		WeekEnd:        weekEnd.Format("01.02"),
		DateRange:      weekStart.Format("01.02") + "-" + weekEnd.Format("01.02"),
		NextUpdateDate: nextMonday.Format("01/02/2006"),
	}

	var inWeek []GameRecord
	dayCounts := make(map[string]int)
	for _, g := range games {
		ts, err := time.Parse(time.RFC3339, g.CompletedAt)
		if err != nil {
			continue
		}
		localTS := ts.In(loc)
		if !localTS.Before(weekStart) && localTS.Before(weekEndExclusive) {
			inWeek = append(inWeek, g)
			dayKey := localTS.Format("2006-01-02")
			dayCounts[dayKey]++
		}
	}

	n := len(inWeek)
	if n == 0 {
		return report
	}

	perfect := 0
	sumSpeed := 0.0
	sumWeight := 0.0
	for _, g := range inWeek {
		if g.IsPerfectWin {
			perfect++
		}
		dur := g.DurationSec
		if dur < 1 {
			dur = 1
		}
		ref := refTimeByDifficulty(g.Difficulty)
		sumSpeed += clamp01(ref / float64(dur))
		sumWeight += difficultyWeight(g.Difficulty)
	}

	activeDays := len(dayCounts)
	maxInOneDay := 0
	for _, c := range dayCounts {
		if c > maxInOneDay {
			maxInOneDay = c
		}
	}

	nf := float64(n)
	pf := float64(perfect)

	// 1. Độ chính xác (tối đa 30)
	perfRatio := pf / nf
	perfVol := math.Min(1.0, pf/10.0)
	accuracy := 30.0 * (0.7*perfRatio + 0.3*perfVol)

	// 2. Tốc độ (tối đa 25)
	avgSpeed := sumSpeed / nf
	speedVol := math.Min(1.0, nf/10.0)
	speed := 25.0 * avgSpeed * (0.8 + 0.2*speedVol)

	// 3. Cường độ (tối đa 20)
	avgWeight := sumWeight / nf
	intensity := 20.0 * math.Min(1.0, avgWeight/2.2)

	// 4. Sức bền (tối đa 15)
	endurance := 15.0 * math.Min(1.0, float64(activeDays)/7.0)

	// 5. Bùng nổ (tối đa 10)
	burst := 10.0 * math.Min(1.0, float64(maxInOneDay)/5.0)

	rawTotal := accuracy + speed + intensity + endurance + burst

	report.GamesCompleted = n
	report.PerfectWins = perfect
	report.ActiveDays = activeDays
	report.MaxInOneDay = maxInOneDay
	report.Total = int(math.Round(rawTotal))
	report.Accuracy = int(math.Round(accuracy))
	report.Speed = int(math.Round(speed))
	report.Intensity = int(math.Round(intensity))
	report.Endurance = int(math.Round(endurance))
	report.Burst = int(math.Round(burst))
	return report
}

// CalculateStreak tính chuỗi ngày chơi liên tiếp, kỷ lục chuỗi và lịch hoạt động 7 ngày tuần hiện tại.
func CalculateStreak(games []GameRecord, now time.Time) StreakSummary {
	loc := now.Location()
	dayCounts := make(map[string]int)
	for _, g := range games {
		ts, err := time.Parse(time.RFC3339, g.CompletedAt)
		if err != nil {
			continue
		}
		dayKey := ts.In(loc).Format("2006-01-02")
		dayCounts[dayKey]++
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	todayKey := today.Format("2006-01-02")
	todayCount := dayCounts[todayKey]
	playedToday := todayCount > 0

	// Chuỗi hiện tại: tính từ hôm nay nếu hôm nay đã chơi, ngược lại tính từ hôm qua
	// để người chơi không bị mất chuỗi trước khi hoàn thành ván trong ngày.
	cursor := today
	if !playedToday {
		cursor = today.AddDate(0, 0, -1)
	}
	currentStreak := 0
	for dayCounts[cursor.Format("2006-01-02")] > 0 {
		currentStreak++
		cursor = cursor.AddDate(0, 0, -1)
	}

	// Kỷ lục chuỗi dài nhất từ trước tới nay.
	bestStreak := 0
	if len(dayCounts) > 0 {
		dates := make([]time.Time, 0, len(dayCounts))
		for k := range dayCounts {
			if dt, err := time.ParseInLocation("2006-01-02", k, loc); err == nil {
				dates = append(dates, dt)
			}
		}
		sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })
		run := 0
		for i, dt := range dates {
			if i == 0 || dt.Equal(dates[i-1].AddDate(0, 0, 1)) {
				run++
			} else {
				run = 1
			}
			if run > bestStreak {
				bestStreak = run
			}
		}
	}

	// Lịch 7 ngày trong tuần hiện tại (T2 -> CN).
	labels := []string{"T2", "T3", "T4", "T5", "T6", "T7", "CN"}
	monday := startOfISOWeek(now)
	weekDays := make([]DayActivity, 7)
	for i := 0; i < 7; i++ {
		d := monday.AddDate(0, 0, i)
		key := d.Format("2006-01-02")
		cnt := dayCounts[key]
		weekDays[i] = DayActivity{
			Label:   labels[i],
			Date:    key,
			Count:   cnt,
			Active:  cnt > 0,
			IsToday: key == todayKey,
		}
	}

	return StreakSummary{
		CurrentStreak: currentStreak,
		BestStreak:    bestStreak,
		PlayedToday:   playedToday,
		TodayCount:    todayCount,
		WeekDays:      weekDays,
	}
}

// BuildDashboard tổng hợp dữ liệu cho Dashboard quản lý chính.
func BuildDashboard(hasSaved bool, now time.Time) DashboardData {
	st := LoadStats()
	h := LoadHistory()

	totalPlayed := 0
	totalWon := 0
	bestScore := 0
	for _, ds := range st.ByDiff {
		totalPlayed += ds.Played
		totalWon += ds.Won
		if ds.BestScore > bestScore {
			bestScore = ds.BestScore
		}
	}
	totalPerfect := 0
	for _, g := range h.Games {
		if g.IsPerfectWin {
			totalPerfect++
		}
	}

	return DashboardData{
		HasSavedGame: hasSaved,
		Streak:       CalculateStreak(h.Games, now),
		CurrentWeek:  CalculateWeeklyBrainPower(h.Games, now, 0),
		LastWeek:     CalculateWeeklyBrainPower(h.Games, now, -1),
		TotalPlayed:  totalPlayed,
		TotalWon:     totalWon,
		TotalPerfect: totalPerfect,
		BestScore:    bestScore,
		Stats:        st,
	}
}

