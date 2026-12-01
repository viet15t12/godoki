// Package audio tổng hợp hiệu ứng âm thanh (SFX) thuần Go (PCM 16-bit mono 44.1kHz)
// và phát trực tiếp qua hệ thống âm thanh bản địa trên Linux (pw-play / paplay / aplay)
// để tránh lỗi WebKitGTK không phát được Web Audio API trong ứng dụng Wails.
// Không dùng CGo, không cần file âm thanh ngoài, an toàn khi build đa nền tảng.
package audio

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os/exec"
	"runtime"
	"sync"
)

const (
	sampleRate    = 44100
	masterGain    = 0.85
	maxConcurrent = 6
)

var comboNotes = []float64{523.25, 587.33, 659.25, 783.99, 880.0, 1046.5}

type toneSpec struct {
	wave       string
	freq       float64
	endFreq    float64
	delay      float64
	duration   float64
	gain       float64
	attack     float64
	filterFreq float64
}

type backend struct {
	bin  string
	args []string
}

// Player quản lý bộ đệm PCM đã tổng hợp sẵn và phát không chặn qua backend bản địa.
type Player struct {
	mu       sync.RWMutex
	backends []backend
	active   int
	clips    map[string][]byte
	sem      chan struct{}
}

var (
	defaultOnce   sync.Once
	defaultPlayer *Player
)

// Default trả về singleton Player đã khởi tạo sẵn toàn bộ clip SFX.
func Default() *Player {
	defaultOnce.Do(func() {
		defaultPlayer = newPlayer(detectBackends())
	})
	return defaultPlayer
}

func newPlayer(backends []backend) *Player {
	return &Player{
		backends: backends,
		clips:    buildClips(),
		sem:      make(chan struct{}, maxConcurrent),
	}
}

func detectBackends() []backend {
	if runtime.GOOS != "linux" {
		return nil
	}
	candidates := []struct {
		name string
		args []string
	}{
		{
			name: "pw-play",
			args: []string{"--raw", "--rate", "44100", "--channels", "1", "--format", "s16", "--latency", "20ms", "-"},
		},
		{
			name: "paplay",
			args: []string{"--raw", "--rate=44100", "--channels=1", "--format=s16le", "--latency-msec=20"},
		},
		{
			name: "aplay",
			args: []string{"-q", "-f", "S16_LE", "-r", "44100", "-c", "1", "-t", "raw", "-"},
		},
	}

	var found []backend
	for _, c := range candidates {
		if path, err := exec.LookPath(c.name); err == nil {
			found = append(found, backend{bin: path, args: c.args})
		}
	}
	return found
}

// Available trả về true nếu nền tảng hiện tại có backend phát âm thanh bản địa.
func (p *Player) Available() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.backends) > 0
}

// Play phát hiệu ứng âm thanh theo tên không chặn UI.
// Trả về true nếu backend bản địa khả dụng và đã tiếp nhận yêu cầu.
func (p *Player) Play(name string, arg int) bool {
	if !p.Available() {
		return false
	}
	pcm := p.clipFor(name, arg)
	if len(pcm) == 0 {
		return true
	}

	select {
	case p.sem <- struct{}{}:
	default:
		// Quá nhiều âm thanh cùng lúc — bỏ qua để tránh nghẽn tiến trình.
		return true
	}

	go func() {
		defer func() { <-p.sem }()
		p.playPCM(pcm)
	}()
	return true
}

func (p *Player) clipFor(name string, arg int) []byte {
	switch name {
	case "place":
		idx := arg
		if idx < 0 {
			idx = 0
		}
		if idx >= len(comboNotes) {
			idx = len(comboNotes) - 1
		}
		return p.clips[fmt.Sprintf("place:%d", idx)]
	case "toggle":
		if arg != 0 {
			return p.clips["toggle:1"]
		}
		return p.clips["toggle:0"]
	default:
		return p.clips[name]
	}
}

func (p *Player) playPCM(pcm []byte) {
	p.mu.RLock()
	if len(p.backends) == 0 {
		p.mu.RUnlock()
		return
	}
	startIdx := p.active
	backends := make([]backend, len(p.backends))
	copy(backends, p.backends)
	p.mu.RUnlock()

	for offset := 0; offset < len(backends); offset++ {
		idx := (startIdx + offset) % len(backends)
		b := backends[idx]
		cmd := exec.Command(b.bin, b.args...)
		cmd.Stdin = bytes.NewReader(pcm)
		if err := cmd.Run(); err == nil {
			if idx != startIdx {
				p.mu.Lock()
				p.active = idx
				p.mu.Unlock()
			}
			return
		}
	}
}

func buildClips() map[string][]byte {
	clips := make(map[string][]byte, 24)

	clips["select"] = renderTones([]toneSpec{
		{wave: "triangle", freq: 520, endFreq: 380, duration: 0.05, gain: 0.24, attack: 0.005, filterFreq: 1800},
	})

	for i, root := range comboNotes {
		clips[fmt.Sprintf("place:%d", i)] = renderTones([]toneSpec{
			{wave: "sine", freq: root, endFreq: root * 1.015, duration: 0.14, gain: 0.34, attack: 0.006},
			{wave: "triangle", freq: root * 2, duration: 0.08, gain: 0.12, attack: 0.005, filterFreq: 2800},
		})
	}

	clips["note"] = renderTones([]toneSpec{
		{wave: "sine", freq: 920, endFreq: 700, duration: 0.055, gain: 0.24, attack: 0.004},
	})

	clips["autoNotes"] = renderTones([]toneSpec{
		{wave: "sine", freq: 659.25, delay: 0, duration: 0.1, gain: 0.26},
		{wave: "sine", freq: 783.99, delay: 0.045, duration: 0.1, gain: 0.26},
		{wave: "sine", freq: 987.77, delay: 0.09, duration: 0.1, gain: 0.26},
	})

	clips["erase"] = renderTones([]toneSpec{
		{wave: "triangle", freq: 340, endFreq: 185, duration: 0.085, gain: 0.28, filterFreq: 1200},
	})

	clips["undo"] = renderTones([]toneSpec{
		{wave: "sine", freq: 440, endFreq: 330, duration: 0.09, gain: 0.26},
	})

	clips["redo"] = renderTones([]toneSpec{
		{wave: "sine", freq: 350, endFreq: 466.16, duration: 0.09, gain: 0.26},
	})

	clips["toggle:1"] = renderTones([]toneSpec{
		{wave: "sine", freq: 460, endFreq: 660, duration: 0.08, gain: 0.28},
	})
	clips["toggle:0"] = renderTones([]toneSpec{
		{wave: "sine", freq: 520, endFreq: 360, duration: 0.08, gain: 0.28},
	})

	clips["hint"] = renderTones([]toneSpec{
		{wave: "sine", freq: 659.25, delay: 0, duration: 0.13, gain: 0.28},
		{wave: "sine", freq: 987.77, delay: 0.07, duration: 0.18, gain: 0.30},
	})

	clips["wrong"] = renderTones([]toneSpec{
		{wave: "sawtooth", freq: 185, endFreq: 145, delay: 0, duration: 0.13, gain: 0.34, filterFreq: 540},
		{wave: "triangle", freq: 145, endFreq: 118, delay: 0.1, duration: 0.16, gain: 0.36, filterFreq: 460},
	})

	clips["unitComplete"] = renderTones([]toneSpec{
		{wave: "sine", freq: 523.25, delay: 0, duration: 0.19, gain: 0.30},
		{wave: "triangle", freq: 1046.5, delay: 0, duration: 0.11, gain: 0.10, filterFreq: 2800},
		{wave: "sine", freq: 659.25, delay: 0.065, duration: 0.19, gain: 0.30},
		{wave: "triangle", freq: 1318.5, delay: 0.065, duration: 0.11, gain: 0.10, filterFreq: 2800},
		{wave: "sine", freq: 783.99, delay: 0.13, duration: 0.19, gain: 0.30},
		{wave: "triangle", freq: 1567.98, delay: 0.13, duration: 0.11, gain: 0.10, filterFreq: 2800},
	})

	clips["digitComplete"] = renderTones([]toneSpec{
		{wave: "sine", freq: 783.99, delay: 0, duration: 0.22, gain: 0.32},
		{wave: "sine", freq: 1046.5, delay: 0.075, duration: 0.22, gain: 0.32},
	})

	clips["halfway"] = renderTones([]toneSpec{
		{wave: "sine", freq: 587.33, delay: 0, duration: 0.2, gain: 0.28},
		{wave: "sine", freq: 739.99, delay: 0.075, duration: 0.2, gain: 0.28},
		{wave: "sine", freq: 880.0, delay: 0.15, duration: 0.2, gain: 0.28},
	})

	clips["win"] = renderTones([]toneSpec{
		{wave: "sine", freq: 523.25, delay: 0, duration: 0.26, gain: 0.30},
		{wave: "triangle", freq: 784.875, delay: 0, duration: 0.14, gain: 0.09, filterFreq: 3000},
		{wave: "sine", freq: 659.25, delay: 0.085, duration: 0.26, gain: 0.30},
		{wave: "triangle", freq: 988.875, delay: 0.085, duration: 0.14, gain: 0.09, filterFreq: 3000},
		{wave: "sine", freq: 783.99, delay: 0.17, duration: 0.26, gain: 0.30},
		{wave: "triangle", freq: 1175.985, delay: 0.17, duration: 0.14, gain: 0.09, filterFreq: 3000},
		{wave: "sine", freq: 987.77, delay: 0.255, duration: 0.26, gain: 0.30},
		{wave: "triangle", freq: 1481.655, delay: 0.255, duration: 0.14, gain: 0.09, filterFreq: 3000},
		{wave: "sine", freq: 1046.5, delay: 0.34, duration: 0.6, gain: 0.34},
		{wave: "triangle", freq: 1569.75, delay: 0.34, duration: 0.34, gain: 0.09, filterFreq: 3000},
		{wave: "sine", freq: 523.25, delay: 0.34, duration: 0.55, gain: 0.22},
		{wave: "sine", freq: 783.99, delay: 0.34, duration: 0.55, gain: 0.20},
	})

	clips["lose"] = renderTones([]toneSpec{
		{wave: "triangle", freq: 329.63, delay: 0, duration: 0.2, gain: 0.32, filterFreq: 1000},
		{wave: "triangle", freq: 293.66, delay: 0.11, duration: 0.2, gain: 0.32, filterFreq: 1000},
		{wave: "triangle", freq: 261.63, delay: 0.22, duration: 0.2, gain: 0.32, filterFreq: 1000},
		{wave: "triangle", freq: 220.0, delay: 0.33, duration: 0.42, gain: 0.32, filterFreq: 1000},
	})

	clips["achievement"] = renderTones([]toneSpec{
		{wave: "sine", freq: 880.0, delay: 0, duration: 0.24, gain: 0.30},
		{wave: "sine", freq: 1108.73, delay: 0.075, duration: 0.24, gain: 0.30},
		{wave: "sine", freq: 1318.51, delay: 0.15, duration: 0.24, gain: 0.30},
	})

	return clips
}

func renderTones(tones []toneSpec) []byte {
	var totalSec float64
	for _, t := range tones {
		end := t.delay + t.duration + 0.015
		if end > totalSec {
			totalSec = end
		}
	}
	numSamples := int(math.Ceil(totalSec * sampleRate))
	if numSamples <= 0 {
		return nil
	}

	mix := make([]float64, numSamples)
	const dt = 1.0 / sampleRate

	for _, t := range tones {
		startIdx := int(math.Round(t.delay * sampleRate))
		durSamples := int(math.Round(t.duration * sampleRate))
		if durSamples <= 0 || startIdx >= numSamples {
			continue
		}

		attack := t.attack
		if attack <= 0 {
			attack = 0.008
		}
		if maxAtk := t.duration * 0.35; attack > maxAtk {
			attack = maxAtk
		}
		decayDur := t.duration - attack
		if decayDur < 0.001 {
			decayDur = 0.001
		}

		endFreq := t.endFreq
		if endFreq <= 0 {
			endFreq = t.freq
		}
		ratio := endFreq / t.freq

		var lpAlpha float64
		if t.filterFreq > 0 {
			rc := 1.0 / (2.0 * math.Pi * t.filterFreq)
			lpAlpha = dt / (rc + dt)
		}

		var phase float64
		var lpState float64
		const tailFade = 0.004

		for i := 0; i < durSamples; i++ {
			pos := startIdx + i
			if pos >= numSamples {
				break
			}
			sec := float64(i) * dt
			u := float64(i) / float64(durSamples)

			freq := t.freq
			if ratio != 1 {
				freq = t.freq * math.Pow(ratio, u)
			}
			phase += 2.0 * math.Pi * freq * dt

			var sample float64
			switch t.wave {
			case "triangle":
				p := math.Mod(phase, 2.0*math.Pi) / (2.0 * math.Pi)
				sample = 4.0*math.Abs(p-0.5) - 1.0
			case "sawtooth":
				p := math.Mod(phase, 2.0*math.Pi) / (2.0 * math.Pi)
				sample = 2.0*p - 1.0
			default:
				sample = math.Sin(phase)
			}

			if lpAlpha > 0 {
				lpState += lpAlpha * (sample - lpState)
				sample = lpState
			}

			var env float64
			if sec < attack {
				env = t.gain * (sec / attack)
			} else {
				env = t.gain * math.Exp(-5.5*(sec-attack)/decayDur)
			}
			if rem := t.duration - sec; rem < tailFade {
				env *= rem / tailFade
			}

			mix[pos] += sample * env
		}
	}

	out := make([]byte, numSamples*2)
	for i, v := range mix {
		s := v * masterGain
		if s > 0.98 {
			s = 0.98
		} else if s < -0.98 {
			s = -0.98
		}
		binary.LittleEndian.PutUint16(out[i*2:], uint16(int16(math.Round(s*32767.0))))
	}
	return out
}

