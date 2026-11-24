package downloader

import (
    "context"
    "errors"
    "os"
    "path/filepath"
    "strings"
    "testing"

    "github.com/MoonKim-isMe/yt-downloader/internal/auth"
)

func TestAuthArgsAndTransientRecovery(t *testing.T) {
    p, err := auth.NewProfile("me", "browser", "", "edge")
    if err != nil { t.Fatal(err) }
    req := baseReq()
    req.ProfileID = p.ID
    tools := Tools{YTDLP:"yt-dlp", FFmpeg:"/tools/ffmpeg", FFprobe:"/tools/ffprobe", AuthProfile:&p}
    cmd, err := BuildCommand(tools, req)
    if err != nil { t.Fatal(err) }
    joined := strings.Join(cmd.Args, " ")
    for _, value := range []string{"--cookies-from-browser edge", "--retry-sleep fragment:exp=1:10", "--abort-on-unavailable-fragments"} {
        if !strings.Contains(joined, value) { t.Fatalf("missing %q from args", value) }
    }
    tools.ForceFFmpegHLS = true
    cmd, err = BuildCommand(tools, req)
    if err != nil || !strings.Contains(strings.Join(cmd.Args," "), "--downloader m3u8:ffmpeg") { t.Fatalf("%v %v",cmd,err) }
    req.ProfileID = "not-an-id"
    if _, err := Validate(req); err == nil { t.Fatal("accepted untrusted profile identifier") }
}

func TestFailureClassificationDoesNotLeakRawDiagnostic(t *testing.T) {
    cases := []struct{ stderr, code string }{
        {"ERROR: Sign in to confirm you are not a bot https://signed.example/path?token=secret", "auth"},
        {"ERROR: This video is private", "access"},
        {"ERROR: HTTP Error 403 Forbidden", "access"},
        {"ERROR: HTTP Error 429", "rate_limit"},
        {"ERROR: Unable to download fragment 3", "stream"},
        {"ERROR: This video is not available in your country", "region"},
    }
    for _, item := range cases {
        got := classifyFailure(errors.New("exit"), item.stderr)
        var f *Failure
        if !errors.As(got,&f) || f.Code != item.code { t.Fatalf("%s -> %v",item.stderr,got) }
        if strings.Contains(got.Error(),"secret") || strings.Contains(got.Error(),"signed.example") {
            t.Fatal("sensitive URL leaked into error")
        }
    }
}

func TestOnlyStreamErrorTriggersOneFallback(t *testing.T) {
    if os.PathSeparator == '\\' { t.Skip("shell fake for Unix") }
    dir := t.TempDir()
    out := filepath.Join(dir,"out.mp4")
    if err := os.WriteFile(out,[]byte("video"),0o600); err != nil { t.Fatal(err) }
    tool := filepath.Join(dir,"fake-ytdlp")
    marker := filepath.Join(dir,"marker")
    // The first attempt fails with an HLS fragment error. The second attempt
    // succeeds only if the explicitly scoped m3u8 FFmpeg fallback was selected.
    script := "#!/bin/sh\nif [ -f '"+marker+"' ]; then\ncase \"$*\" in *m3u8:ffmpeg*) printf '__YT_FILE__%s\\n' '"+out+"'; exit 0;; esac\nfi\ntouch '"+marker+"'\necho 'ERROR: Unable to download fragment 2' >&2\nexit 1\n"
    if err := os.WriteFile(tool,[]byte(script),0o700); err != nil { t.Fatal(err) }
    runner := Execute(Tools{YTDLP:tool,FFmpeg:filepath.Join(dir,"ffmpeg"),FFprobe:filepath.Join(dir,"ffprobe")})
    result, err := runner(context.Background(),baseReq(),nil)
    if err != nil || result.FinalPath != out { t.Fatalf("%+v %v",result,err) }
}
