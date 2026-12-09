package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"sudoku/internal/sudoku"
)

const migrationMarkerFile = "migration_v2.json"

type migrationMarker struct {
	Version    int    `json:"version"`
	MigratedAt string `json:"migratedAt"`
	Regraded   int    `json:"regraded"`
	Mapped     int    `json:"mapped"`
}

// mapLegacyDifficulty ánh xạ cấp độ cũ (4 cấp) sang cấp độ mới (6 cấp) khi không có chuỗi puzzle gốc (mục 8).
func mapLegacyDifficulty(old string) string {
	switch old {
	case "easy", "medium", "hard", "expert", "master", "extreme":
		return old
	case "Dễ":
		return "easy"
	case "Vừa", "Trung bình":
		return "medium"
	case "Khó":
		return "hard"
	case "Cực khó", "Chuyên gia":
		return "expert"
	default:
		return "easy"
	}
}

func backupFileIfExists(dir, name, dateSuffix string) error {
	src := filepath.Join(dir, name)
	data, err := os.ReadFile(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	dst := filepath.Join(dir, fmt.Sprintf("%s.bak-%s", name, dateSuffix))
	if _, err := os.Stat(dst); err == nil {
		return nil // Đã có bản sao lưu cùng ngày
	}
	return os.WriteFile(dst, data, 0o644)
}

// MigrateInDir thực hiện di chuyển dữ liệu từ hệ 4 cấp sang 6 cấp trong thư mục dir (mục 8):
// 1. Sao lưu stats.json và history.json (.bak-YYYYMMDD).
// 2. Chấm lại từng ván có chuỗi puzzle bằng sudoku.GradeDetail; không có thì ánh xạ tạm.
// 3. Dựng lại thống kê theo cấp độ (giữ nguyên điểm cao nhất cũ).
// 4. Chạy engine thành tựu ở chế độ backfill (seen=true, không toast).
// 5. Ghi marker để tránh chạy lặp.
func MigrateInDir(dir string, now time.Time) (bool, error) {
	if ExistsInDir(dir, migrationMarkerFile) {
		return false, nil
	}

	hasStats := ExistsInDir(dir, "stats.json")
	hasHistory := ExistsInDir(dir, historyFileName)
	if !hasStats && !hasHistory {
		// Người dùng mới tinh -> chỉ đánh dấu đã sẵn sàng chuẩn 6 cấp.
		_ = WriteJSONInDir(dir, migrationMarkerFile, migrationMarker{
			Version:    2,
			MigratedAt: now.Format(time.RFC3339),
		})
		return false, nil
	}

	dateSuffix := now.Format("20060102")
	if err := backupFileIfExists(dir, "stats.json", dateSuffix); err != nil {
		return false, err
	}
	if err := backupFileIfExists(dir, historyFileName, dateSuffix); err != nil {
		return false, err
	}

	// Đọc stats cũ và history cũ.
	oldStats := NewStats()
	_ = ReadJSONInDir(dir, "stats.json", &oldStats)
	if oldStats.ByDiff == nil {
		oldStats.ByDiff = make(map[string]DiffStats)
	}

	hist := NewHistory()
	_ = ReadJSONInDir(dir, historyFileName, &hist)
	if hist.Games == nil {
		hist.Games = []GameRecord{}
	}

	regraded := 0
	mapped := 0
	for i := range hist.Games {
		g := &hist.Games[i]
		if g.Puzzle != "" {
			if grid, err := sudoku.Parse(g.Puzzle); err == nil {
				if gr, err2 := sudoku.GradeDetail(grid); err2 == nil {
					g.Difficulty = gr.Level.String()
					g.DifficultyScore = gr.DifficultyScore
					g.HardestTech = gr.HardestCode
					if g.GeneratorVer == 0 {
						g.GeneratorVer = 1
					}
					regraded++
					continue
				}
			}
		}
		g.Difficulty = mapLegacyDifficulty(g.Difficulty)
		if g.GeneratorVer == 0 {
			g.GeneratorVer = 1
		}
		mapped++
	}

	// Dựng lại level stats từ lịch sử đã chấm lại, đồng thời bảo toàn điểm cao nhất / tổng ván cũ.
	newStats := NewStats()
	for diff, ds := range oldStats.ByDiff {
		nd := mapLegacyDifficulty(diff)
		cur := newStats.ByDiff[nd]
		cur.Played += ds.Played
		cur.Won += ds.Won
		cur.TotalTime += ds.TotalTime
		if ds.BestScore > cur.BestScore {
			cur.BestScore = ds.BestScore
		}
		if ds.BestTime > 0 && (cur.BestTime == 0 || ds.BestTime < cur.BestTime) {
			cur.BestTime = ds.BestTime
		}
		if ds.BestStreak > cur.BestStreak {
			cur.BestStreak = ds.BestStreak
		}
		newStats.ByDiff[nd] = cur
	}

	// Nếu có ván được chấm lại sang cấp mới (vd: master/extreme), cập nhật kỷ lục & số thắng của cấp đó.
	if regraded > 0 {
		byLevel := make(map[string]DiffStats)
		for _, g := range hist.Games {
			ds := byLevel[g.Difficulty]
			ds.Played++
			ds.Won++
			ds.TotalTime += g.DurationSec
			if g.Score > ds.BestScore {
				ds.BestScore = g.Score
			}
			if g.DurationSec > 0 && (ds.BestTime == 0 || g.DurationSec < ds.BestTime) {
				ds.BestTime = g.DurationSec
			}
			byLevel[g.Difficulty] = ds
		}
		for lv, ds := range byLevel {
			cur := newStats.ByDiff[lv]
			if ds.Won > cur.Won {
				cur.Won = ds.Won
			}
			if ds.Played > cur.Played {
				cur.Played = ds.Played
			}
			if ds.BestScore > cur.BestScore {
				cur.BestScore = ds.BestScore
			}
			if ds.BestTime > 0 && (cur.BestTime == 0 || ds.BestTime < cur.BestTime) {
				cur.BestTime = ds.BestTime
			}
			if ds.TotalTime > cur.TotalTime {
				cur.TotalTime = ds.TotalTime
			}
			newStats.ByDiff[lv] = cur
		}
	}

	if err := WriteJSONInDir(dir, historyFileName, hist); err != nil {
		return false, err
	}
	if err := WriteJSONInDir(dir, "stats.json", newStats); err != nil {
		return false, err
	}

	// Chạy backfill thành tựu một lần trên toàn lịch sử (không toast, seen=true).
	achStore := NewAchievementStore()
	_ = ReadJSONInDir(dir, achievementsFileName, &achStore)
	if achStore.Items == nil {
		achStore.Items = make(map[string]AchievementState)
	}
	EvaluateAchievementsInStore(&achStore, hist.Games, nil, now, true)
	if err := WriteJSONInDir(dir, achievementsFileName, achStore); err != nil {
		return false, err
	}

	if err := WriteJSONInDir(dir, migrationMarkerFile, migrationMarker{
		Version:    2,
		MigratedAt: now.Format(time.RFC3339),
		Regraded:   regraded,
		Mapped:     mapped,
	}); err != nil {
		return false, err
	}
	return true, nil
}

// MigrateIfNeeded chạy di chuyển dữ liệu trên thư mục cấu hình mặc định nếu chưa chạy.
func MigrateIfNeeded(now time.Time) (bool, error) {
	dir, err := Dir()
	if err != nil {
		return false, err
	}
	return MigrateInDir(dir, now)
}

