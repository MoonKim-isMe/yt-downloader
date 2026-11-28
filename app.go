package main

import (
	"context"
	"fmt"
	"sync"

	"github.com/MoonKim-isMe/yt-downloader/internal/auth"
    "github.com/MoonKim-isMe/yt-downloader/internal/downloader"
	"github.com/MoonKim-isMe/yt-downloader/internal/persistence"
	"github.com/MoonKim-isMe/yt-downloader/internal/playback"
	"github.com/MoonKim-isMe/yt-downloader/internal/playlist"
	"github.com/MoonKim-isMe/yt-downloader/internal/settings"
	"github.com/MoonKim-isMe/yt-downloader/internal/toolchain"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	mu           sync.RWMutex
	ctx          context.Context
	db           *persistence.Database
	queue        *downloader.Queue
	settings     settings.AppSettings
	startupError string
	windowMu     sync.Mutex
	miniWindow   *normalWindowState
	remoteCopyMu sync.Mutex
	remoteCopyCancel context.CancelFunc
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
	recovered, err := a.db.ListDownloadTasks()
	if err != nil {
		a.startupError = fmt.Sprintf("다운로드 작업 복원 실패: %v", err)
		return
	}
	a.queue = downloader.NewQueue(stored.ConcurrentDownloads, recovered,
		func(jobCtx context.Context, request downloader.Request, report func(downloader.Progress)) (downloader.Result, error) {
			tools := toolchain.InspectAll(jobCtx)
			if !tools.YTDLP.Available || !tools.FFmpeg.Available || !tools.FFprobe.Available || !tools.Deno.Available {
				return downloader.Result{}, fmt.Errorf("다운로드 도구가 준비되지 않았습니다. 앱을 다시 실행하거나 최신 배포 파일을 확인해 주세요")
			}
			var profile *auth.Profile
			if request.ProfileID != "" {
				a.mu.RLock()
				authentication := a.settings.Authentication
				a.mu.RUnlock()
				item,err := configuredYouTubeProfile(authentication)
				if err != nil { return downloader.Result{}, &downloader.Failure{Code:"auth",Message:err.Error()} }
				profile = &item
			}
            return downloader.Execute(downloader.Tools{YTDLP: tools.YTDLP.Path, Deno: tools.Deno.Path,
                FFmpeg: tools.FFmpeg.Path, FFprobe: tools.FFprobe.Path, AuthProfile: profile})(jobCtx, request, report)
		},
		func(task downloader.Task) {
			// The SQLite revision guard protects against out-of-order updates.
			_ = a.db.SaveDownloadTask(task)
			runtime.EventsEmit(ctx, "download:task", task)
		},
	)
	if err := toolchain.EnsureBundledTools(); err != nil {
		a.startupError = fmt.Sprintf("다운로드 도구 준비 실패: %v", err)
	}
}

func (a *App) shutdown(ctx context.Context) {
	a.mu.Lock()
	queue := a.queue
	a.queue = nil
	a.mu.Unlock()
	// Cancel subprocesses and wait for state persistence before closing SQLite.
	if queue != nil {
		queue.Close()
	}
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
	a.mu.Lock()
	defer a.mu.Unlock()
	// General settings must never overwrite separately saved authentication.
	value.Authentication = a.settings.Authentication
	validated, err := settings.Validate(value)
	if err != nil {
		return settings.AppSettings{}, err
	}
	if a.db == nil {
		return settings.AppSettings{}, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	if err := a.db.SaveSettings(validated); err != nil {
		return settings.AppSettings{}, err
	}
	a.settings = validated
	if a.queue != nil {
		_ = a.queue.SetConcurrency(validated.ConcurrentDownloads)
	}
	return a.settings, nil
}

// Authentication profiles store source references, never cookie contents.
func (a *App) ListAuthProfiles() ([]auth.Profile, error) {
    a.mu.RLock()
    defer a.mu.RUnlock()
    if a.db == nil { return nil, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다") }
    return a.db.ListAuthProfiles()
}
func (a *App) CreateAuthProfile(name, kind, cookiesFile, browser string) (auth.Profile, error) {
    p, err := auth.NewProfile(name, kind, cookiesFile, browser)
    if err != nil { return auth.Profile{}, err }
    if _, err := p.Args(); err != nil { return auth.Profile{}, err }
    a.mu.RLock()
    defer a.mu.RUnlock()
    if a.db == nil { return auth.Profile{}, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다") }
    if err := a.db.CreateAuthProfile(p); err != nil { return auth.Profile{}, err }
    return p, nil
}
func (a *App) DeleteAuthProfile(id string) error {
    a.mu.RLock()
    defer a.mu.RUnlock()
    if a.db == nil { return fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다") }
    return a.db.DeleteAuthProfile(id)
}
func (a *App) SelectCookiesFile() (string, error) {
    a.mu.RLock()
    ctx := a.ctx
    a.mu.RUnlock()
    if ctx == nil { return "", fmt.Errorf("애플리케이션이 초기화되지 않았습니다") }
    return runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
        Title: "Netscape 형식 cookies.txt 파일 선택",
        Filters: []runtime.FileFilter{{DisplayName: "Cookie 텍스트 파일 (*.txt)", Pattern: "*.txt"}},
    })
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

// Local playlists are independent of the temporary playback queue.
func (a *App) ListPlaylists() ([]playlist.List, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return nil, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.ListPlaylists()
}

func (a *App) CreatePlaylist(name string) (playlist.List, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return playlist.List{}, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.CreatePlaylist(name)
}

func (a *App) CreatePlaylistFromQueue(name string, videos []playlist.Video) (playlist.List, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return playlist.List{}, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.CreatePlaylistFromQueue(name, videos)
}

func (a *App) UpdatePlaylistFromQueue(id int64, videos []playlist.Video) (playlist.List, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return playlist.List{}, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.UpdatePlaylistFromQueue(id, videos)
}

func (a *App) RenamePlaylist(id int64, name string) (playlist.List, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return playlist.List{}, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.RenamePlaylist(id, name)
}

func (a *App) DeletePlaylist(id int64) error {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.DeletePlaylist(id)
}

func (a *App) AddPlaylistVideos(id int64, videos []playlist.Video) (playlist.List, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return playlist.List{}, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.AddPlaylistVideos(id, videos)
}

func (a *App) RemovePlaylistVideo(id, itemID int64) (playlist.List, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return playlist.List{}, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.RemovePlaylistVideo(id, itemID)
}

func (a *App) ReorderPlaylist(id int64, ids []int64) (playlist.List, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return playlist.List{}, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.ReorderPlaylist(id, ids)
}

func (a *App) LoadSelectedPlaylistID() (int64, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return 0, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.LoadSelectedPlaylistID()
}

func (a *App) SaveSelectedPlaylistID(id int64) error {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.SaveSelectedPlaylistID(id)
}

func (a *App) PreviewYouTubePlaylist(rawURL, accountIndex string) (playlist.Preview, error) {
	a.mu.RLock()
	ctx := a.ctx
	authentication := a.settings.Authentication
	a.mu.RUnlock()
	if ctx == nil {
		return playlist.Preview{}, fmt.Errorf("애플리케이션이 초기화되지 않았습니다")
	}
	tools := toolchain.InspectAll(ctx)
	if !tools.YTDLP.Available {
		return playlist.Preview{}, fmt.Errorf("yt-dlp가 준비되지 않았습니다. 앱을 다시 실행하거나 최신 배포 파일을 확인해 주세요")
	}
	deno := ""
	if tools.Deno.Available {
		deno = tools.Deno.Path
	}
	cookiesFile := ""
	if authentication.Enabled {
		profile, err := configuredYouTubeProfile(authentication)
		if err != nil {
			return playlist.Preview{}, err
		}
		cookiesFile = profile.CookiesFile
	}
	return playlist.ExtractPreviewWithAccount(ctx, tools.YTDLP.Path, deno, rawURL, cookiesFile, accountIndex)
}

func (a *App) ImportYouTubePlaylist(input playlist.Preview) (playlist.List, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return playlist.List{}, fmt.Errorf("로컬 데이터베이스에 연결되지 않았습니다")
	}
	return a.db.ImportPlaylist(input)
}

// Download tasks belong to an independent queue; local playlists only provide
// video IDs, not privileged URLs or executable arguments.
// downloadTransferOptions is authoritative for all new downloads and explicit retries.
func downloadTransferOptions(value settings.AppSettings) (downloader.TransferOptions, error) {
	options := downloader.TransferOptions{Fragments:value.DownloadFragments, RateLimitKiB:value.DownloadRateLimitKiB, VODOutputFormat:value.VODOutputFormat}
	if value.Authentication.Enabled {
		if _,err := configuredYouTubeProfile(value.Authentication); err != nil {
			return downloader.TransferOptions{}, err
		}
		options.ProfileID = globalYouTubeAuthID
	}
	return options,nil
}

func (a *App) EnqueueDownloads(items []downloader.Request) ([]downloader.Task, error) {
	a.mu.RLock()
	queue := a.queue
	current := a.settings
	a.mu.RUnlock()
	if queue == nil {
		return nil, fmt.Errorf("다운로드 관리자가 초기화되지 않았습니다")
	}
	options,err := downloadTransferOptions(current)
	if err != nil { return nil,err }
	for i := range items {
		items[i] = options.ApplyNew(items[i])
		items[i].OutputDir = current.DownloadDir
	}
	return queue.Enqueue(items)
}
func (a *App) ListDownloads() ([]downloader.Task, error) {
	a.mu.RLock()
	queue := a.queue
	a.mu.RUnlock()
	if queue == nil {
		return nil, fmt.Errorf("다운로드 관리자가 초기화되지 않았습니다")
	}
	return queue.List(), nil
}
func (a *App) ClearCompletedDownloads() ([]string, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.queue == nil || a.db == nil {
		return nil, fmt.Errorf("다운로드 관리자가 초기화되지 않았습니다")
	}
	return a.queue.RemoveCompleted(a.db.DeleteDownloadTasks)
}

func (a *App) CancelDownload(id string) error {
	a.mu.RLock()
	queue := a.queue
	a.mu.RUnlock()
	if queue == nil {
		return fmt.Errorf("다운로드 관리자가 초기화되지 않았습니다")
	}
	return queue.Cancel(id)
}
func (a *App) CancelAllDownloads() (int, error) {
	a.mu.RLock()
	queue := a.queue
	a.mu.RUnlock()
	if queue == nil {
		return 0, fmt.Errorf("다운로드 관리자가 초기화되지 않았습니다")
	}
	return queue.CancelAll(), nil
}
func (a *App) RetryDownload(id string) (downloader.Task, error) {
	a.mu.RLock()
	queue := a.queue
	current := a.settings
	a.mu.RUnlock()
	if queue == nil {
		return downloader.Task{}, fmt.Errorf("다운로드 관리자가 초기화되지 않았습니다")
	}
	options,err := downloadTransferOptions(current)
	if err != nil { return downloader.Task{},err }
	return queue.RetryWithTransferOptions(id,options)
}
