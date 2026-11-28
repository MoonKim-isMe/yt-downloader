package downloader

import (
	"context"
	"testing"
	"time"
)

func TestTransferOptionsApply(t *testing.T) {
	segment:=&Segment{StartSeconds:1,EndSeconds:30}
	req:=Request{VideoID:"dQw4w9WgXcQ",Mode:"video",Format:"mkv",Title:"Sample",OutputDir:t.TempDir(),Segment:segment,Fragments:8,RateLimitKiB:512,ProfileID:"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
	off:=TransferOptions{Fragments:4,RateLimitKiB:1024}
	got:=off.Apply(req)
	if got.ProfileID!="" || got.Fragments!=4 || got.RateLimitKiB!=1024 || got.Format!="mkv" || got.Segment!=segment || got.VideoID!=req.VideoID || got.OutputDir!=req.OutputDir || got.Title!=req.Title { t.Fatalf("unexpected result: %+v",got) }
	on:=TransferOptions{ProfileID:"00000000000000000000000000000000",Fragments:2}
	got=on.Apply(got)
	if got.ProfileID!=on.ProfileID || got.Fragments!=2 || got.RateLimitKiB!=0 { t.Fatalf("settings not applied: %+v",got) }
}

func TestRetryWithTransferOptions(t *testing.T) {
	req:=Request{VideoID:"dQw4w9WgXcQ",Mode:"mp3",Format:"mp3",Title:"Sample",PlaylistName:"Album",OutputDir:t.TempDir(),Fragments:2,ProfileID:"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
	task:=newTask(req)
	task.Status="failed"
	received:=make(chan Request,1)
	q:=NewQueue(1,[]Task{task},func(ctx context.Context,r Request,report func(Progress))(Result,error) {
		received<-r
		return Result{},nil
	},nil)
	defer q.Close()
	if _,err:=q.RetryWithTransferOptions(task.ID,TransferOptions{Fragments:3});err==nil { t.Fatal("invalid options accepted") }
	options:=TransferOptions{Fragments:8,RateLimitKiB:2048}
	got,err:=q.RetryWithTransferOptions(task.ID,options)
	if err!=nil { t.Fatal(err) }
	want:=options.Apply(req)
	if got.Request!=want { t.Fatalf("retry task has stale settings: %+v",got.Request) }
	select {
	case request:=<-received:
		if request!=want { t.Fatalf("runner received stale settings: %+v",request) }
	case <-time.After(2*time.Second):
		t.Fatal("runner did not start")
	}
}

func TestNewDownloadUsesGlobalVODFormat(t *testing.T) {
	options := TransferOptions{VODOutputFormat: "webm", Fragments: 4}
	video := Request{Mode: "video", Format: "mp4"}
	if got := options.ApplyNew(video); got.Format != "webm" || got.Fragments != 4 { t.Fatalf("new VOD: %+v", got) }
	if got := options.Apply(video); got.Format != "mp4" { t.Fatalf("retry changed format: %+v", got) }
	audio := Request{Mode: "mp3", Format: "mp3", PlaylistName: "Album"}
	if got := options.ApplyNew(audio); got.Format != "mp3" || got.PlaylistName != "Album" { t.Fatalf("MP3: %+v", got) }
}
