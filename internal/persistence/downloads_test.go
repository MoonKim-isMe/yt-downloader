package persistence

import (
	"testing"

	"github.com/MoonKim-isMe/yt-downloader/internal/downloader"
)

func TestDownloadTaskRevisionAndRestore(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	first := downloader.Task{ID: "test-01", Status: "running", Revision: 4, CreatedAt: "2026-11-23T10:00:00Z"}
	if err := db.SaveDownloadTask(first); err != nil {
		t.Fatal(err)
	}
	old := first
	old.Revision = 2
	old.Status = "queued"
	if err := db.SaveDownloadTask(old); err != nil {
		t.Fatal(err)
	}
	tasks, err := db.ListDownloadTasks()
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Status != "running" {
		t.Fatalf("stale update overwritten: %+v", tasks)
	}
	if err := db.DeleteDownloadTasks([]string{first.ID}); err != nil {
		t.Fatal(err)
	}
	tasks, err = db.ListDownloadTasks()
	if err != nil || len(tasks) != 0 {
		t.Fatalf("delete %+v %v", tasks, err)
	}
}
