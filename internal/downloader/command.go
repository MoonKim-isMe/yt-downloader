package downloader

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/MoonKim-isMe/yt-downloader/internal/auth"
)

const progressPrefix = "__YT_PROGRESS__"
const finalPathPrefix = "__YT_FILE__"
const titlePrefix = "__YT_TITLE__"
const datePrefix = "__YT_UPLOAD_DATE__"

type Tools struct {
    YTDLP, Deno, FFmpeg, FFprobe string
    AuthProfile *auth.Profile
    ForceFFmpegHLS bool
}

type Command struct {
	Path string
	Args []string
	Env  []string
}

func BuildCommand(tools Tools, req Request) (Command, error) {
	r, err := Validate(req)
	if err != nil {
		return Command{}, err
	}
	if tools.YTDLP == "" || tools.FFmpeg == "" || tools.FFprobe == "" {
		return Command{}, errors.New("yt-dlp, FFmpeg, FFprobe가 필요합니다")
	}
	args := []string{
		"--ignore-config", "--encoding", "utf-8", "--no-simulate", "--no-playlist",
		"--progress", "--newline", "--color", "never", "--progress-delta", "0.5",
		"--no-overwrites", "--continue", "--no-keep-fragments", "--windows-filenames",
		"--retries", "3", "--fragment-retries", "5", "--extractor-retries", "3", "--socket-timeout", "30",
        "--retry-sleep", "http:exp=1:10", "--retry-sleep", "fragment:exp=1:10",
        "--abort-on-unavailable-fragments",
		"--concurrent-fragments", strconv.Itoa(r.Fragments),
		"--progress-template", "download:" + progressPrefix + "%(progress.status)s\t%(progress.downloaded_bytes)s\t%(progress.total_bytes)s\t%(progress.total_bytes_estimate)s\t%(progress.speed)s\t%(progress.eta)s\t%(progress._percent_str)s",
		"--print", "after_move:" + finalPathPrefix + "%(filepath)s",
		"--print", "after_move:" + titlePrefix + "%(title)j",
		"--print", "after_move:" + datePrefix + "%(upload_date)s",
		"--paths", r.OutputDir,
		"--output", "%(title).180B [%(id)s].%(ext)s", // replaced below for clips
	}
	// Keep the ID in the internal transfer name for safe concurrent downloads
	// and retries. The runner removes it from the completed filename.
	// A unique section suffix avoids collisions with the full media file.
	template := "%(title).180B [%(id)s].%(ext)s"
	if r.Segment != nil {
		template = fmt.Sprintf("%%(title).160B [%%(id)s] [clip-%d-%d].%%(ext)s", r.Segment.StartSeconds, r.Segment.EndSeconds)
	}
	args[len(args)-1] = template
    if tools.AuthProfile != nil {
        authArgs, err := tools.AuthProfile.Args()
        if err != nil { return Command{}, err }
        args = append(args, authArgs...)
    }
    if tools.ForceFFmpegHLS {
        args = append(args, "--downloader", "m3u8:ffmpeg")
    }
	if r.RateLimitKiB > 0 {
		args = append(args, "--limit-rate", strconv.FormatInt(r.RateLimitKiB*1024, 10))
	}
	if tools.Deno != "" {
		args = append(args, "--js-runtimes", "deno:"+tools.Deno)
	}
	if r.Mode == "mp3" {
		args = append(args, "--format", "bestaudio/best", "--extract-audio", "--audio-format", "mp3", "--audio-quality", "0")
	} else {
		args = append(args, "--format", "bv*+ba/b", "--merge-output-format", r.Format, "--remux-video", r.Format)
	}
	if r.Segment != nil {
		start, end := clock(r.Segment.StartSeconds), clock(r.Segment.EndSeconds)
		args = append(args, "--download-sections", "*"+start+"-"+end)
		if r.Mode == "video" {
			args = append(args, "--force-keyframes-at-cuts")
		}
	}
	// yt-dlp's --ffmpeg-location accepts a directory containing both tools.
	if filepath.Dir(tools.FFmpeg) == filepath.Dir(tools.FFprobe) {
		args = append(args, "--ffmpeg-location", filepath.Dir(tools.FFmpeg))
	} else {
		return Command{}, errors.New("FFmpeg와 FFprobe가 동일한 디렉터리에 있어야 합니다")
	}
	args = append(args, "--", "https://www.youtube.com/watch?v="+r.VideoID)
	return Command{Path: tools.YTDLP, Args: args}, nil
}

func clock(s int64) string { return fmt.Sprintf("%02d:%02d:%02d", s/3600, (s/60)%60, s%60) }

func ParseProgress(line string) (Progress, bool) {
	i := strings.Index(line, progressPrefix)
	if i < 0 {
		return Progress{}, false
	}
	fields := strings.Split(strings.TrimSpace(line[i+len(progressPrefix):]), "\t")
	if len(fields) < 7 {
		return Progress{}, false
	}
	getInt := func(s string) int64 { v, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64); return v }
	getFloat := func(s string) float64 { v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64); return v }
	p := Progress{DownloadedBytes: getInt(fields[1]), TotalBytes: getInt(fields[2]), SpeedBytes: getFloat(fields[4]), ETASeconds: getInt(fields[5])}
	if p.TotalBytes <= 0 {
		p.TotalBytes = getInt(fields[3])
	}
	if p.TotalBytes > 0 {
		p.Percent = 100 * float64(p.DownloadedBytes) / float64(p.TotalBytes)
	} else {
		p.Percent = getFloat(strings.TrimSuffix(strings.TrimSpace(fields[6]), "%"))
	}
	if p.Percent < 0 {
		p.Percent = 0
	}
	if p.Percent > 100 {
		p.Percent = 100
	}
	return p, true
}
