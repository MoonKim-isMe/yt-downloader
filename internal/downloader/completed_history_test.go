package downloader

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestRemoveCompletedPreservesOtherTasks(t *testing.T) {
	recovered := []Task{
		{ID: "done1", Status: "completed", FinalPath: "existing.mp4"},
		{ID: "failed", Status: "failed"},
		{ID: "cancelled", Status: "cancelled"},
		{ID: "done2", Status: "completed"},
	}
	q := NewQueue(1, recovered, nil, nil)
	defer q.Close()
	// Inject queued/running tasks without executing subprocesses.
	for _, status := range []string{"queued", "running"} {
		q.tasks[status] = &Task{ID: status, Status: status}
		q.requests[status] = Request{}
		q.order = append(q.order, status)
	}
	before := q.List()
	if _, err := q.RemoveCompleted(func([]string) error { return errors.New("storage failure") }); err == nil {
		t.Fatal("storage error ignored")
	}
	if !reflect.DeepEqual(q.List(), before) {
		t.Fatal("memory changed on storage error")
	}
	var persisted []string
	ids, err := q.RemoveCompleted(func(ids []string) error {
		persisted = append([]string(nil), ids...)
		return nil
	})
	want := []string{"done1", "done2"}
	if err != nil || !reflect.DeepEqual(ids, want) || !reflect.DeepEqual(persisted, want) {
		t.Fatalf("removed %v persisted %v error %v", ids, persisted, err)
	}
	for _, id := range want {
		if q.tasks[id] != nil { t.Fatal("task retained", id) }
		if _, ok := q.requests[id]; ok { t.Fatal("request retained", id) }
	}
	got := q.List()
	if len(got) != 4 || got[0].Status != "running" || got[1].Status != "queued" || got[2].Status != "cancelled" || got[3].Status != "failed" {
		t.Fatalf("other statuses not preserved: %+v", got)
	}
	ids, err = q.RemoveCompleted(func([]string) error { t.Fatal("unexpected persistence"); return nil })
	if err != nil || len(ids) != 0 { t.Fatalf("empty deletion: %v %v", ids, err) }
}

func TestRemoveCompletedBlocksStaleCallbacks(t *testing.T) {
	task := Task{ID: "done", Status: "completed", Revision: 3}
	started := make(chan struct{})
	release := make(chan struct{})
	saved := make(map[string]Task)
	q := NewQueue(1, []Task{task}, nil, func(t Task) {
		close(started)
		<-release
		saved[t.ID] = t
	})
	defer q.Close()
	go q.notify(task)
	select {
	case <-started:
	case <-time.After(2*time.Second):
		t.Fatal("notification did not start")
	}
	done := make(chan error, 1)
	go func() {
		_, err := q.RemoveCompleted(func(ids []string) error {
			for _, id := range ids { delete(saved, id) }
			return nil
		})
		done <- err
	}()
	close(release)
	select {
	case err := <-done:
		if err != nil { t.Fatal(err) }
	case <-time.After(2*time.Second):
		t.Fatal("history deletion deadlocked")
	}
	// The callback must not be invoked again, even for a delayed progress update.
	q.notify(Task{ID: task.ID, Status: "running", Revision: 2})
	if len(saved) != 0 || len(q.List()) != 0 { t.Fatal("deleted history was restored") }
}

func TestRemoveCompletedWhileDownloadRunning(t *testing.T) {
	started := make(chan struct{})
	q := NewQueue(1, []Task{{ID:"done", Status:"completed"}}, func(ctx context.Context, r Request, report func(Progress)) (Result,error) {
		close(started)
		<-ctx.Done()
		return Result{}, ctx.Err()
	}, nil)
	defer q.Close()
	request := Request{VideoID:"dQw4w9WgXcQ", Title:"Sample", Mode:"video", OutputDir:t.TempDir(), Fragments:2}
	if _,err:=q.Enqueue([]Request{request});err!=nil { t.Fatal(err) }
	select {
	case <-started:
	case <-time.After(2*time.Second):
		t.Fatal("download did not start")
	}
	ids,err:=q.RemoveCompleted(func([]string)error{return nil})
	if err!=nil || len(ids)!=1 || ids[0]!="done" { t.Fatalf("removed: %v %v",ids,err) }
	if got:=q.List();len(got)!=1 || got[0].Status!="running" { t.Fatalf("running download changed: %+v",got) }
}
