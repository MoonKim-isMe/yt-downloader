package auth

import (
    "crypto/rand"
    "encoding/hex"
    "errors"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "time"
    "unicode/utf8"
)

// Profile contains only a reference to a local cookie source, never cookie values.
type Profile struct {
    ID          string `json:"id"`
    Name        string `json:"name"`
    Kind        string `json:"kind"` // cookies | browser
    CookiesFile string `json:"cookiesFile,omitempty"`
    Browser     string `json:"browser,omitempty"`
    CreatedAt   string `json:"createdAt"`
}

func NewProfile(name, kind, cookiesFile, browser string) (Profile, error) {
    value, err := Normalize(Profile{Name: name, Kind: kind, CookiesFile: cookiesFile, Browser: browser})
    if err != nil { return Profile{}, err }
    bytes := make([]byte, 16)
    if _, err := rand.Read(bytes); err != nil { return Profile{}, fmt.Errorf("인증 프로필 ID를 만들지 못했습니다: %w", err) }
    value.ID = hex.EncodeToString(bytes)
    value.CreatedAt = time.Now().UTC().Format(time.RFC3339Nano)
    return value, nil
}

func Normalize(p Profile) (Profile, error) {
    p.Name = strings.TrimSpace(p.Name)
    if p.Name == "" || utf8.RuneCountInString(p.Name) > 80 || strings.ContainsAny(p.Name, "\r\n\x00") {
        return Profile{}, errors.New("프로필 이름은 1~80자여야 합니다")
    }
    switch p.Kind {
    case "cookies":
        p.Browser = ""
        p.CookiesFile = strings.TrimSpace(p.CookiesFile)
        if p.CookiesFile == "" || !filepath.IsAbs(p.CookiesFile) || strings.ContainsRune(p.CookiesFile, '\x00') {
            return Profile{}, errors.New("cookies.txt 파일의 절대 경로가 필요합니다")
        }
        p.CookiesFile = filepath.Clean(p.CookiesFile)
    case "browser":
        p.CookiesFile = ""
        p.Browser = strings.TrimSpace(strings.ToLower(p.Browser))
        switch p.Browser {
        case "chrome", "edge", "firefox", "brave":
        default:
            return Profile{}, errors.New("지원하지 않는 브라우저입니다")
        }
    default:
        return Profile{}, errors.New("지원하지 않는 인증 방식입니다")
    }
    return p, nil
}

// Args validates the selected source at execution time, so deleted or moved
// files fail safely. No command line is logged or returned to the frontend.
func (p Profile) Args() ([]string, error) {
    p, err := Normalize(p)
    if err != nil { return nil, err }
    if p.Kind == "browser" {
        return []string{"--cookies-from-browser", p.Browser}, nil
    }
    stat, err := os.Stat(p.CookiesFile)
    if err != nil || !stat.Mode().IsRegular() || stat.Size() == 0 || stat.Size() > 20*1024*1024 {
        return nil, errors.New("cookies.txt 파일을 읽을 수 없거나 파일 크기가 올바르지 않습니다")
    }
    file, err := os.Open(p.CookiesFile)
    if err != nil { return nil, errors.New("cookies.txt 파일을 열 수 없습니다") }
    defer file.Close()
    buf := make([]byte, 64)
    n, _ := file.Read(buf)
    header := string(buf[:n])
    if !strings.HasPrefix(header, "# Netscape HTTP Cookie File") && !strings.HasPrefix(header, "# HTTP Cookie File") {
        return nil, errors.New("Netscape 형식의 cookies.txt 파일만 사용할 수 있습니다")
    }
    return []string{"--cookies", p.CookiesFile}, nil
}
