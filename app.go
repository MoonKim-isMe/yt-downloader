package main

import (
	"context"
	"fmt"
	"sync"

	"github.com/MoonKim-isMe/yt-downloader/internal/persistence"
	"github.com/MoonKim-isMe/yt-downloader/internal/playback"
	"github.com/MoonKim-isMe/yt-downloader/internal/settings"
	"github.com/MoonKim-isMe/yt-downloader/internal/toolchain"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	mu           sync.RWMutex
	ctx          context.Context
	db           *persistence.Database
	settings     settings.AppSettings
	startupError string
}

type Bootstrap struct {
	Name     string                    `json:"name"`
	Version  string                    `json:"version"`
	DBReady  bool                      `json:"dbReady"`
	DBPath   string                    `json:"dbPath,omitempty"`
	Settings settings.AppSettings      `json:"settings"`
	Tools    toolchain.ToolchainStatus `json:"tools"`
	Error    string                    `json:"error,omitempty"`
}

func NewApp() *App { return &App{settings: settings.Default()} }

func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ctx = ctx
	path, err := persistence.DefaultPath()
	if err == nil {
		a.db, err = persistence.Open(path)
	}
	if err != nil {
		a.startupError = fmt.Sprintf("로컬 데이터베이스 초기화에 실패했습니다: %v", err)
		return
	}
	stored, err := a.db.LoadSettings()
	if err != nil {
		a.startupError = fmt.Sprintf("설정 복원에 실패했습니다: %v", err)
		return
	}
	a.settings = stored
	if err := toolchain.EnsureBundledTools(); err != nil {
		a.startupError = fmt.Sprintf("다운로드 도구 준비 실패: %v", err)
	}
}

func (a *App) shutdown(ctx context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db != nil {
		_ = a.db.Close()
		a.db = nil
	}
}

func (a *App) GetBootstrap() Bootstrap {
	a.mu.RLock()
	defer a.mu.RUnlock()
	result := Bootstrap{Name: "YouTube Player & Downloader", Version: "0.1.0", Settings: a.settings, Error: a.startupError}
	if a.db != nil {
		result.DBReady = true
		result.DBPath = a.db.Path()
	}
	result.Tools = toolchain.InspectAll(context.Background())
	return result
}

func (a *App) GetToolchainStatus() toolchain.ToolchainStatus {
	return toolchain.InspectAll(context.Background())
}

func (a *App) SaveSettings(value settings.AppSettings) (settings.AppSettings, error) {
	validated, err := settings.Validate(value)
	if err != nil {
		return settings.AppSettings{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return settings.AppSettings{}, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	if err := a.db.SaveSettings(validated); err != nil {
		return settings.AppSettings{}, err
	}
	a.settings = validated
	return a.settings, nil
}

func (a *App) SelectDownloadDirectory() (string, error) {
	a.mu.RLock()
	ctx := a.ctx
	current := a.settings.DownloadDir
	a.mu.RUnlock()
	if ctx == nil {
		return "", fmt.Errorf("애플리케이션이 초기화되지 않았습니다")
	}
	return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{Title: "다운로드 폴더 선택", DefaultDirectory: current})
}

// GetPlaybackState restores the local playback queue independently from future playlist management.
func (a *App) GetPlaybackState() (playback.State, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return playback.State{}, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.LoadPlaybackState()
}

func (a *App) SavePlaybackState(value playback.State) error {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.SavePlaybackState(value)
}
