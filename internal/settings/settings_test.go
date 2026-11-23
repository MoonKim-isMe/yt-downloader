package settings

import (
	"path/filepath"
	"testing"
)

func TestDefaultIsValid(t *testing.T) {
	if _, err := Validate(Default()); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRejectsInvalidThemeAndConcurrentCount(t *testing.T) {
	tests := []AppSettings{
		{Theme: "bad", DownloadDir: filepath.Join(t.TempDir(), "downloads"), ConcurrentDownloads: 3},
		{Theme: "dark", DownloadDir: filepath.Join(t.TempDir(), "downloads"), ConcurrentDownloads: 0},
		{Theme: "dark", DownloadDir: filepath.Join(t.TempDir(), "downloads"), ConcurrentDownloads: 9},
		{Theme: "dark", DownloadDir: "relative-folder", ConcurrentDownloads: 1},
	}
	for _, tc := range tests {
		if _, err := Validate(tc); err == nil {
			t.Fatalf("accepted invalid settings: %+v", tc)
		}
	}
}
