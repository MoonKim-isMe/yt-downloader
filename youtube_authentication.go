package main

import (
	"errors"

	"github.com/MoonKim-isMe/yt-downloader/internal/auth"
	"github.com/MoonKim-isMe/yt-downloader/internal/settings"
)

// Reuse the persisted request auth marker (32 hexadecimal characters).
// This is not a database profile ID and contains no credentials.
const globalYouTubeAuthID = "00000000000000000000000000000000"

func configuredYouTubeProfile(value settings.AuthenticationSettings) (auth.Profile,error) {
	if !value.Enabled { return auth.Profile{},errors.New("YouTube 인증 메뉴에서 인증 기능을 켜 주세요") }
	p:=auth.Profile{ID:globalYouTubeAuthID,Name:"YouTube 인증",Kind:"cookies",CookiesFile:value.CookiesFilePath}
	if _,err:=p.Args();err!=nil { return auth.Profile{},err }
	return p,nil
}

func (a *App) GetAuthenticationSettings() settings.AuthenticationSettings {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.settings.Authentication
}

func (a *App) UpdateAuthenticationSettings(value settings.AuthenticationSettings) (settings.AuthenticationSettings,error) {
	value,err:=settings.ValidateAuthentication(value)
	if err!=nil { return settings.AuthenticationSettings{},err }
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db==nil { return settings.AuthenticationSettings{},errors.New("로컬 데이터베이스에 연결되지 않았습니다") }
	// Disabling remains possible even if the selected file was removed.
	if value.CookiesFilePath!="" && (value.Enabled || value.CookiesFilePath!=a.settings.Authentication.CookiesFilePath) {
		p:=auth.Profile{Name:"YouTube 인증",Kind:"cookies",CookiesFile:value.CookiesFilePath}
		if _,err=p.Args();err!=nil { return settings.AuthenticationSettings{},err }
	}
	next:=a.settings
	next.Authentication=value
	if err=a.db.SaveSettings(next);err!=nil { return settings.AuthenticationSettings{},err }
	if a.settings.Authentication!=value && a.remoteCopyCancel!=nil { a.remoteCopyCancel() }
	a.settings=next
	return value,nil
}
