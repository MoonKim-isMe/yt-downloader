package playback

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

const MaxQueueSize = 500

var youtubeID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

type Video struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type State struct {
	Queue           []Video `json:"queue"`
	SourcePlaylistID int64  `json:"sourcePlaylistId,omitempty"`
	DirectVideo     *Video `json:"directVideo,omitempty"`
	CurrentIndex    int     `json:"currentIndex"`
	PositionSeconds float64 `json:"positionSeconds"`
	RepeatMode      string  `json:"repeatMode"`
	Shuffle         bool    `json:"shuffle"`
	Volume          int     `json:"volume"`
}

func Default() State {
	return State{Queue: []Video{}, CurrentIndex: -1, RepeatMode: "off", Volume: 70}
}

func Validate(s State) (State, error) {
	if s.SourcePlaylistID < 0 {
		return State{}, fmt.Errorf("연결된 재생목록 ID가 올바르지 않습니다")
	}
	if s.Queue == nil {
		s.Queue = []Video{}
	}
	if len(s.Queue) > MaxQueueSize {
		return State{}, fmt.Errorf("재생 큐는 최대 %d개까지 저장할 수 있습니다", MaxQueueSize)
	}
	for i := range s.Queue {
		if !youtubeID.MatchString(s.Queue[i].ID) {
			return State{}, fmt.Errorf("재생 큐에 올바르지 않은 YouTube 영상 ID가 있습니다")
		}
		s.Queue[i].Title = strings.TrimSpace(s.Queue[i].Title)
		if s.Queue[i].Title == "" {
			s.Queue[i].Title = s.Queue[i].ID
		}
		if len([]rune(s.Queue[i].Title)) > 200 {
			return State{}, fmt.Errorf("영상 제목이 너무 깁니다")
		}
	}
	if s.DirectVideo != nil {
		video := *s.DirectVideo
		if !youtubeID.MatchString(video.ID) {
			return State{}, fmt.Errorf("직접 재생 영상 ID가 올바르지 않습니다")
		}
		video.Title = strings.TrimSpace(video.Title)
		if video.Title == "" {
			video.Title = video.ID
		}
		if len([]rune(video.Title)) > 200 {
			return State{}, fmt.Errorf("영상 제목이 너무 깁니다")
		}
		s.DirectVideo = &video
	}
	if math.IsNaN(s.PositionSeconds) || math.IsInf(s.PositionSeconds, 0) || s.PositionSeconds < 0 || s.PositionSeconds > 604800 {
		return State{}, fmt.Errorf("재생 위치가 올바르지 않습니다")
	}
	if len(s.Queue) == 0 {
		s.CurrentIndex = -1
		if s.DirectVideo == nil {
			s.PositionSeconds = 0
		}
	} else if s.CurrentIndex < 0 || s.CurrentIndex >= len(s.Queue) {
		return State{}, fmt.Errorf("현재 영상 위치가 재생 큐 범위를 벗어났습니다")
	}
	if s.RepeatMode != "off" && s.RepeatMode != "one" && s.RepeatMode != "all" {
		return State{}, fmt.Errorf("반복 재생 모드가 올바르지 않습니다")
	}
	if s.Volume < 0 || s.Volume > 100 {
		return State{}, fmt.Errorf("볼륨은 0~100 사이여야 합니다")
	}
	return s, nil
}
