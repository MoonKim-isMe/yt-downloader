package downloader

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestPublishTitleOnlyFile(t *testing.T) {
	const id = "dQw4w9WgXcQ"
	for _, tc := range []struct {
		name, source, want string
		segment            *Segment
	}{
		{"video", "노래 [" + id + "].mp4", "노래.mp4", nil},
		{"mp3", "노래 [" + id + "].mp3", "노래.mp3", nil},
		{"segment", "노래 [" + id + "] [clip-60-120].mp3", "노래 [clip-60-120].mp3", &Segment{StartSeconds: 60, EndSeconds: 120}},
		{"natural title text", "노래 [" + id + "] [" + id + "].mkv", "노래 [" + id + "].mkv", nil},
		{"already named", "노래.webm", "노래.webm", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, tc.source)
			if err := os.WriteFile(source, []byte("media"), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := publishTitleOnlyFile(source, Request{VideoID: id, Segment: tc.segment})
			if err != nil || got != filepath.Join(dir, tc.want) {
				t.Fatalf("got %q, err %v", got, err)
			}
			data, err := os.ReadFile(got)
			if err != nil || string(data) != "media" {
				t.Fatalf("file content changed: %q %v", data, err)
			}
			if source != got {
				if _, err := os.Stat(source); !os.IsNotExist(err) {
					t.Fatalf("transfer filename remains: %v", err)
				}
			}
		})
	}
}

func TestPublishTitleOnlyFileCollision(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "Song.mp3")
	if err := os.WriteFile(existing, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	ids := []string{"dQw4w9WgXcQ", "M7lc1UVf-VE"}
	var wg sync.WaitGroup
	for _, id := range ids {
		source := filepath.Join(dir, "Song ["+id+"].mp3")
		if err := os.WriteFile(source, []byte(id), 0o600); err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func(id, source string) {
			defer wg.Done()
			got, err := publishTitleOnlyFile(source, Request{VideoID: id})
			if err != nil {
				t.Error(err)
				return
			}
			data, err := os.ReadFile(got)
			if err != nil || string(data) != id {
				t.Errorf("wrong media: %q %v", data, err)
			}
		}(id, source)
	}
	wg.Wait()
	data, err := os.ReadFile(existing)
	if err != nil || string(data) != "original" {
		t.Fatalf("existing file changed: %q %v", data, err)
	}
	for _, name := range []string{"Song (2).mp3", "Song (3).mp3"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
}
