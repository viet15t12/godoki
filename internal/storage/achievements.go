package storage

import (
	"sort"
	"time"
)

const achievementsFileName = "achievements.json"

// AchievementDef là định nghĩa tĩnh của một thành tựu (mục 5.3 & 6.8).
type AchievementDef struct {
	ID          string
	Name        string
	Description string
	Tag         string // streak|speed|accuracy|level|skill|volume|brain|secret
	Tier        string // bronze|silver|gold|platinum
	Hidden      bool
	Target      int
}

// AchievementState lưu tiến độ và thời điểm mở của từng thành tựu.
type AchievementState struct {
	Progress   int    `json:"progress"`
	UnlockedAt string `json:"unlockedAt,omitempty"`
	Seen       bool   `json:"seen"`
}

// AchievementStore là cấu trúc lưu trong achievements.json.
type AchievementStore struct {
	Version int                         `json:"version"`
	Items   map[string]AchievementState `json:"items"`
}

// GameEvent chứa ngữ cảnh bổ sung của ván vừa thắng cho engine thành tựu.
type GameEvent struct {
	Record           GameRecord
	NewBestTime      bool
	PriorWinsAtLevel int
}

// AchievementCatalog chứa toàn bộ 41 thành tựu theo mục 5.3.
var AchievementCatalog = []AchievementDef{
	// #streak
	{ID: "streak_3", Name: "Ba ngày liền", Description: "Đạt chuỗi 3 ngày thắng liên tiếp", Tag: "streak", Tier: "bronze", Target: 3},
	{ID: "streak_7", Name: "Cả tuần", Description: "Đạt chuỗi 7 ngày thắng liên tiếp", Tag: "streak", Tier: "silver", Target: 7},
	{ID: "streak_30", Name: "Bền bỉ", Description: "Đạt chuỗi 30 ngày thắng liên tiếp", Tag: "streak", Tier: "gold", Target: 30},
	{ID: "streak_100", Name: "Trăm ngày", Description: "Đạt chuỗi 100 ngày thắng liên tiếp", Tag: "streak", Tier: "platinum", Target: 100},
	{ID: "streak_week_full", Name: "Tuần trọn vẹn", Description: "Thắng đủ cả 7 ngày T2 đến CN trong cùng một tuần lịch", Tag: "streak", Tier: "silver", Target: 7},

	// #speed
	{ID: "speed_par", Name: "Đúng nhịp", Description: "Thắng ván với thời gian ≤ thời gian chuẩn (par) của cấp độ", Tag: "speed", Tier: "bronze", Target: 1},
	{ID: "speed_half", Name: "Tia chớp", Description: "Thắng cấp Trung bình trở lên với thời gian ≤ 50% par", Tag: "speed", Tier: "gold", Target: 1},
	{ID: "speed_easy_3", Name: "Ba phút", Description: "Thắng cấp Dễ trong ≤ 3 phút", Tag: "speed", Tier: "bronze", Target: 1},
	{ID: "speed_hard_10", Name: "Mười phút", Description: "Thắng cấp Khó trong ≤ 10 phút", Tag: "speed", Tier: "silver", Target: 1},
	{ID: "speed_pb", Name: "Phá kỷ lục", Description: "Phá kỷ lục thời gian cá nhân ở một cấp độ (sau ≥ 3 ván)", Tag: "speed", Tier: "silver", Target: 1},

	// #accuracy
	{ID: "perfect_1", Name: "Hoàn hảo", Description: "Thắng 1 ván không lỗi, không gợi ý", Tag: "accuracy", Tier: "bronze", Target: 1},
	{ID: "perfect_10", Name: "Mười lần hoàn hảo", Description: "Đạt 10 ván thắng hoàn hảo", Tag: "accuracy", Tier: "silver", Target: 10},
	{ID: "perfect_50", Name: "Bàn tay vàng", Description: "Đạt 50 ván thắng hoàn hảo", Tag: "accuracy", Tier: "gold", Target: 50},
	{ID: "perfect_streak_5", Name: "Năm liên tiếp", Description: "5 ván thắng hoàn hảo liên tiếp", Tag: "accuracy", Tier: "gold", Target: 5},
	{ID: "no_hint_20", Name: "Tự lực", Description: "20 ván thắng không dùng gợi ý", Tag: "accuracy", Tier: "silver", Target: 20},

	// #level
	{ID: "lv_easy_10", Name: "Mầm xanh", Description: "Thắng 10 ván cấp Dễ", Tag: "level", Tier: "bronze", Target: 10},
	{ID: "lv_medium_10", Name: "Dòng chảy", Description: "Thắng 10 ván cấp Trung bình", Tag: "level", Tier: "bronze", Target: 10},
	{ID: "lv_hard_10", Name: "Người leo núi", Description: "Thắng 10 ván cấp Khó", Tag: "level", Tier: "silver", Target: 10},
	{ID: "lv_expert_10", Name: "Chuyên gia thực thụ", Description: "Thắng 10 ván cấp Chuyên gia", Tag: "level", Tier: "silver", Target: 10},
	{ID: "lv_master_5", Name: "Bậc thầy", Description: "Thắng 5 ván cấp Bậc thầy", Tag: "level", Tier: "gold", Target: 5},
	{ID: "lv_extreme_1", Name: "Vượt giới hạn", Description: "Thắng 1 ván cấp Cực khó", Tag: "level", Tier: "gold", Target: 1},
	{ID: "lv_extreme_10", Name: "Kim cương", Description: "Thắng 10 ván cấp Cực khó", Tag: "level", Tier: "platinum", Target: 10},
	{ID: "lv_all", Name: "Đủ sáu sắc", Description: "Thắng ít nhất 1 ván ở cả 6 cấp độ", Tag: "level", Tier: "gold", Target: 6},

	// #skill
	{ID: "pencil_user", Name: "Bút chì", Description: "Dùng bút nháp thủ công trong 5 ván thắng", Tag: "skill", Tier: "bronze", Target: 5},
	{ID: "quick_pencil", Name: "Nháp tự động", Description: "Dùng bút nháp tự động ở 10 ván thắng", Tag: "skill", Tier: "bronze", Target: 10},
	{ID: "note_clean", Name: "Nháp sạch", Description: "Thắng ván Khó trở lên với ghi chú sạch sẽ", Tag: "skill", Tier: "silver", Target: 1},
	{ID: "tech_xwing", Name: "Cánh X", Description: "Thắng ván có kỹ thuật X-Wing trở lên mà không dùng gợi ý", Tag: "skill", Tier: "gold", Target: 1},
	{ID: "tech_chain", Name: "Người dệt chuỗi", Description: "Thắng ván Cực khó mà không dùng gợi ý", Tag: "skill", Tier: "platinum", Target: 1},

	// #volume
	{ID: "games_10", Name: "Khởi động", Description: "Hoàn thành 10 ván thắng", Tag: "volume", Tier: "bronze", Target: 10},
	{ID: "games_100", Name: "Trăm ván", Description: "Hoàn thành 100 ván thắng", Tag: "volume", Tier: "silver", Target: 100},
	{ID: "games_500", Name: "Nghiện Sudoku", Description: "Hoàn thành 500 ván thắng", Tag: "volume", Tier: "gold", Target: 500},
	{ID: "games_1000", Name: "Huyền thoại", Description: "Hoàn thành 1000 ván thắng", Tag: "volume", Tier: "platinum", Target: 1000},
	{ID: "time_10h", Name: "Mười giờ", Description: "Tổng thời gian chơi thắng đạt ≥ 10 giờ", Tag: "volume", Tier: "silver", Target: 36000},

	// #brain
	{ID: "brain_60", Name: "Tỉnh táo", Description: "Đạt điểm Năng lực trí não tuần ≥ 60", Tag: "brain", Tier: "bronze", Target: 60},
	{ID: "brain_80", Name: "Minh mẫn", Description: "Đạt điểm Năng lực trí não tuần ≥ 80", Tag: "brain", Tier: "silver", Target: 80},
	{ID: "brain_95", Name: "Đỉnh cao", Description: "Đạt điểm Năng lực trí não tuần ≥ 95", Tag: "brain", Tier: "gold", Target: 95},
	{ID: "brain_up", Name: "Tiến bộ", Description: "Điểm trí não tuần này cao hơn tuần trước ≥ 10 điểm", Tag: "brain", Tier: "bronze", Target: 10},

	// #secret
	{ID: "night_owl", Name: "Cú đêm", Description: "Thắng ván trong khoảng 00:00 đến 04:00", Tag: "secret", Tier: "bronze", Hidden: true, Target: 1},
	{ID: "early_bird", Name: "Chim sớm", Description: "Thắng ván trong khoảng 04:00 đến 06:00", Tag: "secret", Tier: "bronze", Hidden: true, Target: 1},
	{ID: "comeback", Name: "Lội ngược dòng", Description: "Thắng ván sau khi đã mắc 2 lỗi", Tag: "secret", Tier: "silver", Hidden: true, Target: 1},
	{ID: "resume_old", Name: "Hoàn thành dang dở", Description: "Mở lại và thắng ván đã lưu từ ≥ 7 ngày trước", Tag: "secret", Tier: "bronze", Hidden: true, Target: 1},
}

// NewAchievementStore tạo kho thành tựu rỗng.
func NewAchievementStore() AchievementStore {
	return AchievementStore{
		Version: CurrentVersion,
		Items:   make(map[string]AchievementState),
	}
}

// LoadAchievements đọc trạng thái thành tựu từ đĩa.
func LoadAchievements() AchievementStore {
	st := NewAchievementStore()
	if err := ReadJSON(achievementsFileName, &st); err != nil || st.Version != CurrentVersion || st.Items == nil {
		return NewAchievementStore()
	}
	return st
}

// SaveAchievements lưu trạng thái thành tựu xuống đĩa.
func SaveAchievements(st AchievementStore) error {
	st.Version = CurrentVersion
	if st.Items == nil {
		st.Items = make(map[string]AchievementState)
	}
	return WriteJSON(achievementsFileName, st)
}

func isTechXWingOrHigher(code string) bool {
	switch code {
	case "x_wing", "naked_quad", "hidden_quad", "swordfish", "xy_wing", "xyz_wing",
		"unique_rectangle", "jellyfish", "x_chain", "aic", "forcing_chain":
		return true
	default:
		return false
	}
}

func tierRank(tier string) int {
	switch tier {
	case "bronze":
		return 1
	case "silver":
		return 2
	case "gold":
		return 3
	case "platinum":
		return 4
	default:
		return 5
	}
}

// EvaluateAchievementsInStore tính tiến độ và mở khóa thành tựu dựa trên lịch sử ván chơi và sự kiện mới.
// Mở khóa là không thu hồi; nếu backfill = true thì đánh dấu seen=true và không trả toast.
func EvaluateAchievementsInStore(store *AchievementStore, games []GameRecord, ev *GameEvent, now time.Time, backfill bool) []AchievementView {
	if store.Items == nil {
		store.Items = make(map[string]AchievementState)
	}

	streak := CalculateStreak(games, now)
	curWeek := CalculateWeeklyBrainPower(games, now, 0)
	prevWeek := CalculateWeeklyBrainPower(games, now, -1)

	// Tổng hợp các bộ đếm từ lịch sử ván thắng.
	levelWins := make(map[string]int)
	perfectCount := 0
	perfectRun := 0
	maxPerfectRun := 0
	noHintCount := 0
	manualPencilCount := 0
	quickPencilCount := 0
	totalTimeSec := 0
	hitPar := 0
	hitHalfPar := 0
	hitEasy3 := 0
	hitHard10 := 0
	hitNoteClean := 0
	hitTechXWing := 0
	hitTechChain := 0
	hitNightOwl := 0
	hitEarlyBird := 0
	hitComeback := 0
	hitResumeOld := 0
	hitWeekFull := 0

	// Đếm số ngày hoạt động theo từng tuần lịch để kiểm tra streak_week_full.
	weekDaysMap := make(map[string]map[string]bool)
	loc := now.Location()

	for _, g := range games {
		levelWins[g.Difficulty]++
		totalTimeSec += g.DurationSec
		if g.Hints == 0 {
			noHintCount++
		}
		isPerf := g.IsPerfectWin || (g.Mistakes == 0 && g.Hints == 0)
		if isPerf {
			perfectCount++
			perfectRun++
			if perfectRun > maxPerfectRun {
				maxPerfectRun = perfectRun
			}
		} else {
			perfectRun = 0
		}
		if g.UsedManualPencil {
			manualPencilCount++
		}
		if g.UsedQuickPencil {
			quickPencilCount++
		}
		par := int(parTimeByDifficulty(g.Difficulty))
		if g.DurationSec > 0 && g.DurationSec <= par {
			hitPar = 1
		}
		if levelIndexByDifficulty(g.Difficulty) >= 2 && g.DurationSec > 0 && g.DurationSec*2 <= par {
			hitHalfPar = 1
		}
		if g.Difficulty == "easy" && g.DurationSec > 0 && g.DurationSec <= 180 {
			hitEasy3 = 1
		}
		if g.Difficulty == "hard" && g.DurationSec > 0 && g.DurationSec <= 600 {
			hitHard10 = 1
		}
		if levelIndexByDifficulty(g.Difficulty) >= 3 && g.NotesCorrect && (g.UsedManualPencil || g.UsedQuickPencil) {
			hitNoteClean = 1
		}
		if g.Hints == 0 && isTechXWingOrHigher(g.HardestTech) {
			hitTechXWing = 1
		}
		if g.Difficulty == "extreme" && g.Hints == 0 {
			hitTechChain = 1
		}
		if g.Mistakes >= 2 {
			hitComeback = 1
		}

		if ts, err := time.Parse(time.RFC3339, g.CompletedAt); err == nil {
			local := ts.In(loc)
			h := local.Hour()
			if h >= 0 && h < 4 {
				hitNightOwl = 1
			} else if h >= 4 && h < 6 {
				hitEarlyBird = 1
			}
			wkKey := startOfISOWeek(local).Format("2006-01-02")
			if weekDaysMap[wkKey] == nil {
				weekDaysMap[wkKey] = make(map[string]bool)
			}
			weekDaysMap[wkKey][local.Format("2006-01-02")] = true

			if g.Resumed && g.StartedAt != "" {
				if st, err2 := time.Parse(time.RFC3339, g.StartedAt); err2 == nil {
					if ts.Sub(st) >= 7*24*time.Hour {
						hitResumeOld = 1
					}
				}
			}
		}
	}

	maxWeekActiveDays := 0
	for _, days := range weekDaysMap {
		if len(days) > maxWeekActiveDays {
			maxWeekActiveDays = len(days)
		}
	}
	if maxWeekActiveDays >= 7 {
		hitWeekFull = 7
	} else {
		hitWeekFull = maxWeekActiveDays
	}

	distinctLevels := 0
	for _, lv := range []string{"easy", "medium", "hard", "expert", "master", "extreme"} {
		if levelWins[lv] > 0 {
			distinctLevels++
		}
	}

	hitPB := 0
	if ev != nil && ev.NewBestTime && ev.PriorWinsAtLevel >= 3 {
		hitPB = 1
	}

	bestStreak := streak.BestStreak
	if streak.CurrentStreak > bestStreak {
		bestStreak = streak.CurrentStreak
	}
	brainDiff := curWeek.Total - prevWeek.Total
	if brainDiff < 0 {
		brainDiff = 0
	}

	progressOf := func(id string) int {
		switch id {
		case "streak_3", "streak_7", "streak_30", "streak_100":
			return bestStreak
		case "streak_week_full":
			return hitWeekFull
		case "speed_par":
			return hitPar
		case "speed_half":
			return hitHalfPar
		case "speed_easy_3":
			return hitEasy3
		case "speed_hard_10":
			return hitHard10
		case "speed_pb":
			return hitPB
		case "perfect_1", "perfect_10", "perfect_50":
			return perfectCount
		case "perfect_streak_5":
			return maxPerfectRun
		case "no_hint_20":
			return noHintCount
		case "lv_easy_10":
			return levelWins["easy"]
		case "lv_medium_10":
			return levelWins["medium"]
		case "lv_hard_10":
			return levelWins["hard"]
		case "lv_expert_10":
			return levelWins["expert"]
		case "lv_master_5":
			return levelWins["master"]
		case "lv_extreme_1", "lv_extreme_10":
			return levelWins["extreme"]
		case "lv_all":
			return distinctLevels
		case "pencil_user":
			return manualPencilCount
		case "quick_pencil":
			return quickPencilCount
		case "note_clean":
			return hitNoteClean
		case "tech_xwing":
			return hitTechXWing
		case "tech_chain":
			return hitTechChain
		case "games_10", "games_100", "games_500", "games_1000":
			return len(games)
		case "time_10h":
			return totalTimeSec
		case "brain_60", "brain_80", "brain_95":
			return curWeek.Total
		case "brain_up":
			if prevWeek.GamesCompleted == 0 {
				return 0
			}
			return brainDiff
		case "night_owl":
			return hitNightOwl
		case "early_bird":
			return hitEarlyBird
		case "comeback":
			return hitComeback
		case "resume_old":
			return hitResumeOld
		default:
			return 0
		}
	}

	var newlyUnlocked []AchievementView
	nowStr := now.Format(time.RFC3339)

	for _, def := range AchievementCatalog {
		cur := store.Items[def.ID]
		p := progressOf(def.ID)
		if p > cur.Progress {
			cur.Progress = p
		}
		if cur.UnlockedAt == "" && cur.Progress >= def.Target {
			cur.UnlockedAt = nowStr
			cur.Seen = backfill
			if !backfill {
				newlyUnlocked = append(newlyUnlocked, AchievementView{
					ID:          def.ID,
					Name:        def.Name,
					Description: def.Description,
					Tag:         def.Tag,
					Tier:        def.Tier,
					Hidden:      def.Hidden,
					Progress:    def.Target,
					Target:      def.Target,
					Unlocked:    true,
					UnlockedAt:  nowStr,
				})
			}
		}
		store.Items[def.ID] = cur
	}
	return newlyUnlocked
}

// EvaluateAchievements tải kho thành tựu, đánh giá, lưu lại và trả về danh sách vừa mở khóa.
func EvaluateAchievements(ev *GameEvent, now time.Time, backfill bool) []AchievementView {
	store := LoadAchievements()
	h := LoadHistory()
	unlocked := EvaluateAchievementsInStore(&store, h.Games, ev, now, backfill)
	_ = SaveAchievements(store)
	return unlocked
}

// BuildAchievementViews dựng danh sách đầy đủ cho giao diện Thành tựu (ẩn mô tả thành tựu bí mật chưa mở).
func BuildAchievementViews(store AchievementStore) []AchievementView {
	out := make([]AchievementView, 0, len(AchievementCatalog))
	for _, def := range AchievementCatalog {
		st := store.Items[def.ID]
		unlocked := st.UnlockedAt != ""
		prog := st.Progress
		if unlocked && prog < def.Target {
			prog = def.Target
		}
		name := def.Name
		desc := def.Description
		if def.Hidden && !unlocked {
			name = "???"
			desc = "Thành tựu bí mật — tiếp tục chơi để khám phá"
		}
		out = append(out, AchievementView{
			ID:          def.ID,
			Name:        name,
			Description: desc,
			Tag:         def.Tag,
			Tier:        def.Tier,
			Hidden:      def.Hidden,
			Progress:    prog,
			Target:      def.Target,
			Unlocked:    unlocked,
			UnlockedAt:  st.UnlockedAt,
		})
	}
	return out
}

// summarizeAchievementsForDashboard chọn 3 thành tựu mở gần nhất và 1 thành tựu sắp đạt nhất (mục 5.5).
func summarizeAchievementsForDashboard(store AchievementStore) (unlockedCount, totalCount int, recent []AchievementView, next *AchievementView) {
	views := BuildAchievementViews(store)
	totalCount = len(views)
	var unlockedList []AchievementView
	bestRatio := -1.0
	bestTier := 99

	for _, v := range views {
		if v.Unlocked {
			unlockedCount++
			unlockedList = append(unlockedList, v)
			continue
		}
		if v.Hidden || v.Target <= 0 {
			continue
		}
		ratio := float64(v.Progress) / float64(v.Target)
		tr := tierRank(v.Tier)
		if ratio > bestRatio || (ratio == bestRatio && tr < bestTier) {
			bestRatio = ratio
			bestTier = tr
			cp := v
			next = &cp
		}
	}

	sort.Slice(unlockedList, func(i, j int) bool {
		return unlockedList[i].UnlockedAt > unlockedList[j].UnlockedAt
	})
	if len(unlockedList) > 3 {
		unlockedList = unlockedList[:3]
	}
	recent = unlockedList
	return unlockedCount, totalCount, recent, next
}

