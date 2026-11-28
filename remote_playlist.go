package main

import (
	"context"
	"errors"

	"github.com/MoonKim-isMe/yt-downloader/internal/auth"
	"github.com/MoonKim-isMe/yt-downloader/internal/playlist"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) remotePlaylistProfile() (auth.Profile, context.Context, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db==nil || a.ctx==nil { return auth.Profile{},nil,errors.New("앱이 초기화되지 않았습니다") }
	p,err:=configuredYouTubeProfile(a.settings.Authentication)
	if err!=nil { return auth.Profile{},nil,err }
	return p,a.ctx,nil
}

func (a *App) ListRemotePlaylists(videoID,accountIndex string) (playlist.RemotePlaylists,error) {
	p,ctx,err:=a.remotePlaylistProfile()
	if err!=nil { return playlist.RemotePlaylists{},err }
	s,err:=playlist.NewRemoteSession(ctx,p.CookiesFile,videoID,accountIndex)
	if err!=nil { return playlist.RemotePlaylists{},err }
	return s.List(ctx,videoID)
}

func (a *App) CopyRemotePlaylistVideos(accountIndex, account, targetID string, videos []string) (playlist.RemoteCopyResult,error) {
	if len(videos)==0 || len(videos)>playlist.MaxVideos { return playlist.RemoteCopyResult{},errors.New("복사할 영상 개수가 올바르지 않습니다") }
	if !a.remoteCopyMu.TryLock() { return playlist.RemoteCopyResult{},errors.New("이미 재생목록 내보내기 작업이 실행 중입니다") }
	defer a.remoteCopyMu.Unlock()
	p,ctx,err:=a.remotePlaylistProfile()
	if err!=nil { return playlist.RemoteCopyResult{},err }
	jobCtx,cancel:=context.WithCancel(ctx)
	a.mu.Lock()
	if !a.settings.Authentication.Enabled || a.settings.Authentication.CookiesFilePath != p.CookiesFile {
		a.mu.Unlock()
		cancel()
		return playlist.RemoteCopyResult{},errors.New("인증 설정이 변경되었습니다. 재생목록을 다시 불러와 주세요")
	}
	a.remoteCopyCancel=cancel
	a.mu.Unlock()
	defer func() {
		cancel()
		a.mu.Lock()
		a.remoteCopyCancel=nil
		a.mu.Unlock()
	}()
	s,err:=playlist.NewRemoteSession(jobCtx,p.CookiesFile,videos[0],accountIndex)
	if err!=nil { return playlist.RemoteCopyResult{},err }
	return s.Copy(jobCtx,videos,account,targetID,func(result playlist.RemoteCopyResult) {
		runtime.EventsEmit(ctx,"playlist:remote-copy-progress",result)
	}),nil
}

func (a *App) CancelRemotePlaylistCopy() {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.remoteCopyCancel!=nil { a.remoteCopyCancel() }
}
