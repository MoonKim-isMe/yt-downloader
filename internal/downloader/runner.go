package downloader

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

type Result struct{ FinalPath string }
type Runner func(context.Context, Request, func(Progress)) (Result, error)

// Execute runs yt-dlp without a shell. Raw stderr is never forwarded to the UI,
// because it may contain signed media URLs or other private data.
func Execute(tools Tools) Runner {
	return func(ctx context.Context, request Request, report func(Progress)) (Result, error) {
		r, err := Validate(request)
		if err != nil {
			return Result{}, err
		}
		spec, err := BuildCommand(tools, r)
		if err != nil {
			return Result{}, err
		}
		if err := os.MkdirAll(r.OutputDir, 0o700); err != nil {
			return Result{}, fmt.Errorf("저장 폴더를 준비하지 못했습니다: %w", err)
		}
		command := exec.CommandContext(ctx, spec.Path, spec.Args...)
		// If yt-dlp spawns FFmpeg, the CLI must be able to find both executables.
		command.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8", "PATH="+filepath.Dir(tools.FFmpeg)+string(os.PathListSeparator)+os.Getenv("PATH"))
		stdout, err := command.StdoutPipe()
		if err != nil {
			return Result{}, err
		}
		stderr, err := command.StderrPipe()
		if err != nil {
			return Result{}, err
		}
		if err := command.Start(); err != nil {
			return Result{}, fmt.Errorf("yt-dlp를 실행할 수 없습니다: %w", err)
		}
		var wg sync.WaitGroup
		var mu sync.Mutex
		var finalPath, title, date, diagnostic string
		var parseErr error
		read := func(reader io.Reader) {
			defer wg.Done()
			scanner := bufio.NewScanner(reader)
			scanner.Buffer(make([]byte, 64*1024), 1024*1024)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if p, ok := ParseProgress(line); ok {
					if report != nil {
						report(p)
					}
					continue
				}
				mu.Lock()
				switch {
				case strings.HasPrefix(line, finalPathPrefix):
					finalPath = strings.TrimSpace(strings.TrimPrefix(line, finalPathPrefix))
				case strings.HasPrefix(line, titlePrefix):
					raw := strings.TrimSpace(strings.TrimPrefix(line, titlePrefix))
					var value string
					if json.Unmarshal([]byte(raw), &value) == nil {
						title = value
					}
				case strings.HasPrefix(line, datePrefix):
					date = strings.TrimSpace(strings.TrimPrefix(line, datePrefix))
				default:
					if strings.Contains(strings.ToLower(line), "error:") {
						diagnostic = line
					}
				}
				mu.Unlock()
			}
			if err := scanner.Err(); err != nil {
				mu.Lock()
				parseErr = err
				mu.Unlock()
			}
		}
		wg.Add(2)
		go read(stdout)
		go read(stderr)
		// Wait before completing the pipeline; all output is read concurrently.
		wg.Wait()
		processErr := command.Wait()
		if ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		if processErr != nil {
			return Result{}, classifyFailure(processErr, diagnostic)
		}
		if parseErr != nil {
			return Result{}, fmt.Errorf("다운로드 실행 결과를 읽지 못했습니다: %w", parseErr)
		}
		if finalPath == "" {
			return Result{}, errors.New("다운로드 결과 파일 경로를 확인하지 못했습니다")
		}
		stat, err := os.Stat(finalPath)
		if err != nil || stat.IsDir() || stat.Size() == 0 {
			return Result{}, errors.New("완료된 다운로드 파일을 찾을 수 없습니다")
		}
		if r.Mode == "mp3" {
			if title == "" {
				title = r.Title
			}
			if date == "" {
				date = r.PublishDate
			}
			if err := ApplyMP3Metadata(ctx, tools.FFmpeg, finalPath, title, date); err != nil {
				return Result{FinalPath: finalPath}, fmt.Errorf("MP3 파일은 저장했지만 메타데이터 기록에 실패했습니다: %w", err)
			}
		}
		return Result{FinalPath: finalPath}, nil
	}
}

func classifyFailure(err error, diagnostic string) error {
	if errors.Is(err, context.Canceled) {
		return err
	}
	low := strings.ToLower(diagnostic)
	switch {
	case strings.Contains(low, "sign in"), strings.Contains(low, "login"), strings.Contains(low, "cookies"), strings.Contains(low, "403 forbidden"):
		return errors.New("로그인이 필요하거나 접근 권한이 없는 영상입니다. 인증은 Phase 5에서 지원합니다")
	case strings.Contains(low, "private video"), strings.Contains(low, "video unavailable"), strings.Contains(low, "not available"):
		return errors.New("영상이 비공개이거나 현재 재생할 수 없습니다")
	case strings.Contains(low, "429"), strings.Contains(low, "too many requests"):
		return errors.New("요청 제한이 발생했습니다. 잠시 후 재시도해 주세요")
	case strings.Contains(low, "requested format"):
		return errors.New("요청한 영상 형식으로 저장할 수 없습니다")
	default:
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return errors.New("yt-dlp 다운로드가 실패했습니다 (종료 코드 " + strconv.Itoa(exit.ExitCode()) + ")")
		}
		return errors.New("yt-dlp 다운로드가 실패했습니다")
	}
}
