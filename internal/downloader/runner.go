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

	"github.com/MoonKim-isMe/yt-downloader/internal/process"
)

type Result struct{ FinalPath string }
type Runner func(context.Context, Request, func(Progress)) (Result, error)

// Execute runs yt-dlp without a shell. Raw stderr is never forwarded to the UI,
// because it may contain signed media URLs or other private data.
// Execute performs one normal download. Only a confirmed HLS fragment-transfer
// failure can trigger one FFmpeg HLS fallback; auth and access failures never do.
func Execute(tools Tools) Runner {
    first := executeOnce(tools)
    return func(ctx context.Context, request Request, report func(Progress)) (Result, error) {
        result, err := first(ctx, request, report)
        var failure *Failure
        if err != nil && request.Segment == nil && !tools.ForceFFmpegHLS &&
            ctx.Err() == nil && errors.As(err, &failure) && failure.Code == "stream" {
            alternative := tools
            alternative.ForceFFmpegHLS = true
            return executeOnce(alternative)(ctx, request, report)
        }
        return result, err
    }
}

func executeOnce(tools Tools) Runner {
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
		command := process.CommandContext(ctx, spec.Path, spec.Args...)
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
		// Publish the completed file without its internal video-ID suffix.
		// The transfer template retains the ID so distinct videos with identical
		// titles cannot share partial files or overwrite one another.
		finalPath, err = publishTitleOnlyFile(finalPath, r)
		if err != nil {
			return Result{}, fmt.Errorf("완료 파일 이름 변경 실패: %w", err)
		}
		if r.Mode == "mp3" {
			if title == "" {
				title = r.Title
			}
			if date == "" || date == "NA" {
				date = r.PublishDate
			}
			if err := ApplyMP3Metadata(ctx, tools.FFmpeg, finalPath, title, r.PlaylistName, date); err != nil {
				return Result{FinalPath: finalPath}, fmt.Errorf("MP3 파일은 저장했지만 메타데이터 기록에 실패했습니다: %w", err)
			}
		}
		return Result{FinalPath: finalPath}, nil
	}
}

// Failure is a deliberately sanitized error; raw yt-dlp stderr can contain
// signed URLs, authentication material, or local cookie-file paths.
type Failure struct {
    Code string
    Message string
}
func (f *Failure) Error() string { return f.Message }

func classifyFailure(err error, diagnostic string) error {
    if errors.Is(err, context.Canceled) { return err }
    low := strings.ToLower(diagnostic)
    fail := func(code, msg string) error { return &Failure{Code: code, Message: msg} }
    switch {
    case strings.Contains(low,"sign in"), strings.Contains(low,"log in"), strings.Contains(low,"login"),
        strings.Contains(low,"confirm you're not a bot"), strings.Contains(low,"cookies"),
        strings.Contains(low,"authentication required"):
        return fail("auth", "YouTube 로그인이 필요하거나 인증이 만료되었습니다. 설정에서 인증 프로필을 확인해 주세요")
    case strings.Contains(low,"members-only"), strings.Contains(low,"members only"),
        strings.Contains(low,"private video"), strings.Contains(low,"this video is private"):
        return fail("access", "비공개 또는 멤버십 전용 영상입니다. 접근 권한을 확인해 주세요")
    case strings.Contains(low,"not available in your country"), strings.Contains(low,"not available in your region"):
        return fail("region", "현재 지역에서는 접근할 수 없는 영상입니다")
    case strings.Contains(low,"403 forbidden"), strings.Contains(low,"http error 403"),
        strings.Contains(low,"access denied"), strings.Contains(low,"permission denied"):
        return fail("access", "영상 또는 스트림 접근이 거부되었습니다. 계정 권한과 쿠키 상태를 확인해 주세요")
    case strings.Contains(low,"429"), strings.Contains(low,"too many requests"):
        return fail("rate_limit", "요청 제한이 발생했습니다. 잠시 후 다시 시도해 주세요")
    case strings.Contains(low,"failed to download fragment"),
        strings.Contains(low,"unable to download fragment"),
        strings.Contains(low,"fragment retries exhausted"),
        strings.Contains(low,"error downloading segment"):
        return fail("stream", "HLS/DASH 조각 다운로드가 실패했습니다. 네트워크 또는 스트림 상태를 확인해 주세요")
    case strings.Contains(low,"requested format"):
        return fail("format", "요청한 영상 형식으로 저장할 수 없습니다")
    case strings.Contains(low,"video unavailable"), strings.Contains(low,"not available"):
        return fail("unavailable", "현재 재생하거나 다운로드할 수 없는 영상입니다")
    case strings.Contains(low,"timed out"), strings.Contains(low,"connection reset"):
        return fail("network", "네트워크 연결이 불안정하여 다운로드에 실패했습니다")
    default:
        var exit *exec.ExitError
        if errors.As(err, &exit) {
            return fail("unknown", "yt-dlp 다운로드가 실패했습니다 (종료 코드 "+strconv.Itoa(exit.ExitCode())+")")
        }
        return fail("unknown", "yt-dlp 다운로드가 실패했습니다")
    }
}
