package downloader

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MoonKim-isMe/yt-downloader/internal/process"
)

// ApplyMP3Metadata uses stream copy, preserving the MP3 audio without re-encoding.
// It also preserves the original until a validated replacement exists.
func ApplyMP3Metadata(ctx context.Context, ffmpeg, path, title, album, date string) error {
	title = strings.TrimSpace(title)
	album = strings.TrimSpace(album)
	date = strings.TrimSpace(date)
	if len([]rune(title)) > 200 {
		return errors.New("영상 제목이 너무 깁니다")
	}
	if len([]rune(album)) > 200 || strings.ContainsRune(album, '\x00') {
		return errors.New("재생목록 이름이 올바르지 않습니다")
	}
	if date != "" {
		m := datePattern.FindStringSubmatch(date)
		if m == nil {
			return errors.New("게시일 형식이 올바르지 않습니다")
		}
		t, err := time.Parse("2006-01-02", m[1]+"-"+m[2]+"-"+m[3])
		if err != nil {
			return err
		}
		date = t.Format("2006-01-02")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".yt-metadata-*.mp3")
	if err != nil {
		return err
	}
	tempPath := tmp.Name()
	_ = tmp.Close()
	defer os.Remove(tempPath)
	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin", "-y", "-i", path, "-map", "0", "-c", "copy", "-map_metadata", "0"}
	if title != "" {
		args = append(args, "-metadata", "title="+title)
	}
	// An unlinked video must not inherit an unrelated album tag.
	args = append(args, "-metadata", "album="+album)
	if date != "" {
		args = append(args, "-metadata", "date="+date)
	}
	args = append(args, tempPath)
	command := process.CommandContext(ctx, ffmpeg, args...)
	if err := command.Run(); err != nil {
		return fmt.Errorf("FFmpeg 메타데이터 처리 실패: %w", err)
	}
	stat, err := os.Stat(tempPath)
	if err != nil || stat.Size() == 0 {
		return errors.New("MP3 메타데이터 결과가 비어 있습니다")
	}
	backup := path + ".metadata-backup"
	if _, err := os.Stat(backup); err == nil {
		return errors.New("기존 메타데이터 백업 파일이 존재합니다")
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(path, backup); err != nil {
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		_ = os.Rename(backup, path)
		return err
	}
	_ = os.Remove(backup)
	return nil
}
