package playlist

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestExtractPreviewUsesMetadataOnly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("테스트용 셸은 Unix에서만 실행됩니다")
	}
	root := t.TempDir()
	executable := filepath.Join(root, "mock-yt-dlp")
	logFile := filepath.Join(root, "args.txt")
	script := `#!/bin/sh
printf '%s\n' "$@" > "$MOCK_YT_DLP_ARGS"
printf '%s\n' '{"id":"PL1234567890123","title":"Sample","entries":[{"id":"dQw4w9WgXcQ","title":"Video"}]}'
`
	if err := os.WriteFile(executable, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MOCK_YT_DLP_ARGS", logFile)
	preview, err := ExtractPreview(context.Background(), executable, "", "https://www.youtube.com/playlist?list=PL1234567890123")
	if err != nil || len(preview.Videos) != 1 {
		t.Fatalf("extract: %+v %v", preview, err)
	}
	args, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	content := string(args)
	if strings.Contains(content, "--cookies") {
		t.Fatal("anonymous extraction must not use cookies")
	}
	for _, part := range []string{"--flat-playlist", "--dump-single-json", "--skip-download", "--ignore-config"} {
		if !strings.Contains(content, part) {
			t.Fatalf("missing %s from arguments: %s", part, content)
		}
	}
}

func TestExtractPreviewWithCookies(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("테스트용 셸은 Unix에서만 실행됩니다")
	}
	root := t.TempDir()
	executable := filepath.Join(root, "mock-yt-dlp")
	logFile := filepath.Join(root, "args.txt")
	cookieFile := filepath.Join(root, "my cookies.txt")
	if err := os.WriteFile(cookieFile, []byte("# Netscape HTTP Cookie File\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
printf '%s\n' "$@" > "$MOCK_YT_DLP_ARGS"
printf '%s\n' '{"id":"PL1234567890123","title":"Private","entries":[{"id":"dQw4w9WgXcQ","title":"Video"}]}'
`
	if err := os.WriteFile(executable, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MOCK_YT_DLP_ARGS", logFile)
	preview, err := ExtractPreviewWithCookies(context.Background(), executable, "", "https://www.youtube.com/playlist?list=PL1234567890123", cookieFile)
	if err != nil || preview.Name != "Private" || len(preview.Videos) != 1 {
		t.Fatalf("extract: %+v %v", preview, err)
	}
	args, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(args), "--cookies\n"+cookieFile+"\n--\nhttps://www.youtube.com/playlist?list=PL1234567890123\n") {
		t.Fatal("cookie path was not passed as one argument before the URL")
	}
	if err := os.WriteFile(executable, []byte("#!/bin/sh\nprintf 'sensitive-cookie-value' >&2\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err = ExtractPreviewWithCookies(context.Background(), executable, "", "https://www.youtube.com/playlist?list=PL1234567890123", cookieFile)
	if err == nil || !strings.Contains(err.Error(), "인증 파일") || strings.Contains(err.Error(), "sensitive-cookie-value") || strings.Contains(err.Error(), cookieFile) {
		t.Fatalf("unexpected authentication failure: %v", err)
	}
}

func TestPlaylistAccountURL(t *testing.T) {
	const canonical = "https://www.youtube.com/playlist?list=PL1234567890123"
	for _, tc := range []struct{ cookie, index, want string; invalid bool }{
		{"", "", canonical, false},
		{"cookies.txt", "", canonical, false},
		{"cookies.txt", "0", canonical+"&authuser=0", false},
		{"cookies.txt", "01", canonical+"&authuser=1", false},
		{"cookies.txt", "99", canonical+"&authuser=99", false},
		{"", "1", "", true},
		{"cookies.txt", "-1", "", true},
		{"cookies.txt", "100", "", true},
		{"cookies.txt", "1&foo=2", "", true},
	} {
		got, err := playlistAccountURL(canonical, tc.cookie, tc.index)
		if (err != nil) != tc.invalid || got != tc.want {
			t.Errorf("index %q: got %q, %v; want %q, invalid=%t", tc.index, got, err, tc.want, tc.invalid)
		}
	}
}

func TestExtractPreviewWithAccount(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("테스트용 셸은 Unix에서만 실행됩니다")
	}
	root := t.TempDir()
	executable := filepath.Join(root, "mock-yt-dlp")
	logFile := filepath.Join(root, "args.txt")
	cookieFile := filepath.Join(root, "cookies.txt")
	script := `#!/bin/sh
printf '%s\n' "$@" > "$MOCK_YT_DLP_ARGS"
printf '%s\n' '{"id":"PL1234567890123","title":"Sample","entries":[{"id":"dQw4w9WgXcQ","title":"Video"}]}'
`
	if err := os.WriteFile(executable, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MOCK_YT_DLP_ARGS", logFile)
	const canonical = "https://www.youtube.com/playlist?list=PL1234567890123"
	preview, err := ExtractPreviewWithAccount(context.Background(), executable, "", canonical+"&authuser=9", cookieFile, "1")
	if err != nil || preview.SourceURL != canonical || len(preview.Videos) != 1 {
		t.Fatalf("extract: %+v %v", preview, err)
	}
	args, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(args), "--cookies\n"+cookieFile+"\n--\n"+canonical+"&authuser=1\n") {
		t.Fatal("selected account index was not passed to yt-dlp")
	}
}
