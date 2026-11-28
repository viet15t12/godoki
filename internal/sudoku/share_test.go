package sudoku

import (
	"math"
	"testing"
)

func TestShareCodeRoundTrip(t *testing.T) {
	diffs := []Difficulty{Easy, Medium, Hard, Expert}
	seeds := []uint64{0, 1, 42, 61, 62, 1234567890, 0x9e3779b97f4a7c15, math.MaxUint64}

	for _, d := range diffs {
		for _, seed := range seeds {
			code, err := EncodeShareCode(d, seed)
			if err != nil {
				t.Fatalf("EncodeShareCode(%v, %d) error = %v", d, seed, err)
			}
			if len(code) != 13 {
				t.Fatalf("expected length 13, got %d (%q)", len(code), code)
			}
			gotD, gotSeed, err := DecodeShareCode(code)
			if err != nil {
				t.Fatalf("DecodeShareCode(%q) error = %v", code, err)
			}
			if gotD != d || gotSeed != seed {
				t.Fatalf("round-trip mismatch for %q: got (%v, %d), want (%v, %d)", code, gotD, gotSeed, d, seed)
			}
		}
	}
}

func TestDecodeShareCodeErrors(t *testing.T) {
	invalid := []string{
		"",
		"1E0000",
		"2E00000000001", // wrong version
		"1Z00000000001", // wrong difficulty
		"1E0000000000!", // invalid char
		"1EZZZZZZZZZZZ", // uint64 overflow
	}
	for _, code := range invalid {
		if _, _, err := DecodeShareCode(code); err == nil {
			t.Errorf("expected error for invalid code %q, got nil", code)
		}
	}
}

func TestGenerateWithSeedDeterministic(t *testing.T) {
	const seed uint64 = 987654321012345
	p1, s1, err := GenerateWithSeed(Medium, seed)
	if err != nil {
		t.Fatalf("GenerateWithSeed 1 error = %v", err)
	}
	p2, s2, err := GenerateWithSeed(Medium, seed)
	if err != nil {
		t.Fatalf("GenerateWithSeed 2 error = %v", err)
	}
	if p1 != p2 {
		t.Fatalf("puzzle mismatch for same seed")
	}
	if s1 != s2 {
		t.Fatalf("solution mismatch for same seed")
	}
}

