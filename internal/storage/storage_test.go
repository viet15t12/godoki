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
		"cream":       "cream",
		"sky":         "sky",
		"navy":        "navy",
		"mint":        "mint",
		"purple-dark": "purple-dark",
		"lavender":    "lavender",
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
