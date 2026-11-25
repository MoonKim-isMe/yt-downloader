package persistence

import (
	"path/filepath"
	"testing"

	"github.com/MoonKim-isMe/yt-downloader/internal/playlist"
)

func TestPlaylistsCRUDAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "playlists.sqlite")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := db.CreatePlaylist(" 첫 목록 ")
	if err != nil || p.Name != "첫 목록" {
		t.Fatalf("create: %+v %v", p, err)
	}
	p, err = db.AddPlaylistVideos(p.ID, []playlist.Video{{ID: "dQw4w9WgXcQ", Title: "First"}, {ID: "M7lc1UVf-VE", Title: "Second"}})
	if err != nil || len(p.Items) != 2 {
		t.Fatalf("add: %+v %v", p, err)
	}
	// Duplicates never create additional entries.
	p, err = db.AddPlaylistVideos(p.ID, []playlist.Video{{ID: "dQw4w9WgXcQ", Title: "Duplicate"}})
	if err != nil || len(p.Items) != 2 {
		t.Fatalf("duplicates: %+v %v", p, err)
	}
	p, err = db.ReorderPlaylist(p.ID, []int64{p.Items[1].ID, p.Items[0].ID})
	if err != nil || p.Items[0].VideoID != "M7lc1UVf-VE" {
		t.Fatalf("reorder: %+v %v", p, err)
	}
	if _, err = db.ReorderPlaylist(p.ID, []int64{p.Items[0].ID, p.Items[0].ID}); err == nil {
		t.Fatal("duplicates accepted")
	}
	if err = db.SaveSelectedPlaylistID(p.ID); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	items, err := db.ListPlaylists()
	if err != nil || len(items) != 1 || items[0].Items[0].VideoID != "M7lc1UVf-VE" {
		t.Fatalf("restore: %+v %v", items, err)
	}
	selected, err := db.LoadSelectedPlaylistID()
	if err != nil || selected != p.ID {
		t.Fatalf("selected: %d %v", selected, err)
	}
	p, err = db.RemovePlaylistVideo(p.ID, p.Items[0].ID)
	if err != nil || len(p.Items) != 1 {
		t.Fatalf("remove: %+v %v", p, err)
	}
	p, err = db.RenamePlaylist(p.ID, "Renamed")
	if err != nil || p.Name != "Renamed" {
		t.Fatalf("rename: %+v %v", p, err)
	}
	if err = db.DeletePlaylist(p.ID); err != nil {
		t.Fatal(err)
	}
	selected, err = db.LoadSelectedPlaylistID()
	if err != nil || selected != 0 {
		t.Fatalf("deleted selection: %d %v", selected, err)
	}
}

func TestImportedPlaylistAndRollback(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	input := playlist.Preview{Name: "Imported", SourceID: "PL1234567890123", SourceURL: "https://www.youtube.com/playlist?list=PL1234567890123", Videos: []playlist.Video{{ID: "dQw4w9WgXcQ", Title: "one"}}}
	created, err := db.ImportPlaylist(input)
	if err != nil || created.SourceID != "PL1234567890123" || len(created.Items) != 1 {
		t.Fatalf("import: %+v %v", created, err)
	}
	_, err = db.AddPlaylistVideos(created.ID, []playlist.Video{{ID: "bad"}})
	if err == nil {
		t.Fatal("bad video accepted")
	}
	got, err := db.ListPlaylists()
	if err != nil || len(got[0].Items) != 1 {
		t.Fatalf("rollback: %+v %v", got, err)
	}
}

func TestPlaylistReorderValidationDoesNotChangeItems(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p, err := db.CreatePlaylist("A")
	if err != nil {
		t.Fatal(err)
	}
	p, err = db.AddPlaylistVideos(p.ID, []playlist.Video{{ID: "dQw4w9WgXcQ"}, {ID: "M7lc1UVf-VE"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ReorderPlaylist(p.ID, []int64{p.Items[0].ID, 999}); err == nil {
		t.Fatal("unknown ID allowed")
	}
	actual, err := db.ListPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	if actual[0].Items[0].ID != p.Items[0].ID || actual[0].Items[1].ID != p.Items[1].ID {
		t.Fatal("invalid move changed persisted order")
	}
}

func TestCreatePlaylistFromQueue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "queue.sqlite")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if db != nil {
			_ = db.Close()
		}
	}()
	videos := []playlist.Video{
		{ID: "M7lc1UVf-VE", Title: "First"},
		{ID: "dQw4w9WgXcQ", Title: "Second"},
		{ID: "M7lc1UVf-VE", Title: "Duplicate"},
	}
	saved, err := db.CreatePlaylistFromQueue(" Queue ", videos)
	if err != nil || saved.Name != "Queue" || saved.SourceID != "" || len(saved.Items) != 2 ||
		saved.Items[0].VideoID != videos[0].ID || saved.Items[0].Title != "First" || saved.Items[1].VideoID != videos[1].ID {
		t.Fatalf("save queue: %+v %v", saved, err)
	}
	if _, err = db.CreatePlaylistFromQueue("Invalid", []playlist.Video{videos[0], {ID: "bad"}}); err == nil {
		t.Fatal("invalid video accepted")
	}
	if _, err = db.CreatePlaylistFromQueue("Empty", nil); err == nil {
		t.Fatal("empty queue accepted")
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	lists, err := db.ListPlaylists()
	if err != nil || len(lists) != 1 || len(lists[0].Items) != 2 || lists[0].Items[0].VideoID != videos[0].ID {
		t.Fatalf("restore queue: %+v %v", lists, err)
	}
}

func TestUpdatePlaylistFromQueue(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	a := playlist.Video{ID: "dQw4w9WgXcQ", Title: "A"}
	b := playlist.Video{ID: "M7lc1UVf-VE", Title: "B"}
	c := playlist.Video{ID: "AAAAAAAAAAA", Title: "C"}
	d := playlist.Video{ID: "BBBBBBBBBBB", Title: "D"}
	original, err := db.ImportPlaylist(playlist.Preview{Name: "Original", SourceID: "PL1234567890123", SourceURL: "https://www.youtube.com/playlist?list=PL1234567890123", Videos: []playlist.Video{a,b,c}})
	if err != nil { t.Fatal(err) }
	updated, err := db.UpdatePlaylistFromQueue(original.ID, []playlist.Video{c,a,d,c})
	if err != nil { t.Fatal(err) }
	if updated.ID != original.ID || updated.Name != original.Name || updated.SourceID != original.SourceID || updated.SourceURL != original.SourceURL || updated.CreatedAt != original.CreatedAt || len(updated.Items)!=3 ||
		updated.Items[0].ID != original.Items[2].ID || updated.Items[1].ID != original.Items[0].ID || updated.Items[2].VideoID != d.ID {
		t.Fatalf("unexpected update: %+v", updated)
	}
	if _,err = db.UpdatePlaylistFromQueue(original.ID, []playlist.Video{a,{ID:"bad"}}); err == nil { t.Fatal("invalid item accepted") }
	copyList,err := db.CreatePlaylistFromQueue("Copy", []playlist.Video{c,a,d})
	if err != nil { t.Fatal(err) }
	if _,err = db.UpdatePlaylistFromQueue(copyList.ID, []playlist.Video{a}); err != nil { t.Fatal(err) }
	reloaded,err := db.getPlaylist(original.ID)
	if err != nil || len(reloaded.Items)!=3 || reloaded.Items[0].VideoID!=c.ID { t.Fatalf("original modified: %+v %v", reloaded,err) }
	if _,err = db.UpdatePlaylistFromQueue(99999, []playlist.Video{a}); err == nil { t.Fatal("missing list accepted") }
	empty,err := db.UpdatePlaylistFromQueue(copyList.ID, nil)
	if err != nil || len(empty.Items)!=0 { t.Fatalf("empty update: %+v %v", empty,err) }
}
