package persistence

import (
	"path/filepath"
	"testing"

	"github.com/MoonKim-isMe/yt-downloader/internal/settings"
)

func TestSettingsPersistAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.sqlite3")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	value := settings.Default()
	value.Theme = "dark"
	value.ConcurrentDownloads = 4
	if err := db.SaveSettings(value); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	loaded, err := db.LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if loaded != value {
		t.Fatalf("want %+v, got %+v", value, loaded)
	}
}
