package downloader

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxBatch = 500
	MaxTasks = 1500
)

var videoIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
var datePattern = regexp.MustCompile(`^(\d{4})-?(\d{2})-?(\d{2})$`)

type Segment struct {
	StartSeconds int64 `json:"startSeconds"`
	EndSeconds   int64 `json:"endSeconds"`
}

type Request struct {
	VideoID      string   `json:"videoId"`
	ProfileID    string   `json:"profileId,omitempty"`
	Title        string   `json:"title,omitempty"`
	PlaylistName string   `json:"playlistName,omitempty"`
	PublishDate  string   `json:"publishDate,omitempty"`
	Mode         string   `json:"mode"`             // video | mp3
	Format       string   `json:"format,omitempty"` // mp4 | mkv | webm
	OutputDir    string   `json:"outputDir"`
	Fragments    int      `json:"fragments"`              // 1 | 2 | 4 | 8
	RateLimitKiB int64    `json:"rateLimitKiB,omitempty"` // 0: unlimited
	Segment      *Segment `json:"segment,omitempty"`
}

// TransferOptions are the application-controlled settings for a new attempt.
// They do not change the selected video, format, segment or output folder.
type TransferOptions struct {
	VODOutputFormat string
	ProfileID string
	Fragments int
	RateLimitKiB int64
}

func (o TransferOptions) Apply(req Request) Request {
	req.ProfileID = o.ProfileID
	req.Fragments = o.Fragments
	req.RateLimitKiB = o.RateLimitKiB
	return req
}

// ApplyNew uses the global VOD output format only for a newly registered job.
// Retrying an existing job preserves its original format and output identity.
func (o TransferOptions) ApplyNew(req Request) Request {
	req = o.Apply(req)
	if req.Mode == "video" {
		req.Format = o.VODOutputFormat
	} else if req.Mode == "mp3" {
		req.Format = "mp3"
	}
	return req
}

// Validate prevents arbitrary URLs, yt-dlp options, and filenames from being
// constructed from untrusted UI fields. All downloads remain YouTube-only.
func Validate(req Request) (Request, error) {
	req.VideoID = strings.TrimSpace(req.VideoID)
	if !videoIDPattern.MatchString(req.VideoID) {
		return Request{}, errors.New("YouTube 영상 ID가 올바르지 않습니다")
	}
	req.ProfileID = strings.TrimSpace(req.ProfileID)
    if req.ProfileID != "" {
        if len(req.ProfileID) != 32 {
            return Request{}, errors.New("인증 프로필 ID가 올바르지 않습니다")
        }
        if _, err := hex.DecodeString(req.ProfileID); err != nil {
            return Request{}, errors.New("인증 프로필 ID가 올바르지 않습니다")
        }
    }
	req.Title = strings.TrimSpace(req.Title)
	if utf8.RuneCountInString(req.Title) > 200 {
		return Request{}, errors.New("영상 제목이 너무 깁니다")
	}
	req.PlaylistName = strings.TrimSpace(req.PlaylistName)
	if utf8.RuneCountInString(req.PlaylistName) > 200 || strings.ContainsRune(req.PlaylistName, '\x00') {
		return Request{}, errors.New("재생목록 이름이 올바르지 않습니다")
	}
	req.PublishDate = strings.TrimSpace(req.PublishDate)
	if req.PublishDate != "" {
		m := datePattern.FindStringSubmatch(req.PublishDate)
		if m == nil {
			return Request{}, errors.New("게시일은 YYYY-MM-DD 또는 YYYYMMDD 형식이어야 합니다")
		}
		t, err := time.Parse("2006-01-02", m[1]+"-"+m[2]+"-"+m[3])
		if err != nil {
			return Request{}, errors.New("게시일 값이 올바르지 않습니다")
		}
		req.PublishDate = t.Format("2006-01-02")
	}
	if req.Mode != "video" && req.Mode != "mp3" {
		return Request{}, errors.New("다운로드 형식은 영상 또는 MP3여야 합니다")
	}
	if req.Mode == "video" {
		if req.Format == "" {
			req.Format = "mp4"
		}
		if req.Format != "mp4" && req.Format != "mkv" && req.Format != "webm" {
			return Request{}, errors.New("지원하지 않는 출력 형식입니다")
		}
	} else {
		req.Format = "mp3"
	}
	req.OutputDir = strings.TrimSpace(req.OutputDir)
	if req.OutputDir == "" || !filepath.IsAbs(req.OutputDir) || strings.ContainsRune(req.OutputDir, '\x00') {
		return Request{}, errors.New("저장 폴더는 유효한 절대 경로여야 합니다")
	}
	req.OutputDir = filepath.Clean(req.OutputDir)
	if req.Fragments == 0 {
		req.Fragments = 2
	}
	if req.Fragments != 1 && req.Fragments != 2 && req.Fragments != 4 && req.Fragments != 8 {
		return Request{}, errors.New("분할 가속은 1, 2, 4, 8 중 하나여야 합니다")
	}
	if req.RateLimitKiB < 0 || req.RateLimitKiB > 1024*1024 {
		return Request{}, errors.New("속도 제한은 0~1048576 KiB/s 범위여야 합니다")
	}
	if req.Segment != nil && (req.Segment.StartSeconds < 0 || req.Segment.EndSeconds <= req.Segment.StartSeconds || req.Segment.EndSeconds > 86400*24) {
		return Request{}, errors.New("구간 시작·종료 시간이 올바르지 않습니다")
	}
	return req, nil
}

type Progress struct {
	Percent         float64 `json:"percent"`
	DownloadedBytes int64   `json:"downloadedBytes"`
	TotalBytes      int64   `json:"totalBytes"`
	SpeedBytes      float64 `json:"speedBytes"`
	ETASeconds      int64   `json:"etaSeconds"`
}

type Task struct {
	ID        string   `json:"id"`
	Request   Request  `json:"request"`
	Status    string   `json:"status"` // queued running completed failed cancelled
	Progress  Progress `json:"progress"`
	FinalPath string   `json:"finalPath,omitempty"`
	Error     string   `json:"error,omitempty"`
	ErrorCode string   `json:"errorCode,omitempty"`
	CreatedAt string   `json:"createdAt"`
	UpdatedAt string   `json:"updatedAt"`
	Revision  int64    `json:"revision"`
}

func newTask(r Request) Task {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Errorf("작업 ID 생성 실패: %w", err))
	}
	return Task{ID: hex.EncodeToString(b), Request: r, Status: "queued", CreatedAt: now, UpdatedAt: now, Revision: 1}
}
func updateTask(t *Task) { t.Revision++; t.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano) }
