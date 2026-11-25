package persistence

import (
	"path/filepath"
	"testing"

	"github.com/MoonKim-isMe/yt-downloader/internal/playback"
)

func TestPlaybackStateReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "playback.sqlite3")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := db.LoadPlaybackState()
	if err != nil || initial.CurrentIndex != -1 {
		t.Fatalf("default state: %+v %v", initial, err)
	}
	want := playback.State{
		Queue:        []playback.Video{{ID: "dQw4w9WgXcQ", Title: "제목"}},
		CurrentIndex: 0, PositionSeconds: 12.5, RepeatMode: "all", Shuffle: true, Volume: 35,
	}
	if err := db.SavePlaybackState(want); err != nil {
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
	got, err := db.LoadPlaybackState()
	if err != nil {
		t.Fatal(err)
	}
	if got.CurrentIndex != want.CurrentIndex || got.PositionSeconds != want.PositionSeconds ||
		got.RepeatMode != want.RepeatMode || got.Queue[0] != want.Queue[0] || got.Volume != want.Volume {
		t.Fatalf("playback state mismatch: want %+v, got %+v", want, got)
	}
	if err := db.SavePlaybackState(playback.State{Queue: []playback.Video{{ID: "invalid"}}, CurrentIndex: 0, RepeatMode: "off"}); err == nil {
		t.Fatal("invalid playback state must not be saved")
	}
}

func TestDirectPlaybackStateRoundTrip(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	state := playback.Default()
	state.DirectVideo = &playback.Video{ID:"dQw4w9WgXcQ",Title:"Direct"}
	state.PositionSeconds = 27
	if err := db.SavePlaybackState(state); err != nil { t.Fatal(err) }
	got, err := db.LoadPlaybackState()
	if err != nil || got.DirectVideo == nil || *got.DirectVideo != *state.DirectVideo || got.PositionSeconds != 27 || len(got.Queue) != 0 || got.CurrentIndex != -1 {
		t.Fatalf("direct playback restore: %+v %v", got, err)
	}
}
