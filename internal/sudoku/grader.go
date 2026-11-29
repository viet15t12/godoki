package sudoku

import "fmt"

// grader.go — chấm cấp độ (6 cấp theo kiểu Sudoku.com) dựa trên HumanSolve.
//
// 6 cấp: Easy, Medium, Hard, Expert, Master, Extreme.
// Cấp cuối cùng kết hợp kỹ thuật khó nhất (LevelOfTechnique) và tổng điểm độ khó
// (LevelFromScoreThresholds), theo quy tắc:
//
//	level = min(max(levelByTech, levelByScore), levelByTech + 1)

type Difficulty int

const (
	Easy Difficulty = iota
	Medium
	Hard
	Expert
	Master
	Extreme
)

// AllDifficulties là danh sách đầy đủ 6 cấp độ theo thứ tự tăng dần.
var AllDifficulties = []Difficulty{Easy, Medium, Hard, Expert, Master, Extreme}

func (d Difficulty) String() string {
	names := [...]string{"easy", "medium", "hard", "expert", "master", "extreme"}
	if int(d) >= 0 && int(d) < len(names) {
		return names[d]
	}
	return "unknown"
}

// ParseDifficulty chuyển "easy" | "medium" | "hard" | "expert" | "master" | "extreme" thành Difficulty.
func ParseDifficulty(s string) (Difficulty, error) {
	for _, d := range AllDifficulties {
		if d.String() == s {
			return d, nil
		}
	}
	return Easy, fmt.Errorf("độ khó không hợp lệ: %q", s)
}

// LevelOfTechnique ánh xạ kỹ thuật khó nhất sang cấp tối thiểu (mục 6.3).
func LevelOfTechnique(t Technique) Difficulty {
	switch {
	case t <= TechHiddenSingle:
		return Easy
	case t <= TechClaiming:
		return Medium
	case t <= TechHiddenTriple:
		return Hard
	case t <= TechSwordfish:
		return Expert
	case t <= TechJellyfish:
		return Master
	default:
		return Extreme
	}
}

// Ngưỡng tổng điểm độ khó cho 6 cấp (mục 6.4).
const (
	ScoreThresholdEasy   = 90
	ScoreThresholdMedium = 160
	ScoreThresholdHard   = 260
	ScoreThresholdExpert = 380
	ScoreThresholdMaster = 560
)

// LevelFromScoreThresholds quy đổi tổng điểm độ khó S sang cấp độ (mục 6.4).
func LevelFromScoreThresholds(score int) Difficulty {
	switch {
	case score <= ScoreThresholdEasy:
		return Easy
	case score <= ScoreThresholdMedium:
		return Medium
	case score <= ScoreThresholdHard:
		return Hard
	case score <= ScoreThresholdExpert:
		return Expert
	case score <= ScoreThresholdMaster:
		return Master
	default:
		return Extreme
	}
}

// GradeResult chứa kết quả chấm chi tiết cho một đề Sudoku.
type GradeResult struct {
	Level           Difficulty
	DifficultyScore int
	Hardest         Technique
	HardestCode     string
	SolvedByHuman   bool
	NeedsGuess      bool
}

// GradeDetail chạy HumanSolve và chấm cấp độ, điểm độ khó và kỹ thuật khó nhất.
func GradeDetail(puzzle Grid) (GradeResult, error) {
	r := HumanSolve(puzzle)
	if !r.Solved {
		if CountSolutions(puzzle, 2) != 1 {
			return GradeResult{}, fmt.Errorf("đề không có nghiệm duy nhất")
		}
		score := r.Score
		if score <= ScoreThresholdMaster {
			score = ScoreThresholdMaster + 40
		}
		return GradeResult{
			Level:           Extreme,
			DifficultyScore: score,
			Hardest:         TechForcingChain,
			HardestCode:     TechForcingChain.String(),
			SolvedByHuman:   false,
			NeedsGuess:      true,
		}, nil
	}

	levelByTech := LevelOfTechnique(r.Hardest)
	levelByScore := LevelFromScoreThresholds(r.Score)

	level := levelByTech
	if levelByScore > level {
		level = levelByScore
	}
	if level > levelByTech+1 {
		level = levelByTech + 1
	}
	if level > Extreme {
		level = Extreme
	}

	return GradeResult{
		Level:           level,
		DifficultyScore: r.Score,
		Hardest:         r.Hardest,
		HardestCode:     r.Hardest.String(),
		SolvedByHuman:   true,
		NeedsGuess:      false,
	}, nil
}

// Grade trả về cấp độ của đề dựa trên GradeDetail.
func Grade(puzzle Grid) (Difficulty, error) {
	res, err := GradeDetail(puzzle)
	if err != nil {
		return Easy, err
	}
	return res.Level, nil
}
