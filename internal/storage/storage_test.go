package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAndReadJSONInDir(t *testing.T) {
	dir := t.TempDir()

	want := Settings{
		Theme:          "light",
		HighlightAreas: true,
		HighlightSame:  false,
		ShowRemaining:  true,
		Animations:     false,
		SoundEnabled:   true,
		MaxMistakes:    5,
		LightningMode:  true,
	}
	if err := WriteJSONInDir(dir, "settings.json", want); err != nil {
		t.Fatalf("WriteJSONInDir lỗi: %v", err)
	}
	if !ExistsInDir(dir, "settings.json") {
		t.Fatal("file settings.json phải tồn tại")
	}

	var got Settings
	if err := ReadJSONInDir(dir, "settings.json", &got); err != nil {
		t.Fatalf("ReadJSONInDir lỗi: %v", err)
	}
	if got != want {
		t.Fatalf("got = %+v, want = %+v", got, want)
	}

	// Không để sót file tạm sau khi ghi.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "settings.json" {
		t.Fatalf("thư mục chứa file lạ: %v", entries)
	}

	if err := RemoveInDir(dir, "settings.json"); err != nil {
		t.Fatalf("RemoveInDir lỗi: %v", err)
	}
	if ExistsInDir(dir, "settings.json") {
		t.Fatal("file đáng lẽ đã bị xoá")
	}
}

func TestReadCorruptJSON(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.json"), []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	var s Settings
	if err := ReadJSONInDir(dir, "bad.json", &s); err == nil {
		t.Fatal("mong muốn lỗi khi đọc JSON hỏng")
	}
}

func TestNormalizeTheme(t *testing.T) {
	cases := map[string]string{
		"dark":        "dark",
		"mono":        "mono",
		"mono-v2":     "mono-v2",
		"mono-dark":   "mono-dark",
		"cream":       "cream",
		"sky":         "sky",
		"navy":        "navy",
		"mint":        "mint",
		"purple-dark": "purple-dark",
		"lavender":    "lavender",
		"red":         "red",
		"pink":        "pink",
		"winter":      "winter",
		"winter-v2":   "winter-v2",
		"light":       "sky",
		"unknown":     "dark",
		"":            "dark",
	}
	for in, want := range cases {
		if got := NormalizeTheme(in); got != want {
			t.Fatalf("NormalizeTheme(%q) = %q, muốn %q", in, got, want)
		}
	}
}

func TestResetStats(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	st := NewStats()
	st.ByDiff["easy"] = DiffStats{Played: 5, Won: 4, BestTime: 120, BestScore: 1500}
	if err := SaveStats(st); err != nil {
		t.Fatalf("SaveStats lỗi: %v", err)
	}
	if got := LoadStats(); got.ByDiff["easy"].Played != 5 {
		t.Fatalf("mong muốn Played=5, nhận %d", got.ByDiff["easy"].Played)
	}

	if err := ResetStats(); err != nil {
		t.Fatalf("ResetStats lỗi: %v", err)
	}
	if got := LoadStats(); len(got.ByDiff) != 0 {
		t.Fatalf("mong muốn thống kê rỗng sau ResetStats, nhận %+v", got.ByDiff)
	}

	// Gọi lại lần nữa khi file không tồn tại cũng không được lỗi.
	if err := ResetStats(); err != nil {
		t.Fatalf("ResetStats lần 2 không được lỗi: %v", err)
	}
}
