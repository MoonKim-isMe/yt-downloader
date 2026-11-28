package toolchain

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/MoonKim-isMe/yt-downloader/internal/process"
)

type ToolStatus struct {
	Name      string `json:"name"`
	Path      string `json:"path,omitempty"`
	Version   string `json:"version,omitempty"`
	Source    string `json:"source,omitempty"`
	Available bool   `json:"available"`
	Error     string `json:"error,omitempty"`
}

type ToolchainStatus struct {
	YTDLP         ToolStatus `json:"ytDlp"`
	Deno          ToolStatus `json:"deno"`
	FFmpeg        ToolStatus `json:"ffmpeg"`
	FFprobe       ToolStatus `json:"ffprobe"`
	DownloadReady bool       `json:"downloadReady"`
	MergeReady    bool       `json:"mergeReady"`
}

func ManagedToolsDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		return "", fmt.Errorf("실행 도구 보관 위치를 찾을 수 없습니다: %w", err)
	}
	return filepath.Join(base, "YouTube Player & Downloader", "tools"), nil
}

func InspectAll(ctx context.Context) ToolchainStatus {
	dir, _ := ManagedToolsDir()
	s := ToolchainStatus{
		YTDLP:   inspect(ctx, dir, "yt-dlp", "--version"),
		Deno:    inspect(ctx, dir, "deno", "--version"),
		FFmpeg:  inspect(ctx, dir, "ffmpeg", "-version"),
		FFprobe: inspect(ctx, dir, "ffprobe", "-version"),
	}
	s.DownloadReady = s.YTDLP.Available && s.Deno.Available && s.FFmpeg.Available && s.FFprobe.Available
	s.MergeReady = s.FFmpeg.Available && s.FFprobe.Available
	return s
}

func inspect(parent context.Context, managedDir, name, versionFlag string) ToolStatus {
	result := ToolStatus{Name: name}
	file := name
	if runtime.GOOS == "windows" {
		file += ".exe"
	}
	candidates := []struct{ path, source string }{}
	if managedDir != "" {
		candidates = append(candidates, struct{ path, source string }{filepath.Join(managedDir, file), "bundled"})
	}
	if found, err := exec.LookPath(file); err == nil {
		candidates = append(candidates, struct{ path, source string }{found, "PATH"})
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate.path); err != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(parent, 7*time.Second)
		cmd := process.CommandContext(ctx, candidate.path, versionFlag)
		out, err := cmd.CombinedOutput()
		cancel()
		if err != nil {
			result.Error = fmt.Sprintf("버전 확인 실패: %v", err)
			continue
		}
		lines := strings.SplitN(strings.TrimSpace(string(out)), "\n", 2)
		version := ""
		if len(lines) > 0 {
			version = strings.TrimSpace(lines[0])
		}
		return ToolStatus{Name: name, Path: candidate.path, Version: version, Source: candidate.source, Available: true}
	}
	if result.Error == "" {
		result.Error = "실행 도구가 준비되지 않았습니다"
	}
	return result
}
