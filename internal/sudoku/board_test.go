package sudoku

import "testing"

const samplePuzzle = "530070000600195000098000060800060003400803001700020006060000280000419005000080079"

func TestParseRoundTrip(t *testing.T) {
	g, err := Parse(samplePuzzle)
	if err != nil {
		t.Fatal(err)
	}
	if g.String() != samplePuzzle {
		t.Fatalf("round trip lệch: %s", g.String())
	}
}

func TestPeersAndBox(t *testing.T) {
	if len(Peers(40)) != 20 {
		t.Fatalf("mỗi ô phải có 20 ô cùng hàng/cột/khối")
	}
	if Box(0) != 0 || Box(80) != 8 || Box(40) != 4 {
		t.Fatalf("Box sai")
	}
}

func TestCandidates(t *testing.T) {
	g, _ := Parse(samplePuzzle)
	// Ô idx 2 (hàng 0, cột 2) của đề mẫu chỉ có thể là 1, 2 hoặc 4.
	mask := Candidates(&g, 2)
	want := uint16(1<<1 | 1<<2 | 1<<4)
	if mask != want {
		t.Fatalf("Candidates = %b, muốn %b", mask, want)
	}
}
