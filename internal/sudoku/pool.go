package sudoku

import (
	"context"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"runtime"
	"sync"
	"time"
)

// GeneratorVersion khóa phiên bản thuật toán sinh đề để đảm bảo seed ổn định.
const GeneratorVersion = 2

// PooledPuzzle là một đề đã sinh sẵn kèm thông tin chấm độ khó.
type PooledPuzzle struct {
	Puzzle          Grid
	Solution        Grid
	Seed            uint64
	Level           Difficulty
	DifficultyScore int
	HardestTech     string
	GeneratorVer    int
}

// DailySeed tính seed 64-bit ổn định cho thử thách hằng ngày theo (cấp độ, YYYY-MM-DD).
func DailySeed(d Difficulty, dateYYYYMMDD string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte("godoki:"))
	_, _ = h.Write([]byte(d.String()))
	_, _ = h.Write([]byte(":"))
	_, _ = h.Write([]byte(dateYYYYMMDD))
	return h.Sum64()
}

// GenerateDaily sinh đề cố định theo ngày và cấp độ.
func GenerateDaily(d Difficulty, dateYYYYMMDD string) (PooledPuzzle, error) {
	seed := DailySeed(d, dateYYYYMMDD)
	p, s, err := GenerateWithSeed(d, seed)
	if err != nil {
		return PooledPuzzle{}, err
	}
	gr, _ := GradeDetail(p)
	return PooledPuzzle{
		Puzzle:          p,
		Solution:        s,
		Seed:            seed,
		Level:           d,
		DifficultyScore: gr.DifficultyScore,
		HardestTech:     gr.HardestCode,
		GeneratorVer:    GeneratorVersion,
	}, nil
}

// Đề dự phòng đóng gói sẵn (mỗi đề đều đã xác minh nghiệm duy nhất) dùng khi pool rỗng và quá timeout.
var fallbackPuzzleStrings = map[Difficulty][]string{
	Easy: {
		"530070000600195000098000060800060003400803001700020006060000280000419005000080079",
		"003020600900305001001806400008102900700000008006708200002609500800203009005010300",
	},
	Medium: {
		"000000907000420180000705026100904000050000040000507009920108000034059000507000000",
		"200080300060070084030500209000105408000000000402706000301007040720040060004010003",
	},
	Hard: {
		"000000010400000000020000000000050407008000300001090000300400200050100000000806000",
		"300200000000107000706030500070009080900020004010800050009040301000702000000008006",
	},
	Expert: {
		"400000805030000000000700000020000060000080400000010000000603070500200000104000000",
		"000000000000003085001020000000507000004000100090000000500000073002010000000040009",
	},
	Master: {
		"000700000100000000000430200000000006000509000000000418000081000002000050040000300",
		"000000012000035000000600070700000300000400800100000000000120000080000040050000600",
	},
	Extreme: {
		"800000000003600000070090200050007000000045700000100030001000068008500010090000400",
		"000000000000003085001020000000507000004000100090000000500000073002010000000040009",
	},
}

// FallbackPuzzle trả về một đề dự phòng hợp lệ cho cấp d.
func FallbackPuzzle(d Difficulty) (PooledPuzzle, error) {
	list := fallbackPuzzleStrings[d]
	if len(list) == 0 {
		return PooledPuzzle{}, fmt.Errorf("không có đề dự phòng cho cấp %s", d)
	}
	raw := list[rand.IntN(len(list))]
	p, err := Parse(raw)
	if err != nil {
		return PooledPuzzle{}, err
	}
	sol, ok := Solve(p)
	if !ok {
		return PooledPuzzle{}, fmt.Errorf("đề dự phòng không giải được")
	}
	gr, _ := GradeDetail(p)
	return PooledPuzzle{
		Puzzle:          p,
		Solution:        sol,
		Seed:            rand.Uint64(),
		Level:           d,
		DifficultyScore: gr.DifficultyScore,
		HardestTech:     gr.HardestCode,
		GeneratorVer:    GeneratorVersion,
	}, nil
}

// Pool quản lý hàng đợi đề đã sinh sẵn cho cả 6 cấp độ và tự động sinh bù ở nền.
type Pool struct {
	mu       sync.Mutex
	perLevel int
	buckets  map[Difficulty][]PooledPuzzle
	notify   chan Difficulty
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	started  bool
}

// NewPool tạo một Pool giữ tối đa perLevel đề cho mỗi cấp (mặc định 6 nếu <= 0).
func NewPool(perLevel int) *Pool {
	if perLevel <= 0 {
		perLevel = 6
	}
	b := make(map[Difficulty][]PooledPuzzle, len(AllDifficulties))
	for _, d := range AllDifficulties {
		b[d] = make([]PooledPuzzle, 0, perLevel)
	}
	return &Pool{
		perLevel: perLevel,
		buckets:  b,
		notify:   make(chan Difficulty, 64),
	}
}

// Start khởi chạy các worker nền (giới hạn NumCPU-1, tối thiểu 1) để sinh bù đề.
func (p *Pool) Start() {
	p.mu.Lock()
	if p.started {
		p.mu.Unlock()
		return
	}
	p.started = true
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	p.mu.Unlock()

	workers := runtime.NumCPU() - 1
	if workers < 1 {
		workers = 1
	}
	if workers > 4 {
		workers = 4
	}

	for w := 0; w < workers; w++ {
		p.wg.Add(1)
		go p.worker(ctx)
	}
	// Kích hoạt sinh bù ban đầu cho tất cả 6 cấp.
	for _, d := range AllDifficulties {
		p.triggerRefill(d)
	}
}

// Stop dừng gọn các worker nền.
func (p *Pool) Stop() {
	p.mu.Lock()
	if !p.started {
		p.mu.Unlock()
		return
	}
	p.started = false
	cancel := p.cancel
	p.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	p.wg.Wait()
}

// Len trả về số đề hiện có sẵn trong pool cho cấp d.
func (p *Pool) Len(d Difficulty) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.buckets[d])
}

func (p *Pool) triggerRefill(d Difficulty) {
	select {
	case p.notify <- d:
	default:
	}
}

func (p *Pool) worker(ctx context.Context) {
	defer p.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case d := <-p.notify:
			for {
				if ctx.Err() != nil {
					return
				}
				if p.Len(d) >= p.perLevel {
					break
				}
				item, err := generatePooledOne(d)
				if err != nil {
					break
				}
				p.mu.Lock()
				if len(p.buckets[d]) < p.perLevel {
					p.buckets[d] = append(p.buckets[d], item)
				}
				p.mu.Unlock()
			}
		}
	}
}

func generatePooledOne(d Difficulty) (PooledPuzzle, error) {
	puz, sol, seed, err := GenerateSeeded(d)
	if err != nil {
		return PooledPuzzle{}, err
	}
	gr, _ := GradeDetail(puz)
	return PooledPuzzle{
		Puzzle:          puz,
		Solution:        sol,
		Seed:            seed,
		Level:           d,
		DifficultyScore: gr.DifficultyScore,
		HardestTech:     gr.HardestCode,
		GeneratorVer:    GeneratorVersion,
	}, nil
}

// Acquire lấy ngay 1 đề từ pool; nếu rỗng sẽ sinh tại chỗ (timeout 2 giây) rồi mới dùng đề dự phòng.
func (p *Pool) Acquire(d Difficulty) (PooledPuzzle, error) {
	if _, err := clueRangeFor(d); err != nil {
		return PooledPuzzle{}, err
	}

	p.mu.Lock()
	if n := len(p.buckets[d]); n > 0 {
		item := p.buckets[d][n-1]
		p.buckets[d] = p.buckets[d][:n-1]
		p.mu.Unlock()
		p.triggerRefill(d)
		return item, nil
	}
	p.mu.Unlock()

	p.triggerRefill(d)

	// Sinh tại chỗ với timeout 2 giây.
	type genRes struct {
		item PooledPuzzle
		err  error
	}
	ch := make(chan genRes, 1)
	go func() {
		item, err := generatePooledOne(d)
		ch <- genRes{item: item, err: err}
	}()

	select {
	case res := <-ch:
		if res.err == nil {
			return res.item, nil
		}
		return FallbackPuzzle(d)
	case <-time.After(2 * time.Second):
		return FallbackPuzzle(d)
	}
}

var (
	defaultPoolOnce sync.Once
	defaultPoolInst *Pool
)

// DefaultPool trả về Pool dùng chung toàn ứng dụng.
func DefaultPool() *Pool {
	defaultPoolOnce.Do(func() {
		defaultPoolInst = NewPool(6)
	})
	return defaultPoolInst
}
