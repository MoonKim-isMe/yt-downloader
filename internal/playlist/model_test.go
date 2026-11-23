package playlist

import (
	"strings"
	"testing"
)

func TestParseSourceURL(t *testing.T) {
	for _, input := range []string{
		"https://www.youtube.com/playlist?list=PL1234567890123",
		"https://music.youtube.com/playlist?list=PL1234567890123",
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=PL1234567890123",
	} {
		got, id, err := ParseSourceURL(input)
		if err != nil || id != "PL1234567890123" || got != "https://www.youtube.com/playlist?list=PL1234567890123" {
			t.Fatalf("%q = %q %q %v", input, got, id, err)
		}
	}
	for _, input := range []string{
		"https://www.youtube.com.evil.example/playlist?list=PL1234567890123",
		"file:///playlist?list=PL1234567890123",
		"https://youtube.com:1234/playlist?list=PL1234567890123",
		"https://www.youtube.com/playlist?list=bad",
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
	} {
		if _, _, err := ParseSourceURL(input); err == nil {
			t.Fatalf("accepted %q", input)
		}
	}
}

func TestDecodePreview(t *testing.T) {
	raw := `{"id":"PL1234567890123","title":"Test Playlist","entries":[{"id":"dQw4w9WgXcQ","title":"First"},{"id":"dQw4w9WgXcQ","title":"Duplicate"},{"id":"XXXXXXXXXXX","title":"Second"},{"id":"bad","title":"Invalid"},{"id":"M7lc1UVf-VE"}]}`
	result, err := DecodePreview([]byte(raw), "https://www.youtube.com/playlist?list=PL1234567890123", "PL1234567890123")
	if err != nil || len(result.Videos) != 3 || result.Skipped != 2 || result.Videos[2].Title != "M7lc1UVf-VE" {
		t.Fatalf("unexpected result: %+v %v", result, err)
	}
	if _, err := DecodePreview([]byte(`{"id":"dQw4w9WgXcQ"}`), "", ""); err == nil {
		t.Fatal("single video should not be allowed")
	}
	if _, err := NormalizeName(strings.Repeat("a", 101)); err == nil {
		t.Fatal("too long name allowed")
	}
}

func TestNormalizePreviewRejectsSpoofedSource(t *testing.T) {
	p := Preview{Name: "x", SourceURL: "https://www.youtube.com/playlist?list=PL1234567890123", SourceID: "PLnotmatching12345", Videos: []Video{{ID: "dQw4w9WgXcQ"}}}
	if _, err := NormalizePreview(p); err == nil {
		t.Fatal("source mismatch allowed")
	}
}

func TestVideoLimitsAndImportDeduplication(t *testing.T) {
	if _, err := NormalizeVideo(Video{ID: "short"}); err == nil {
		t.Fatal("invalid video accepted")
	}
	if _, err := NormalizeVideo(Video{ID: "dQw4w9WgXcQ", Title: strings.Repeat("x", 201)}); err == nil {
		t.Fatal("long title accepted")
	}
	preview := Preview{
		Name: "Imported", SourceID: "PL1234567890123", SourceURL: "https://music.youtube.com/playlist?list=PL1234567890123",
		Videos: []Video{{ID: "dQw4w9WgXcQ", Title: "Track"}, {ID: "dQw4w9WgXcQ", Title: "Duplicate"}},
	}
	result, err := NormalizePreview(preview)
	if err != nil || len(result.Videos) != 1 || result.SourceURL != "https://www.youtube.com/playlist?list=PL1234567890123" {
		t.Fatalf("unexpected dedupe: %+v %v", result, err)
	}
}
