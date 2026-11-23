package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const MaxConcurrentDownloads = 8

type AppSettings struct {
	Theme               string `json:"theme"`
	DownloadDir         string `json:"downloadDir"`
	ConcurrentDownloads int    `json:"concurrentDownloads"`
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
	return value, nil
}
