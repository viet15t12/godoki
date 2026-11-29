package storage

import (
	"math"
	"sort"
	"time"
)

const historyFileName = "history.json"

// GameRecord lưu thông tin một ván thắng để tính chuỗi ngày, Năng lực trí não và Thành tựu.
type GameRecord struct {
	Difficulty       string `json:"difficulty"`
	DurationSec      int    `json:"durationSec"`
	Score            int    `json:"score"`
	Mistakes         int    `json:"mistakes"`
	Hints            int    `json:"hints,omitempty"`
	IsPerfectWin     bool   `json:"isPerfectWin"`
	CompletedAt      string `json:"completedAt"` // RFC3339
	StartedAt        string `json:"startedAt,omitempty"`
	Puzzle           string `json:"puzzle,omitempty"`
	DifficultyScore  int    `json:"difficultyScore,omitempty"`
	HardestTech      string `json:"hardestTech,omitempty"`
	GeneratorVer     int    `json:"generatorVer,omitempty"`
	UsedManualPencil bool   `json:"usedManualPencil,omitempty"`
	UsedQuickPencil  bool   `json:"usedQuickPencil,omitempty"`
	NotesCorrect     bool   `json:"notesCorrect,omitempty"`
	Resumed          bool   `json:"resumed,omitempty"`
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

// BrainPowerReport là báo cáo điểm Năng lực trí não cho một tuần lịch T2..CN (mục 6.7).
type BrainPowerReport struct {
	WeekStart      string `json:"weekStart"`      // MM.DD
	WeekEnd        string `json:"weekEnd"`        // MM.DD
	DateRange      string `json:"dateRange"`      // MM.DD-MM.DD
	NextUpdateDate string `json:"nextUpdateDate"` // MM/DD/YYYY (thứ Hai kế tiếp)
	GamesCompleted int    `json:"gamesCompleted"`
	PerfectWins    int    `json:"perfectWins"`
	ActiveDays     int    `json:"activeDays"`
	MaxInOneDay    int    `json:"maxInOneDay"`
	Total          int    `json:"total"`       // 0..100
	Consistency    int    `json:"consistency"` // Đều đặn 0..30
	Accuracy       int    `json:"accuracy"`    // Chính xác 0..25
	Speed          int    `json:"speed"`       // Tốc độ 0..25
	Difficulty     int    `json:"difficulty"`  // Độ khó 0..20
}

// DayActivity mô tả trạng thái hoàn thành câu đố của một ngày trong tuần hiện tại.
type DayActivity struct {
	Label   string `json:"label"`   // T2..CN
	Date    string `json:"date"`    // YYYY-MM-DD
	Count   int    `json:"count"`   // số ván thắng trong ngày
	Active  bool   `json:"active"`  // count > 0
	Frozen  bool   `json:"frozen"`  // ngày được giữ bằng thẻ bảo vệ chuỗi
	IsToday bool   `json:"isToday"` // có phải hôm nay không
}

// StreakSummary mô tả hệ thống chuỗi ngày chơi liên tiếp kèm thẻ bảo vệ (mục 6.6).
type StreakSummary struct {
	CurrentStreak int           `json:"currentStreak"`
	BestStreak    int           `json:"bestStreak"`
	Freezes       int           `json:"freezes"`
	PlayedToday   bool          `json:"playedToday"`
	TodayCount    int           `json:"todayCount"`
	WeekDays      []DayActivity `json:"weekDays"`
}

// LevelStatSummary tóm tắt số ván thắng và kỷ lục của từng cấp độ cho thẻ trên Dashboard.
type LevelStatSummary struct {
	GamesWon    int `json:"gamesWon"`
	BestTimeSec int `json:"bestTimeSec"`
	BestScore   int `json:"bestScore"`
}

// DashboardData gom toàn bộ dữ liệu cho Dashboard quản lý chính.
type DashboardData struct {
	HasSavedGame         bool                        `json:"hasSavedGame"`
	LastDifficulty       string                      `json:"lastDifficulty"`
	Streak               StreakSummary               `json:"streak"`
	CurrentWeek          BrainPowerReport            `json:"currentWeek"`
	LastWeek             BrainPowerReport            `json:"lastWeek"`
	TotalPlayed          int                         `json:"totalPlayed"`
	TotalWon             int                         `json:"totalWon"`
	TotalPerfect         int                         `json:"totalPerfect"`
	BestScore            int                         `json:"bestScore"`
	LevelStats           map[string]LevelStatSummary `json:"levelStats"`
	Stats                Stats                       `json:"stats"`
	AchievementsUnlocked int                         `json:"achievementsUnlocked"`
	AchievementsTotal    int                         `json:"achievementsTotal"`
	RecentAchievements   []AchievementView           `json:"recentAchievements,omitempty"`
	NextAchievement      *AchievementView            `json:"nextAchievement,omitempty"`
}

// AchievementView là khung dữ liệu tóm tắt thành tựu (dùng chung cho Dashboard và trang Thành tựu).
type AchievementView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Tag         string `json:"tag"`
	Tier        string `json:"tier"`
	Hidden      bool   `json:"hidden"`
	Progress    int    `json:"progress"`
	Target      int    `json:"target"`
	Unlocked    bool   `json:"unlocked"`
	UnlockedAt  string `json:"unlockedAt,omitempty"`
}

// parTimeByDifficulty trả về thời gian chuẩn T_par (giây) theo bảng mục 6.5.
func parTimeByDifficulty(diff string) float64 {
	switch diff {
	case "easy":
		return 300
	case "medium":
		return 480
	case "hard":
		return 780
	case "expert":
		return 1200
	case "master":
		return 1800
	case "extreme":
		return 2700
	default:
		return 480
	}
}

// baseScoreByDifficulty trả về điểm cơ sở B theo bảng mục 6.5 (dùng làm trọng số độ khó).
func baseScoreByDifficulty(diff string) float64 {
	switch diff {
	case "easy":
		return 200
	case "medium":
		return 400
	case "hard":
		return 700
	case "expert":
		return 1100
	case "master":
		return 1600
	case "extreme":
		return 2300
	default:
		return 400
	}
}

// levelIndexByDifficulty trả về chỉ số 1..6 (Easy=1 .. Extreme=6).
func levelIndexByDifficulty(diff string) float64 {
	switch diff {
	case "easy":
		return 1
	case "medium":
		return 2
	case "hard":
		return 3
	case "expert":
		return 4
	case "master":
		return 5
	case "extreme":
		return 6
	default:
		return 1
	}
}

func clampRange(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clamp01(v float64) float64 {
	return clampRange(v, 0, 1)
}

// startOfISOWeek trả về 00:00:00 ngày thứ Hai của tuần chứa t (theo múi giờ của t).
func startOfISOWeek(t time.Time) time.Time {
	wd := int(t.Weekday())
	daysFromMonday := (wd + 6) % 7
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location()).AddDate(0, 0, -daysFromMonday)
}

// CalculateWeeklyBrainPower tính điểm Năng lực trí não /100 theo công thức 4 thành phần (mục 6.7):
//
//	D (Đều đặn, 30):  activeDays / 7
//	A (Chính xác, 25): 1 - clamp((mistakes + hints) / (n * 3), 0, 1)
//	S (Tốc độ, 25):    avg(clamp(T_par / T, 0, 1.5) / 1.5)
//	H (Độ khó, 20):    B-weighted avg((levelIdx - 1) / 5)
//	total = round(100 * (0.30*D + 0.25*A + 0.25*S + 0.20*H))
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
	totalErrors := 0
	sumSpeed := 0.0
	sumWeightedDiff := 0.0
	sumWeights := 0.0
	for _, g := range inWeek {
		if g.IsPerfectWin {
			perfect++
		}
		totalErrors += g.Mistakes + g.Hints
		dur := g.DurationSec
		if dur < 1 {
			dur = 1
		}
		par := parTimeByDifficulty(g.Difficulty)
		sumSpeed += clampRange(par/float64(dur), 0, 1.5) / 1.5

		b := baseScoreByDifficulty(g.Difficulty)
		hNorm := (levelIndexByDifficulty(g.Difficulty) - 1.0) / 5.0
		sumWeightedDiff += b * hNorm
		sumWeights += b
	}

	activeDays := len(dayCounts)
	maxInOneDay := 0
	for _, c := range dayCounts {
		if c > maxInOneDay {
			maxInOneDay = c
		}
	}

	nf := float64(n)
	dComp := clamp01(float64(activeDays) / 7.0)
	aComp := 1.0 - clamp01(float64(totalErrors)/(nf*3.0))
	sComp := clamp01(sumSpeed / nf)
	hComp := 0.0
	if sumWeights > 0 {
		hComp = clamp01(sumWeightedDiff / sumWeights)
	}

	total := int(math.Round(100.0 * (0.30*dComp + 0.25*aComp + 0.25*sComp + 0.20*hComp)))

	report.GamesCompleted = n
	report.PerfectWins = perfect
	report.ActiveDays = activeDays
	report.MaxInOneDay = maxInOneDay
	report.Total = total
	report.Consistency = int(math.Round(30.0 * dComp))
	report.Accuracy = int(math.Round(25.0 * aComp))
	report.Speed = int(math.Round(25.0 * sComp))
	report.Difficulty = int(math.Round(20.0 * hComp))
	return report
}

// daysBetweenYYYYMMDD tính số ngày lịch từ a đến b (dùng YYYY-MM-DD, tránh sai lệch DST/múi giờ).
func daysBetweenYYYYMMDD(a, b string) (int, bool) {
	ta, errA := time.Parse("2006-01-02", a)
	tb, errB := time.Parse("2006-01-02", b)
	if errA != nil || errB != nil {
		return 0, false
	}
	return int(tb.Sub(ta).Hours() / 24), true
}

// UpdateStreak cập nhật chuỗi và thẻ bảo vệ khi thắng ván vào ngày today (mục 6.6).
// Bảo vệ chống đổi giờ hệ thống lùi về quá khứ (gap <= 0 giữ nguyên).
func UpdateStreak(today, lastWinDate string, streak, freezes int) (newStreak, newFreezes int, frozenDate string) {
	if lastWinDate == "" {
		return 1, freezes, ""
	}
	gap, ok := daysBetweenYYYYMMDD(lastWinDate, today)
	if !ok || gap <= 0 {
		return streak, freezes, ""
	}
	switch {
	case gap == 1:
		streak++
	case gap == 2 && freezes > 0:
		freezes--
		streak++
		if t, err := time.Parse("2006-01-02", lastWinDate); err == nil {
			frozenDate = t.AddDate(0, 0, 1).Format("2006-01-02")
		}
	default:
		streak = 1
	}
	if streak > 0 && streak%7 == 0 && freezes < 2 {
		freezes++
	}
	return streak, freezes, frozenDate
}

// CalculateStreak tính chuỗi ngày chơi liên tiếp, thẻ bảo vệ (freeze), kỷ lục chuỗi và lịch 7 ngày tuần hiện tại.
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

	// Sắp xếp toàn bộ ngày có ván thắng để mô phỏng chuỗi + thẻ bảo vệ chính xác.
	sortedDates := make([]string, 0, len(dayCounts))
	for k := range dayCounts {
		if k <= todayKey {
			sortedDates = append(sortedDates, k)
		}
	}
	sort.Strings(sortedDates)

	streak := 0
	bestStreak := 0
	freezes := 0
	lastWinDate := ""
	frozenDays := make(map[string]bool)

	for _, d := range sortedDates {
		var frozen string
		streak, freezes, frozen = UpdateStreak(d, lastWinDate, streak, freezes)
		if frozen != "" {
			frozenDays[frozen] = true
		}
		lastWinDate = d
		if streak > bestStreak {
			bestStreak = streak
		}
	}

	// Kiểm tra chuỗi hiện tại còn sống tới hôm nay không:
	// - Nếu thắng hôm nay (gap == 0) hoặc hôm qua (gap == 1): giữ nguyên streak.
	// - Nếu bỏ lỡ đúng hôm qua (gap == 2) và còn freeze: chuỗi vẫn đang được giữ (sẽ tiêu khi thắng hôm nay).
	// - Ngược lại: chuỗi hiện tại = 0.
	currentStreak := 0
	if lastWinDate != "" {
		gap, ok := daysBetweenYYYYMMDD(lastWinDate, todayKey)
		if ok {
			if gap == 0 || gap == 1 || (gap == 2 && freezes > 0) {
				currentStreak = streak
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
			Frozen:  frozenDays[key],
			IsToday: key == todayKey,
		}
	}

	return StreakSummary{
		CurrentStreak: currentStreak,
		BestStreak:    bestStreak,
		Freezes:       freezes,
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
	levelStats := make(map[string]LevelStatSummary, 6)
	for diff, ds := range st.ByDiff {
		totalPlayed += ds.Played
		totalWon += ds.Won
		if ds.BestScore > bestScore {
			bestScore = ds.BestScore
		}
		levelStats[diff] = LevelStatSummary{
			GamesWon:    ds.Won,
			BestTimeSec: ds.BestTime,
			BestScore:   ds.BestScore,
		}
	}
	totalPerfect := 0
	lastDiff := "medium"
	for _, g := range h.Games {
		if g.IsPerfectWin {
			totalPerfect++
		}
		if g.Difficulty != "" {
			lastDiff = g.Difficulty
		}
	}

	achStore := LoadAchievements()
	achUnlocked, achTotal, recentAch, nextAch := summarizeAchievementsForDashboard(achStore)

	return DashboardData{
		HasSavedGame:         hasSaved,
		LastDifficulty:       lastDiff,
		Streak:               CalculateStreak(h.Games, now),
		CurrentWeek:          CalculateWeeklyBrainPower(h.Games, now, 0),
		LastWeek:             CalculateWeeklyBrainPower(h.Games, now, -1),
		TotalPlayed:          totalPlayed,
		TotalWon:             totalWon,
		TotalPerfect:         totalPerfect,
		BestScore:            bestScore,
		LevelStats:           levelStats,
		Stats:                st,
		AchievementsUnlocked: achUnlocked,
		AchievementsTotal:    achTotal,
		RecentAchievements:   recentAch,
		NextAchievement:      nextAch,
	}
}
