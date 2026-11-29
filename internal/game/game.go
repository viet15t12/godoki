// Package game quản lý MỘT VÁN CHƠI: ô nào đã điền, ghi chú, lỗi, điểm, undo/redo.
// Luật Sudoku nằm ở package sudoku; package này chỉ giữ trạng thái và quy tắc ván.
//
// game.go — kiểu dữ liệu gửi sang giao diện (View) và các thao tác của ván chơi.
// Hợp đồng JSON với frontend: xem docs/ARCHITECTURE.md.
package game

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"sudoku/internal/storage"
	"sudoku/internal/sudoku"
)

var (
	ErrNotImplemented = errors.New("chưa cài đặt")
	ErrGameFinished   = errors.New("ván chơi đã kết thúc")
	ErrGivenCell      = errors.New("không thể sửa ô đề cho sẵn")
	ErrLockedCell     = errors.New("không thể sửa ô đã điền đúng")
)

const defaultMaxMistakes = 3

// CellView là trạng thái một ô gửi sang giao diện.
type CellView struct {
	Value int  `json:"value"` // 0 = trống
	Given bool `json:"given"` // ô đề cho sẵn, không sửa được
	Notes int  `json:"notes"` // bitmask ghi chú: bit n = số n
	Wrong bool `json:"wrong"` // số điền sai so với đáp án
}

// View là toàn bộ trạng thái ván chơi để vẽ lên màn hình.
type View struct {
	Cells           []CellView `json:"cells"`     // 81 phần tử
	Remaining       []int      `json:"remaining"` // [0..9]: số lần còn thiếu của mỗi chữ số (index 0 bỏ qua)
	Mistakes        int        `json:"mistakes"`
	MaxMistake      int        `json:"maxMistakes"`
	Score           int        `json:"score"`
	Combo           int        `json:"combo"`
	ElapsedSec      int        `json:"elapsedSec"`
	Difficulty      string     `json:"difficulty"`
	ShareCode       string     `json:"shareCode"`
	Status          string     `json:"status"` // "playing" | "won" | "lost"
	CanUndo         bool       `json:"canUndo"`
	CanRedo         bool       `json:"canRedo"`
	CanAutoComplete bool       `json:"canAutoComplete"`
}

// HintView là gợi ý từng bước gửi sang giao diện.
type HintView struct {
	Technique string `json:"technique"`
	Cell      int    `json:"cell"`      // -1 nếu không có ô cụ thể
	Value     int    `json:"value"`     // 0 nếu chỉ loại ứng viên
	Highlight []int  `json:"highlight"` // các ô cần tô sáng
	Reason    string `json:"reason"`
}

type cellDelta struct {
	idx    int
	before CellView
	after  CellView
}

// Game là một ván đang chơi.
type Game struct {
	mu             sync.Mutex
	puzzle         sudoku.Grid // đề gốc
	solution       sudoku.Grid // đáp án
	cells          [81]CellView
	difficulty      sudoku.Difficulty
	difficultyScore int
	hardestTech     string
	shareCode       string
	mistakes       int
	maxMistakes    int
	hintsUsed      int
	undoUsed       int
	score          int
	combo          int
	elapsedSec     int
	status           string
	finished         bool
	autoClearNotes   bool
	usedManualPencil bool
	usedQuickPencil  bool
	resumed          bool
	startedAt        string
	undoStack        [][]cellDelta
	redoStack        [][]cellDelta
}

// FinishResult trả về kết quả khi ván kết thúc (thắng/thua).
type FinishResult struct {
	Score         int                       `json:"score"`
	ElapsedSec    int                       `json:"elapsedSec"`
	NewBestTime   bool                      `json:"newBestTime"`
	NewBestScore  bool                      `json:"newBestScore"`
	NewlyUnlocked []storage.AchievementView `json:"newlyUnlocked,omitempty"`
}

// New tạo ván mới theo độ khó ("easy" | "medium" | "hard" | "expert").
func New(difficulty string) (*Game, error) {
	return NewWithMaxMistakes(difficulty, defaultMaxMistakes)
}

// NewWithMaxMistakes tạo ván mới với giới hạn lỗi tuỳ chọn (0 = không giới hạn).
func NewWithMaxMistakes(difficulty string, maxMistakes int) (*Game, error) {
	d, err := sudoku.ParseDifficulty(difficulty)
	if err != nil {
		return nil, err
	}
	item, err := sudoku.DefaultPool().Acquire(d)
	if err != nil {
		return nil, err
	}
	code, _ := sudoku.EncodeShareCode(d, item.Seed)
	g := newFromGrids(item.Puzzle, item.Solution, d)
	g.shareCode = code
	g.difficultyScore = item.DifficultyScore
	g.hardestTech = item.HardestTech
	if maxMistakes >= 0 {
		g.maxMistakes = maxMistakes
	}
	return g, nil
}

// NewFromCode tạo ván chơi từ mã chia sẻ Base62 (13 ký tự).
func NewFromCode(code string, maxMistakes int) (*Game, error) {
	d, seed, err := sudoku.DecodeShareCode(code)
	if err != nil {
		return nil, err
	}
	puzzle, solution, err := sudoku.GenerateWithSeed(d, seed)
	if err != nil {
		return nil, err
	}
	canonical, _ := sudoku.EncodeShareCode(d, seed)
	g := newFromGrids(puzzle, solution, d)
	g.shareCode = canonical
	if maxMistakes >= 0 {
		g.maxMistakes = maxMistakes
	}
	return g, nil
}

func newFromGrids(puzzle, solution sudoku.Grid, d sudoku.Difficulty) *Game {
	g := &Game{
		puzzle:         puzzle,
		solution:       solution,
		difficulty:     d,
		maxMistakes:    defaultMaxMistakes,
		status:         "playing",
		autoClearNotes: true,
		startedAt:      time.Now().Format(time.RFC3339),
	}
	for i, v := range puzzle {
		if v != 0 {
			g.cells[i] = CellView{
				Value: int(v),
				Given: true,
			}
		}
	}
	return g
}

// SetAutoClearNotes bật hoặc tắt tính năng tự xoá ghi chú nháp cùng hàng/cột/khối khi điền đúng số.
func (g *Game) SetAutoClearNotes(enabled bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.autoClearNotes = enabled
}

// View dựng trạng thái để vẽ.
func (g *Game) View() View {
	g.mu.Lock()
	defer g.mu.Unlock()

	cells := make([]CellView, 81)
	copy(cells, g.cells[:])

	remaining := make([]int, 10)
	for n := 1; n <= 9; n++ {
		remaining[n] = 9
	}
	for _, c := range g.cells {
		if c.Value >= 1 && c.Value <= 9 && !c.Wrong && remaining[c.Value] > 0 {
			remaining[c.Value]--
		}
	}

	playing := g.status == "playing"
	return View{
		Cells:           cells,
		Remaining:       remaining,
		Mistakes:        g.mistakes,
		MaxMistake:      g.maxMistakes,
		Score:           g.score,
		Combo:           g.combo,
		ElapsedSec:      g.elapsedSec,
		Difficulty:      g.difficulty.String(),
		ShareCode:       g.shareCode,
		Status:          g.status,
		CanUndo:         playing && len(g.undoStack) > 0,
		CanRedo:         playing && len(g.redoStack) > 0,
		CanAutoComplete: playing && g.canAutoCompleteLocked(),
	}
}

func validateCellIndex(idx int) error {
	if idx < 0 || idx >= 81 {
		return fmt.Errorf("chỉ số ô không hợp lệ: %d (phải từ 0 đến 80)", idx)
	}
	return nil
}

func validateDigit(n int) error {
	if n < 1 || n > 9 {
		return fmt.Errorf("giá trị số không hợp lệ: %d (phải từ 1 đến 9)", n)
	}
	return nil
}

func (g *Game) pushCommand(deltas []cellDelta) {
	if len(deltas) == 0 {
		return
	}
	g.undoStack = append(g.undoStack, deltas)
	g.redoStack = nil
}

// Place điền số n (1-9) vào ô idx. Sai so với đáp án -> tăng lỗi, mất combo.
// Đúng -> tự xoá ghi chú n ở các ô cùng hàng/cột/khối, kiểm tra thắng ván.
func (g *Game) Place(idx, n int) error {
	if err := validateCellIndex(idx); err != nil {
		return err
	}
	if err := validateDigit(n); err != nil {
		return err
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if g.status != "playing" {
		return ErrGameFinished
	}
	cell := &g.cells[idx]
	if cell.Given {
		return ErrGivenCell
	}
	if cell.Value == n {
		return nil
	}
	if cell.Value != 0 && !cell.Wrong {
		return ErrLockedCell
	}

	before := *cell
	cell.Value = n
	cell.Notes = 0

	var deltas []cellDelta
	if n == int(g.solution[idx]) {
		cell.Wrong = false
		g.combo++
		g.score += placeScore(g.difficulty, g.combo)
		deltas = append(deltas, cellDelta{idx: idx, before: before, after: *cell})

		// Tự xoá ghi chú số n ở các ô cùng hàng, cột, khối 3x3 (nếu đang bật).
		if g.autoClearNotes {
			bit := 1 << n
			for _, p := range sudoku.Peers(idx) {
				if g.cells[p].Notes&bit != 0 {
					pBefore := g.cells[p]
					g.cells[p].Notes &^= bit
					deltas = append(deltas, cellDelta{idx: p, before: pBefore, after: g.cells[p]})
				}
			}
		}

		if g.isBoardSolved() {
			g.status = "won"
		}
	} else {
		cell.Wrong = true
		g.mistakes++
		g.combo = 0
		if g.maxMistakes > 0 && g.mistakes >= g.maxMistakes {
			g.status = "lost"
		}
		deltas = append(deltas, cellDelta{idx: idx, before: before, after: *cell})
	}

	g.pushCommand(deltas)
	return nil
}

func (g *Game) isBoardSolved() bool {
	for i, c := range g.cells {
		if c.Value != int(g.solution[i]) || c.Wrong {
			return false
		}
	}
	return true
}

// ToggleNote bật/tắt ghi chú n (1-9) trong ô trống idx.
func (g *Game) ToggleNote(idx, n int) error {
	if err := validateCellIndex(idx); err != nil {
		return err
	}
	if err := validateDigit(n); err != nil {
		return err
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if g.status != "playing" {
		return ErrGameFinished
	}
	cell := &g.cells[idx]
	if cell.Given {
		return ErrGivenCell
	}
	if cell.Value != 0 {
		return nil
	}

	before := *cell
	cell.Notes ^= 1 << n
	g.usedManualPencil = true
	g.pushCommand([]cellDelta{{idx: idx, before: before, after: *cell}})
	return nil
}

// AutoNotes tự động điền ghi chú nháp hợp lệ cho mọi ô trống.
// Nếu overwrite = false, giữ nguyên ghi chú của các ô đã có nháp.
// Toàn bộ thay đổi được gộp thành 1 thao tác duy nhất trong lịch sử Hoàn tác.
func (g *Game) AutoNotes(overwrite bool) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.status != "playing" {
		return ErrGameFinished
	}
	g.usedQuickPencil = true

	var grid sudoku.Grid
	for i, c := range g.cells {
		if c.Value >= 1 && c.Value <= 9 && !c.Wrong {
			grid[i] = uint8(c.Value)
		}
	}

	var deltas []cellDelta
	for i := 0; i < 81; i++ {
		if g.cells[i].Value != 0 {
			continue
		}
		if !overwrite && g.cells[i].Notes != 0 {
			continue
		}
		cand := int(sudoku.Candidates(&grid, i))
		if g.cells[i].Notes == cand {
			continue
		}
		before := g.cells[i]
		g.cells[i].Notes = cand
		deltas = append(deltas, cellDelta{idx: i, before: before, after: g.cells[i]})
	}

	g.pushCommand(deltas)
	return nil
}

// Erase xoá số/ghi chú của ô idx (không xoá ô đề cho sẵn).
func (g *Game) Erase(idx int) error {
	if err := validateCellIndex(idx); err != nil {
		return err
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if g.status != "playing" {
		return ErrGameFinished
	}
	cell := &g.cells[idx]
	if cell.Given {
		return ErrGivenCell
	}
	if cell.Value != 0 && !cell.Wrong {
		return ErrLockedCell
	}
	if cell.Value == 0 && cell.Notes == 0 && !cell.Wrong {
		return nil
	}

	before := *cell
	cell.Value = 0
	cell.Notes = 0
	cell.Wrong = false
	g.pushCommand([]cellDelta{{idx: idx, before: before, after: *cell}})
	return nil
}

// Undo hoàn tác thao tác gần nhất (không hoàn lại mistakes, score, combo).
func (g *Game) Undo() {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.status != "playing" || len(g.undoStack) == 0 {
		return
	}
	cmd := g.undoStack[len(g.undoStack)-1]
	g.undoStack = g.undoStack[:len(g.undoStack)-1]

	for i := len(cmd) - 1; i >= 0; i-- {
		g.cells[cmd[i].idx] = cmd[i].before
	}
	g.undoUsed++
	g.redoStack = append(g.redoStack, cmd)
}

// Redo làm lại thao tác vừa hoàn tác.
func (g *Game) Redo() {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.status != "playing" || len(g.redoStack) == 0 {
		return
	}
	cmd := g.redoStack[len(g.redoStack)-1]
	g.redoStack = g.redoStack[:len(g.redoStack)-1]

	for _, d := range cmd {
		g.cells[d.idx] = d.after
	}
	g.undoStack = append(g.undoStack, cmd)
}

// Hint trả về gợi ý từng bước dựa trên sudoku.NextStepWithCandidates (kể cả ghi chú người chơi).
func (g *Game) Hint() (HintView, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.status != "playing" {
		return HintView{}, ErrGameFinished
	}

	var wrongCells []int
	var grid sudoku.Grid
	for i, c := range g.cells {
		if c.Wrong {
			wrongCells = append(wrongCells, i)
		}
		if c.Value >= 1 && c.Value <= 9 && !c.Wrong {
			grid[i] = uint8(c.Value)
		}
	}
	if len(wrongCells) > 0 {
		return HintView{
			Technique: "wrong_cells",
			Cell:      -1,
			Highlight: wrongCells,
			Reason:    "Có số điền sai trên bảng, hãy sửa hoặc xoá trước khi dùng gợi ý.",
		}, nil
	}

	var cands [81]uint16
	for i, c := range g.cells {
		if grid[i] != 0 {
			continue
		}
		auto := sudoku.Candidates(&grid, i)
		if c.Notes != 0 {
			cands[i] = uint16(c.Notes) & auto
		} else {
			cands[i] = auto
		}
	}

	step, ok := sudoku.NextStepWithCandidates(grid, cands)
	if !ok {
		return HintView{
			Technique: "none",
			Cell:      -1,
			Reason:    "Chưa tìm được bước suy luận dễ, thử tìm ô có ít ứng viên nhất.",
		}, nil
	}

	g.hintsUsed++
	return HintView{
		Technique: step.Technique,
		Cell:      step.Cell,
		Value:     step.Value,
		Highlight: step.Highlight,
		Reason:    step.Reason,
	}, nil
}

// ApplyHint điền giúp một ô từ gợi ý, trừ hintPenalty điểm và đặt lại combo.
func (g *Game) ApplyHint(idx, n int) error {
	if err := validateCellIndex(idx); err != nil {
		return err
	}
	if err := validateDigit(n); err != nil {
		return err
	}
	g.mu.Lock()
	if g.status != "playing" {
		g.mu.Unlock()
		return ErrGameFinished
	}
	g.score -= hintPenalty
	if g.score < 0 {
		g.score = 0
	}
	g.hintsUsed++
	g.combo = 0
	g.mu.Unlock()

	return g.Place(idx, n)
}

func (g *Game) canAutoCompleteLocked() bool {
	var grid sudoku.Grid
	empty := 0
	for i, c := range g.cells {
		if c.Wrong {
			return false
		}
		if c.Value >= 1 && c.Value <= 9 {
			grid[i] = uint8(c.Value)
		} else {
			empty++
		}
	}
	if empty == 0 {
		return false
	}

	for empty > 0 {
		progressed := false
		for i := 0; i < 81; i++ {
			if grid[i] != 0 {
				continue
			}
			m := sudoku.Candidates(&grid, i)
			if m != 0 && (m&(m-1)) == 0 {
				v := 1
				for (m & (1 << v)) == 0 {
					v++
				}
				grid[i] = uint8(v)
				empty--
				progressed = true
			}
		}
		if !progressed {
			return false
		}
	}
	return true
}

// AutoComplete tự động điền nốt toàn bộ các ô còn lại khi chỉ còn Naked Single liên tiếp.
func (g *Game) AutoComplete() error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.status != "playing" {
		return ErrGameFinished
	}
	if !g.canAutoCompleteLocked() {
		return errors.New("chưa thể tự hoàn thành lúc này")
	}

	var grid sudoku.Grid
	for i, c := range g.cells {
		if c.Value >= 1 && c.Value <= 9 {
			grid[i] = uint8(c.Value)
		}
	}

	for {
		progressed := false
		for i := 0; i < 81; i++ {
			if grid[i] != 0 {
				continue
			}
			m := sudoku.Candidates(&grid, i)
			if m != 0 && (m&(m-1)) == 0 {
				v := 1
				for (m & (1 << v)) == 0 {
					v++
				}
				grid[i] = uint8(v)
				g.cells[i].Value = v
				g.cells[i].Notes = 0
				g.cells[i].Wrong = false
				g.combo++
				g.score += placeScore(g.difficulty, g.combo)
				progressed = true
			}
		}
		if !progressed {
			break
		}
	}
	if g.isBoardSolved() {
		g.status = "won"
	}
	return nil
}

const saveFileName = "save.json"

type savedGame struct {
	Version     int          `json:"version"`
	Puzzle      [81]uint8    `json:"puzzle"`
	Solution    [81]uint8    `json:"solution"`
	Cells       [81]CellView `json:"cells"`
	Difficulty  string       `json:"difficulty"`
	ShareCode   string       `json:"shareCode,omitempty"`
	Mistakes    int          `json:"mistakes"`
	MaxMistakes int          `json:"maxMistakes"`
	HintsUsed   int          `json:"hintsUsed"`
	UndoUsed    int          `json:"undoUsed"`
	Score            int          `json:"score"`
	Combo            int          `json:"combo"`
	ElapsedSec       int          `json:"elapsedSec"`
	StartedAt        string       `json:"startedAt,omitempty"`
	UsedManualPencil bool         `json:"usedManualPencil,omitempty"`
	UsedQuickPencil  bool         `json:"usedQuickPencil,omitempty"`
}

// Status trả về trạng thái hiện tại của ván ("playing" | "won" | "lost").
func (g *Game) Status() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.status
}

// ElapsedSec trả về số giây đã lưu gần nhất.
func (g *Game) ElapsedSec() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.elapsedSec
}

// Finish chốt điểm thưởng thắng, cập nhật thống kê và xoá file lưu ván dở.
func (g *Game) Finish(elapsedSec int) (FinishResult, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if elapsedSec < 0 {
		elapsedSec = 0
	}
	if g.finished {
		return FinishResult{Score: g.score, ElapsedSec: g.elapsedSec}, nil
	}
	g.elapsedSec = elapsedSec
	if g.status == "won" {
		streakNow := storage.CalculateStreak(storage.LoadHistory().Games, time.Now()).CurrentStreak
		g.score = CalculateGameScore(g.difficulty, elapsedSec, g.mistakes, g.hintsUsed, streakNow)
	}
	g.finished = true

	st := storage.LoadStats()
	diffKey := g.difficulty.String()
	ds := st.ByDiff[diffKey]
	priorWins := ds.Won
	ds.Played++
	res := FinishResult{Score: g.score, ElapsedSec: elapsedSec}

	if g.status == "won" {
		ds.Won++
		ds.TotalTime += elapsedSec
		ds.WinStreak++
		if ds.WinStreak > ds.BestStreak {
			ds.BestStreak = ds.WinStreak
		}
		if ds.BestTime == 0 || elapsedSec < ds.BestTime {
			ds.BestTime = elapsedSec
			res.NewBestTime = true
		}
		if g.score > ds.BestScore {
			ds.BestScore = g.score
			res.NewBestScore = true
		}
	} else {
		ds.WinStreak = 0
	}
	st.ByDiff[diffKey] = ds

	_ = storage.SaveStats(st)
	if g.status == "won" {
		now := time.Now()
		rec := storage.GameRecord{
			Difficulty:       diffKey,
			DurationSec:      elapsedSec,
			Score:            g.score,
			Mistakes:         g.mistakes,
			Hints:            g.hintsUsed,
			IsPerfectWin:     g.mistakes == 0 && g.hintsUsed == 0,
			CompletedAt:      now.Format(time.RFC3339),
			StartedAt:        g.startedAt,
			Puzzle:           g.puzzle.String(),
			DifficultyScore:  g.difficultyScore,
			HardestTech:      g.hardestTech,
			UsedManualPencil: g.usedManualPencil,
			UsedQuickPencil:  g.usedQuickPencil,
			NotesCorrect:     true,
			Resumed:          g.resumed,
		}
		_ = storage.AppendGameRecord(rec)
		res.NewlyUnlocked = storage.EvaluateAchievements(&storage.GameEvent{
			Record:           rec,
			NewBestTime:      res.NewBestTime,
			PriorWinsAtLevel: priorWins,
		}, now, false)
	}
	_ = storage.Remove(saveFileName)
	return res, nil
}

// Save lưu ván dở xuống đĩa (dùng package storage).
func (g *Game) Save(elapsedSec int) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.status != "playing" {
		return storage.Remove(saveFileName)
	}
	if elapsedSec >= 0 {
		g.elapsedSec = elapsedSec
	}
	sg := savedGame{
		Version:     storage.CurrentVersion,
		Puzzle:      g.puzzle,
		Solution:    g.solution,
		Cells:       g.cells,
		Difficulty:  g.difficulty.String(),
		ShareCode:   g.shareCode,
		Mistakes:    g.mistakes,
		MaxMistakes: g.maxMistakes,
		HintsUsed:   g.hintsUsed,
		UndoUsed:    g.undoUsed,
		Score:            g.score,
		Combo:            g.combo,
		ElapsedSec:       g.elapsedSec,
		StartedAt:        g.startedAt,
		UsedManualPencil: g.usedManualPencil,
		UsedQuickPencil:  g.usedQuickPencil,
	}
	return storage.WriteJSON(saveFileName, sg)
}

// HasSavedGame cho biết có ván dở đang lưu trên đĩa hay không.
func HasSavedGame() bool {
	return storage.Exists(saveFileName)
}

// DeleteSave xoá file lưu ván dở (nếu có).
func DeleteSave() error {
	return storage.Remove(saveFileName)
}

// Load đọc ván dở đã lưu.
func Load() (*Game, error) {
	var sg savedGame
	if err := storage.ReadJSON(saveFileName, &sg); err != nil {
		return nil, err
	}
	if sg.Version != storage.CurrentVersion {
		return nil, errors.New("phiên bản file lưu không tương thích")
	}
	d, err := sudoku.ParseDifficulty(sg.Difficulty)
	if err != nil {
		return nil, err
	}
	started := sg.StartedAt
	if started == "" {
		started = time.Now().Format(time.RFC3339)
	}
	return &Game{
		puzzle:           sg.Puzzle,
		solution:         sg.Solution,
		cells:            sg.Cells,
		difficulty:       d,
		shareCode:        sg.ShareCode,
		mistakes:         sg.Mistakes,
		maxMistakes:      sg.MaxMistakes,
		hintsUsed:        sg.HintsUsed,
		undoUsed:         sg.UndoUsed,
		score:            sg.Score,
		combo:            sg.Combo,
		elapsedSec:       sg.ElapsedSec,
		status:           "playing",
		autoClearNotes:   true,
		usedManualPencil: sg.UsedManualPencil,
		usedQuickPencil:  sg.UsedQuickPencil,
		resumed:          true,
		startedAt:        started,
	}, nil
}
