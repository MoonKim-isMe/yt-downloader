package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const MaxConcurrentDownloads = 8
const MaxDownloadRateLimitKiB = 1024 * 1024

type AuthenticationSettings struct {
	Enabled bool `json:"enabled"`
	CookiesFilePath string `json:"cookiesFilePath"`
}

func ValidateAuthentication(value AuthenticationSettings) (AuthenticationSettings,error) {
	value.CookiesFilePath = strings.TrimSpace(value.CookiesFilePath)
	if value.CookiesFilePath == "" {
		if value.Enabled { return AuthenticationSettings{},fmt.Errorf("인증을 사용하려면 cookies.txt 파일을 선택해 주세요") }
		return value,nil
	}
	if !filepath.IsAbs(value.CookiesFilePath) || strings.ContainsRune(value.CookiesFilePath,'\x00') {
		return AuthenticationSettings{},fmt.Errorf("cookies.txt 파일의 절대 경로가 필요합니다")
	}
	value.CookiesFilePath = filepath.Clean(value.CookiesFilePath)
	return value,nil
}

type AppSettings struct {
	Authentication AuthenticationSettings `json:"authentication"`
	Theme               string `json:"theme"`
	DownloadDir         string `json:"downloadDir"`
	ConcurrentDownloads int    `json:"concurrentDownloads"`
	DownloadFragments int `json:"downloadFragments"`
	DownloadRateLimitKiB int64 `json:"downloadRateLimitKiB"`
	VODOutputFormat string `json:"vodOutputFormat"`
}

func Default() AppSettings {
	home, _ := os.UserHomeDir()
	if home == "" {
		home = "."
	}
	return AppSettings{
		Theme:               "system",
		DownloadDir:         filepath.Join(home, "Downloads", "YouTube Player"),
		ConcurrentDownloads: 3,
		DownloadFragments:   2,
		DownloadRateLimitKiB: 0,
		VODOutputFormat:     "mp4",
	}
}

func Validate(value AppSettings) (AppSettings, error) {
	value.Theme = strings.TrimSpace(strings.ToLower(value.Theme))
	if value.Theme != "light" && value.Theme != "dark" && value.Theme != "system" {
		return AppSettings{}, fmt.Errorf("지원하지 않는 테마입니다")
	}
	value.DownloadDir = strings.TrimSpace(value.DownloadDir)
	if value.DownloadDir == "" || strings.ContainsRune(value.DownloadDir, '\x00') || !filepath.IsAbs(value.DownloadDir) {
		return AppSettings{}, fmt.Errorf("다운로드 폴더는 유효한 절대 경로여야 합니다")
	}
	value.DownloadDir = filepath.Clean(value.DownloadDir)
	if value.ConcurrentDownloads < 1 || value.ConcurrentDownloads > MaxConcurrentDownloads {
		return AppSettings{}, fmt.Errorf("동시 다운로드 수는 1~%d 사이여야 합니다", MaxConcurrentDownloads)
	}
	// Older JSON settings did not include a fragment count.
	if value.DownloadFragments == 0 {
		value.DownloadFragments = 2
	}
	switch value.DownloadFragments {
	case 1, 2, 4, 8:
	default:
		return AppSettings{}, fmt.Errorf("분할 가속은 1, 2, 4, 8 중 하나여야 합니다")
	}
	if value.DownloadRateLimitKiB < 0 || value.DownloadRateLimitKiB > MaxDownloadRateLimitKiB {
		return AppSettings{}, fmt.Errorf("속도 제한은 0~1048576 KiB/s 범위여야 합니다")
	}
	value.VODOutputFormat = strings.ToLower(strings.TrimSpace(value.VODOutputFormat))
	if value.VODOutputFormat == "" {
		value.VODOutputFormat = "mp4"
	}
	switch value.VODOutputFormat {
	case "mp4", "mkv", "webm":
	default:
		return AppSettings{}, fmt.Errorf("지원하지 않는 VOD 출력 포맷입니다")
	}
	authentication,err := ValidateAuthentication(value.Authentication)
	if err != nil { return AppSettings{},err }
	value.Authentication = authentication
	return value, nil
}
