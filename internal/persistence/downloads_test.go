package persistence

import (
	"testing"
	"os"
	"path/filepath"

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

func TestCompletedHistoryDeletionPersistsAndPreservesFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	file := filepath.Join(t.TempDir(), "video.mp4")
	if err := os.WriteFile(file, []byte("sample"), 0600); err != nil { t.Fatal(err) }
	db, err := Open(path)
	if err != nil { t.Fatal(err) }
	defer func(){ if db != nil { db.Close() } }()
	tasks := []downloader.Task{
		{ID:"done", Status:"completed", Revision:3, FinalPath:file, CreatedAt:"2026-11-28T00:00:00Z"},
		{ID:"failed", Status:"failed", Revision:2, CreatedAt:"2026-11-28T00:00:01Z"},
		{ID:"cancelled", Status:"cancelled", Revision:2, CreatedAt:"2026-11-28T00:00:02Z"},
	}
	for _, task := range tasks { if err:=db.SaveDownloadTask(task);err!=nil { t.Fatal(err) } }
	queue := downloader.NewQueue(1, tasks, nil, nil)
	defer queue.Close()
	ids,err:=queue.RemoveCompleted(db.DeleteDownloadTasks)
	if err!=nil || len(ids)!=1 || ids[0]!="done" { t.Fatalf("removed: %v %v",ids,err) }
	if err:=db.Close();err!=nil { t.Fatal(err) }
	db=nil
	db,err=Open(path)
	if err!=nil { t.Fatal(err) }
	got,err:=db.ListDownloadTasks()
	if err!=nil || len(got)!=2 || got[0].Status!="failed" || got[1].Status!="cancelled" { t.Fatalf("restore: %+v %v",got,err) }
	if raw,err:=os.ReadFile(file);err!=nil || string(raw)!="sample" { t.Fatalf("downloaded file changed: %v",err) }
}
