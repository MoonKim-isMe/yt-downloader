package playlist

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"strconv"
	"time"

	"github.com/MoonKim-isMe/yt-downloader/internal/process"
)

const maxJSONBytes = 10 << 20

var errOutputLimit = errors.New("재생목록 분석 결과가 너무 큽니다")

type limitedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(data []byte) (int, error) {
	if b.Len()+len(data) > b.limit {
		return 0, errOutputLimit
	}
	return b.Buffer.Write(data)
}

func DecodePreview(jsonBytes []byte, sourceURL, sourceID string) (Preview, error) {
	var output struct {
		ID            string `json:"id"`
		Title         string `json:"title"`
		PlaylistCount int    `json:"playlist_count"`
		Entries       []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
			URL   string `json:"url"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(jsonBytes, &output); err != nil {
		return Preview{}, fmt.Errorf("YouTube 재생목록 응답을 분석할 수 없습니다: %w", err)
	}
	// Only accept playlist results; never silently import a single watch item.
	if output.Entries == nil {
		return Preview{}, fmt.Errorf("재생목록 정보를 찾을 수 없습니다")
	}
	seen := make(map[string]bool)
	videos := make([]Video, 0, min(len(output.Entries), MaxVideos))
	skipped := 0
	for _, entry := range output.Entries {
		if len(videos) >= MaxVideos {
			break
		}
		id := entry.ID
		if id == "" && videoID.MatchString(entry.URL) {
			id = entry.URL
		}
		if !videoID.MatchString(id) || seen[id] {
			skipped++
			continue
		}
		title := strings.TrimSpace(entry.Title)
		if title == "" {
			title = id
		}
		if len([]rune(title)) > MaxTitleLength {
			title = string([]rune(title)[:MaxTitleLength])
		}
		seen[id] = true
		videos = append(videos, Video{ID: id, Title: title})
	}
	if len(videos) == 0 {
		return Preview{}, fmt.Errorf("가져올 수 있는 영상이 없습니다")
	}
	name := strings.TrimSpace(output.Title)
	if name == "" {
		name = "YouTube 재생목록"
	}
	if len([]rune(name)) > MaxNameLength {
		name = string([]rune(name)[:MaxNameLength])
	}
	truncated := output.PlaylistCount > MaxVideos || len(output.Entries) > MaxVideos
	return Preview{Name: name, SourceURL: sourceURL, SourceID: sourceID, Videos: videos, Skipped: skipped, Truncated: truncated}, nil
}

// ExtractPreview uses yt-dlp only for metadata. It does not download the videos.
func ExtractPreview(parent context.Context, ytDLP, deno, rawURL string) (Preview, error) {
	return ExtractPreviewWithCookies(parent, ytDLP, deno, rawURL, "")
}

// ExtractPreviewWithCookies uses the validated local cookie file when supplied.
// An authenticated failure never falls back to anonymous extraction.
func ExtractPreviewWithCookies(parent context.Context, ytDLP, deno, rawURL, cookiesFile string) (Preview, error) {
	return ExtractPreviewWithAccount(parent, ytDLP, deno, rawURL, cookiesFile, "")
}

// playlistAccountURL selects the requested web session without changing the stored source URL.
func playlistAccountURL(canonical, cookiesFile, accountIndex string) (string, error) {
	accountIndex = strings.TrimSpace(accountIndex)
	if accountIndex == "" {
		return canonical, nil
	}
	if cookiesFile == "" {
		return "", errors.New("계정 인덱스를 사용하려면 YouTube 인증을 켜 주세요")
	}
	if len(accountIndex) > 2 || strings.IndexFunc(accountIndex, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return "", errors.New("계정 인덱스는 0~99 사이의 숫자여야 합니다")
	}
	index, err := strconv.Atoi(accountIndex)
	if err != nil {
		return "", errors.New("계정 인덱스는 0~99 사이의 숫자여야 합니다")
	}
	return canonical + "&authuser=" + strconv.Itoa(index), nil
}

// ExtractPreviewWithAccount passes an optional account index to the initial
// YouTube playlist page. yt-dlp resolves the session from the returned page.
func ExtractPreviewWithAccount(parent context.Context, ytDLP, deno, rawURL, cookiesFile, accountIndex string) (Preview, error) {
	canonical, id, err := ParseSourceURL(rawURL)
	if err != nil {
		return Preview{}, err
	}
	requestURL, err := playlistAccountURL(canonical, cookiesFile, accountIndex)
	if err != nil {
		return Preview{}, err
	}
	if ytDLP == "" {
		return Preview{}, fmt.Errorf("yt-dlp가 준비되지 않았습니다. 앱을 다시 실행하거나 최신 배포 파일을 확인해 주세요")
	}
	ctx, cancel := context.WithTimeout(parent, 2*time.Minute)
	defer cancel()
	args := []string{"--ignore-config", "--no-warnings", "--flat-playlist", "--dump-single-json", "--skip-download", "--playlist-end", "501"}
	if deno != "" {
		args = append(args, "--js-runtimes", "deno:"+deno)
	}
	if cookiesFile != "" {
		args = append(args, "--cookies", cookiesFile)
	}
	args = append(args, "--", requestURL)
	command := process.CommandContext(ctx, ytDLP, args...)
	out := &limitedBuffer{limit: maxJSONBytes}
	stderr := &limitedBuffer{limit: 4096}
	command.Stdout = out
	command.Stderr = stderr
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return Preview{}, fmt.Errorf("재생목록 분석 시간이 초과되었습니다: %w", ctx.Err())
		}
		if errors.Is(err, errOutputLimit) {
			return Preview{}, errOutputLimit
		}
		// Do not forward raw tool logs containing URLs or authentication details to the UI.
		if cookiesFile != "" {
			return Preview{}, errors.New("YouTube 재생목록을 읽지 못했습니다. 인증 파일의 유효성, 계정 인덱스, 접근 권한 및 yt-dlp 도구 버전을 확인해 주세요")
		}
		return Preview{}, fmt.Errorf("YouTube 재생목록을 읽지 못했습니다. 공개 상태와 yt-dlp 도구 버전을 확인해 주세요: %w", err)
	}
	return DecodePreview(out.Bytes(), canonical, id)
}
