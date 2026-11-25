package persistence

import (
	"testing"
	"github.com/MoonKim-isMe/yt-downloader/internal/playback"
)

func TestLinkedPlaybackStateRoundTrip(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	p, err := db.CreatePlaylist("Linked")
	if err != nil { t.Fatal(err) }
	state := playback.Default()
	state.SourcePlaylistID = p.ID
	if err := db.SavePlaybackState(state); err != nil { t.Fatal(err) }
	saved, err := db.LoadPlaybackState()
	if err != nil || saved.SourcePlaylistID != p.ID { t.Fatalf("linked playback: %+v %v", saved, err) }
	state.SourcePlaylistID = -1
	if err := db.SavePlaybackState(state); err == nil { t.Fatal("negative link accepted") }
}
