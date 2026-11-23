package playlist

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	MaxPlaylists   = 100
	MaxVideos      = 500
	MaxNameLength  = 100
	MaxTitleLength = 200
)

var (
	videoID    = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	playlistID = regexp.MustCompile(`^[A-Za-z0-9_-]{10,128}$`)
)

type Video struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Item struct {
	ID       int64  `json:"id"`
	VideoID  string `json:"videoId"`
	Title    string `json:"title"`
	Position int    `json:"position"`
}

type List struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	SourceID  string `json:"sourceId,omitempty"`
	SourceURL string `json:"sourceUrl,omitempty"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	Items     []Item `json:"items"`
}

type Preview struct {
	Name      string  `json:"name"`
	SourceID  string  `json:"sourceId"`
	SourceURL string  `json:"sourceUrl"`
	Videos    []Video `json:"videos"`
	Skipped   int     `json:"skipped"`
	Truncated bool    `json:"truncated"`
}

func NormalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > MaxNameLength {
		return "", fmt.Errorf("재생목록 이름은 1~%d자여야 합니다", MaxNameLength)
	}
	return name, nil
}

func NormalizeVideo(v Video) (Video, error) {
	if !videoID.MatchString(v.ID) {
		return Video{}, fmt.Errorf("올바르지 않은 YouTube 영상 ID입니다")
	}
	v.Title = strings.TrimSpace(v.Title)
	if v.Title == "" {
		v.Title = v.ID
	}
	if utf8.RuneCountInString(v.Title) > MaxTitleLength {
		return Video{}, fmt.Errorf("영상 제목은 %d자를 넘을 수 없습니다", MaxTitleLength)
	}
	return v, nil
}

func ParseSourceURL(raw string) (canonical, id string, err error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", "", fmt.Errorf("재생목록 URL이 올바르지 않습니다")
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return "", "", fmt.Errorf("YouTube 주소만 사용할 수 있습니다")
	}
	if u.User != nil || u.Port() != "" || u.Fragment != "" {
		return "", "", fmt.Errorf("잘못된 YouTube 재생목록 주소입니다")
	}
	host := strings.ToLower(u.Hostname())
	switch host {
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
	default:
		return "", "", fmt.Errorf("YouTube 재생목록 URL만 사용할 수 있습니다")
	}
	if u.Path != "/playlist" && u.Path != "/watch" {
		return "", "", fmt.Errorf("재생목록 또는 목록이 포함된 영상 URL을 입력해 주세요")
	}
	id = u.Query().Get("list")
	if !playlistID.MatchString(id) {
		return "", "", fmt.Errorf("YouTube 재생목록 ID가 올바르지 않습니다")
	}
	return "https://www.youtube.com/playlist?list=" + id, id, nil
}

func NormalizePreview(preview Preview) (Preview, error) {
	name, err := NormalizeName(preview.Name)
	if err != nil {
		return Preview{}, err
	}
	canonical, id, err := ParseSourceURL(preview.SourceURL)
	if err != nil || id != preview.SourceID {
		return Preview{}, fmt.Errorf("원본 YouTube 재생목록 정보가 올바르지 않습니다")
	}
	if len(preview.Videos) == 0 || len(preview.Videos) > MaxVideos {
		return Preview{}, fmt.Errorf("가져올 영상은 1~%d개여야 합니다", MaxVideos)
	}
	seen := make(map[string]bool, len(preview.Videos))
	clean := make([]Video, 0, len(preview.Videos))
	for _, v := range preview.Videos {
		value, err := NormalizeVideo(v)
		if err != nil {
			return Preview{}, err
		}
		if seen[value.ID] {
			continue
		}
		seen[value.ID] = true
		clean = append(clean, value)
	}
	preview.Name = name
	preview.SourceID = id
	preview.SourceURL = canonical
	preview.Videos = clean
	return preview, nil
}
