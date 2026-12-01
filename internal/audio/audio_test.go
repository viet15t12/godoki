package audio

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestBuildClipsNonSilent(t *testing.T) {
	p := newPlayer(nil)
	names := []struct {
		name string
		arg  int
	}{
		{"select", 0},
		{"place", 0},
		{"place", 3},
		{"place", 99},
		{"place", -1},
		{"note", 0},
		{"autoNotes", 0},
		{"erase", 0},
		{"undo", 0},
		{"redo", 0},
		{"toggle", 1},
		{"toggle", 0},
		{"hint", 0},
		{"wrong", 0},
		{"unitComplete", 0},
		{"digitComplete", 0},
		{"halfway", 0},
		{"win", 0},
		{"lose", 0},
		{"achievement", 0},
	}

	for _, tc := range names {
		pcm := p.clipFor(tc.name, tc.arg)
		if len(pcm) == 0 || len(pcm)%2 != 0 {
			t.Fatalf("clip %s(%d) invalid length: %d", tc.name, tc.arg, len(pcm))
		}
		var maxAbs int
		for i := 0; i < len(pcm); i += 2 {
			v := int(int16(binary.LittleEndian.Uint16(pcm[i:])))
			if v < 0 {
				v = -v
			}
			if v > maxAbs {
				maxAbs = v
			}
		}
		if maxAbs < 1000 {
			t.Errorf("clip %s(%d) peak too quiet: %d", tc.name, tc.arg, maxAbs)
		}
		if maxAbs > math.MaxInt16 {
			t.Errorf("clip %s(%d) clipped: %d", tc.name, tc.arg, maxAbs)
		}
	}

	if got := p.clipFor("unknown_sfx", 0); got != nil {
		t.Errorf("expected nil for unknown clip, got %d bytes", len(got))
	}
}

func TestPlayerUnavailableFallback(t *testing.T) {
	p := newPlayer(nil)
	if p.Available() {
		t.Fatal("expected player without backends to be unavailable")
	}
	if p.Play("select", 0) {
		t.Fatal("expected Play to return false when unavailable")
	}
}

