package downloader

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func baseReq() Request {
	return Request{VideoID: "dQw4w9WgXcQ", Title: "Song", Mode: "video", OutputDir: filepath.Join(os.TempDir(), "yt-test"), Fragments: 2}
}
func TestValidate(t *testing.T) {
	v, err := Validate(baseReq())
	if err != nil || v.Format != "mp4" {
		t.Fatalf("%+v %v", v, err)
	}
	bad := []Request{
		{VideoID: "https://evil", Mode: "video", OutputDir: os.TempDir()},
		{VideoID: "dQw4w9WgXcQ", Mode: "bad", OutputDir: os.TempDir()},
		{VideoID: "dQw4w9WgXcQ", Mode: "video", Format: "-O", OutputDir: os.TempDir()},
		{VideoID: "dQw4w9WgXcQ", Mode: "video", OutputDir: "relative"},
		{VideoID: "dQw4w9WgXcQ", Mode: "video", OutputDir: os.TempDir(), Fragments: 3},
		{VideoID: "dQw4w9WgXcQ", Mode: "mp3", OutputDir: os.TempDir(), Segment: &Segment{StartSeconds: 10, EndSeconds: 9}},
		{VideoID: "dQw4w9WgXcQ", Mode: "mp3", OutputDir: os.TempDir(), PublishDate: "2026-02-31"},
	}
	for i, r := range bad {
		if _, err := Validate(r); err == nil {
			t.Fatalf("case %d accepted", i)
		}
	}
}
func TestBuildCommand(t *testing.T) {
	req := baseReq()
	req.Mode = "mp3"
	req.Segment = &Segment{StartSeconds: 60, EndSeconds: 120}
	req.RateLimitKiB = 512
	spec, err := BuildCommand(Tools{YTDLP: "yt-dlp", Deno: "deno", FFmpeg: "/tools/ffmpeg", FFprobe: "/tools/ffprobe"}, req)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Join(spec.Args, " ")
	for _, part := range []string{"--no-playlist", "--download-sections *00:01:00-00:02:00", "--extract-audio", "--audio-format mp3", "--limit-rate 524288", "--concurrent-fragments 2", "--js-runtimes deno:deno", "https://www.youtube.com/watch?v=dQw4w9WgXcQ"} {
		if !strings.Contains(s, part) {
			t.Errorf("missing %q in %s", part, s)
		}
	}
	if strings.Contains(s, "chzzk") || strings.Contains(s, "--cookies") {
		t.Fatal("unexpected platform-specific auth")
	}
}
func TestParseProgress(t *testing.T) {
	p, ok := ParseProgress("[download] " + progressPrefix + "downloading\t20\t100\tNA\t40.5\t2\t20.0%")
	if !ok || p.Percent != 20 || p.TotalBytes != 100 || p.SpeedBytes != 40.5 {
		t.Fatalf("%+v %v", p, ok)
	}
	if _, ok = ParseProgress("[download] 40%"); ok {
		t.Fatal("accepted unrelated output")
	}
}
func TestQueueBatchAndConcurrency(t *testing.T) {
	release := make(chan struct{})
	started := make(chan string, 3)
	runner := func(ctx context.Context, r Request, fn func(Progress)) (Result, error) {
		started <- r.VideoID
		select {
		case <-release:
			return Result{FinalPath: "done.mp4"}, nil
		case <-ctx.Done():
			return Result{}, ctx.Err()
		}
	}
	q := NewQueue(1, nil, runner, nil)
	defer q.Close()
	r := baseReq()
	r2 := r
	r2.VideoID = "abcdefghijk"
	tasks, err := q.Enqueue([]Request{r, r2})
	if err != nil || len(tasks) != 2 {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first not started")
	}
	select {
	case <-started:
		t.Fatal("concurrency exceeded")
	case <-time.After(50 * time.Millisecond):
	}
	if err = q.SetConcurrency(2); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("resize not applied")
	}
	close(release)
	deadline := time.After(time.Second)
	for {
		done := true
		for _, t := range q.List() {
			if t.Status != "completed" {
				done = false
			}
		}
		if done {
			break
		}
		select {
		case <-deadline:
			t.Fatal("task did not finish")
		case <-time.After(5 * time.Millisecond):
		}
	}
}
func TestCancelAndRetry(t *testing.T) {
	runner := func(ctx context.Context, r Request, fn func(Progress)) (Result, error) {
		<-ctx.Done()
		return Result{}, ctx.Err()
	}
	q := NewQueue(1, nil, runner, nil)
	defer q.Close()
	t1, err := q.Enqueue([]Request{baseReq()})
	if err != nil {
		t.Fatal(err)
	}
	if err := q.Cancel(t1[0].ID); err != nil {
		t.Fatal(err)
	}
	if q.List()[0].Status != "cancelled" {
		t.Fatalf("not cancelled: %+v", q.List()[0])
	}
	deadline := time.After(time.Second)
	for {
		if _, err := q.Retry(t1[0].ID); err == nil {
			break
		} else {
			select {
			case <-deadline:
				t.Fatal(err)
			case <-time.After(time.Millisecond):
			}
		}
	}
	if err := q.Cancel(t1[0].ID); err != nil {
		t.Fatal(err)
	}
}
func TestQueueRecoveredTasks(t *testing.T) {
	t1 := newTask(baseReq())
	t1.Status = "running"
	q := NewQueue(2, []Task{t1}, func(context.Context, Request, func(Progress)) (Result, error) { return Result{}, errors.New("error") }, nil)
	defer q.Close()
	got := q.List()
	if len(got) != 1 || got[0].Status != "failed" || got[0].Revision <= t1.Revision {
		t.Fatalf("%+v", got)
	}
}

func TestExecuteFakeYTDLP(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("Unix shell fake downloader")
	}
	dir := t.TempDir()
	out := filepath.Join(dir, "test video.mp4")
	if err := os.WriteFile(out, []byte("test-payload"), 0o600); err != nil {
		t.Fatal(err)
	}
	tool := filepath.Join(dir, "fake-ytdlp")
	script := "#!/bin/sh\nprintf '__YT_PROGRESS__downloading\\t10\\t20\\tNA\\t100\\t1\\t50.0%%\\n'\nprintf '__YT_FILE__%s\\n' '" + out + "'\n"
	if err := os.WriteFile(tool, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	var got Progress
	run := Execute(Tools{YTDLP: tool, Deno: "", FFmpeg: filepath.Join(dir, "ffmpeg"), FFprobe: filepath.Join(dir, "ffprobe")})
	result, err := run(context.Background(), baseReq(), func(p Progress) { got = p })
	if err != nil {
		t.Fatal(err)
	}
	if result.FinalPath != out || got.Percent != 50 {
		t.Fatalf("%+v %+v", result, got)
	}
}

func TestQueueRejectsActiveDuplicates(t *testing.T) {
	started := make(chan struct{}, 1)
	run := func(ctx context.Context, r Request, fn func(Progress)) (Result, error) {
		started <- struct{}{}
		<-ctx.Done()
		return Result{}, ctx.Err()
	}
	q := NewQueue(1, nil, run, nil)
	defer q.Close()
	tasks, err := q.Enqueue([]Request{baseReq()})
	if err != nil {
		t.Fatal(err)
	}
	<-started
	if _, err := q.Enqueue([]Request{baseReq()}); err == nil {
		t.Fatal("duplicate accepted")
	}
	if err := q.Cancel(tasks[0].ID); err != nil {
		t.Fatal(err)
	}
}

func TestValidatePlaylistName(t *testing.T) {
	req := baseReq()
	req.Mode = "mp3"
	req.PlaylistName = "  재생목록 A  "
	valid, err := Validate(req)
	if err != nil || valid.PlaylistName != "재생목록 A" {
		t.Fatalf("%+v %v", valid, err)
	}
	for _, name := range []string{strings.Repeat("가", 201), "bad\x00name"} {
		req.PlaylistName = name
		if _, err := Validate(req); err == nil {
			t.Fatal("accepted invalid playlist name")
		}
	}
}
