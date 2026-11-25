package downloader

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyMP3MetadataTitleAndAlbum(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe not installed")
	}
	for _, album := range []string{"재생목록 A", ""} {
		path := filepath.Join(t.TempDir(), "sample.mp3")
		if out, err := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=0.1", "-metadata", "album=old album", path).CombinedOutput(); err != nil {
			t.Fatalf("generate sample: %v %s", err, out)
		}
		if err := ApplyMP3Metadata(context.Background(), ffmpeg, path, "영상 제목", album, "20261125"); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(ffprobe, "-v", "error", "-show_entries", "format_tags", "-of", "json", path).Output()
		if err != nil {
			t.Fatal(err)
		}
		var probe struct { Format struct { Tags map[string]string } }
		if err := json.Unmarshal(out, &probe); err != nil {
			t.Fatal(err)
		}
		tags := make(map[string]string)
		for key, value := range probe.Format.Tags {
			tags[strings.ToLower(key)] = value
		}
		if tags["title"] != "영상 제목" || tags["album"] != album || tags["date"] != "2026-11-25" {
			t.Fatalf("unexpected metadata: %+v", tags)
		}
	}
}
