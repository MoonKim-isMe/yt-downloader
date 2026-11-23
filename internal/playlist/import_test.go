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
	for _, part := range []string{"--flat-playlist", "--dump-single-json", "--skip-download", "--ignore-config"} {
		if !strings.Contains(content, part) {
			t.Fatalf("missing %s from arguments: %s", part, content)
		}
	}
}
