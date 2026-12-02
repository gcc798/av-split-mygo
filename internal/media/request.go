package media

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// ValidateRequest 在启动子进程前校验输入、输出目录和格式白名单。
func ValidateRequest(request Request, info MediaInfo) error {
	if request.InputPath == "" || filepath.Clean(request.InputPath) != filepath.Clean(info.Path) {
		return fmt.Errorf("%w: input path does not match probed media", ErrInvalidInput)
	}
	if len(request.VideoFormats) == 0 && len(request.AudioFormats) == 0 {
		return fmt.Errorf("select at least one output format")
	}
	if err := validateVideoFormats(request.VideoFormats); err != nil {
		return err
	}
	if err := validateAudioFormats(request.AudioFormats); err != nil {
		return err
	}
	if len(request.AudioFormats) > 0 && info.SelectedAudioIndex < 0 {
		return ErrNoAudio
	}
	if request.OutputDirectory == "" {
		return fmt.Errorf("output directory is required")
	}
	infoOnDisk, err := os.Stat(request.OutputDirectory)
	if err != nil {
		return fmt.Errorf("stat output directory: %w", err)
	}
	if !infoOnDisk.IsDir() {
		return fmt.Errorf("output path is not a directory")
	}
	testFile, err := os.CreateTemp(request.OutputDirectory, ".av-split-write-test-*")
	if err != nil {
		return fmt.Errorf("output directory is not writable: %w", err)
	}
	name := testFile.Name()
	if err := testFile.Close(); err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("close output permission probe: %w", err)
	}
	if err := os.Remove(name); err != nil {
		return fmt.Errorf("remove output permission probe: %w", err)
	}
	return nil
}

// VideoArguments 返回只映射首条实际视频流且禁用音轨的参数。
func VideoArguments(inputPath string, streamIndex int, format VideoFormat, outputPath string) ([]string, error) {
	if !slices.Contains([]VideoFormat{VideoMP4, VideoMOV, VideoMKV, VideoAVI}, format) {
		return nil, fmt.Errorf("unsupported video format %q", format)
	}
	return []string{"-hide_banner", "-nostdin", "-y", "-i", inputPath, "-map", fmt.Sprintf("0:%d", streamIndex), "-an", "-c:v", "copy", "-progress", "pipe:1", "-stats_period", "0.2", "-nostats", outputPath}, nil
}

// AudioArguments 返回从指定音轨生成一种固定编码方案的参数。
func AudioArguments(inputPath string, streamIndex int, format AudioFormat, outputPath string) ([]string, error) {
	args := []string{"-hide_banner", "-nostdin", "-y", "-i", inputPath, "-map", fmt.Sprintf("0:%d", streamIndex), "-vn"}
	switch format {
	case AudioMP3:
		args = append(args, "-c:a", "libmp3lame", "-b:a", "192k")
	case AudioWAV:
		args = append(args, "-c:a", "pcm_s16le")
	case AudioM4A:
		args = append(args, "-c:a", "aac", "-b:a", "192k")
	case AudioAAC:
		args = append(args, "-c:a", "aac", "-b:a", "192k")
	case AudioFLAC:
		args = append(args, "-c:a", "flac")
	default:
		return nil, fmt.Errorf("unsupported audio format %q", format)
	}
	return append(args, "-progress", "pipe:1", "-stats_period", "0.2", "-nostats", outputPath), nil
}

func validateVideoFormats(formats []VideoFormat) error {
	seen := make(map[VideoFormat]bool, len(formats))
	for _, format := range formats {
		if !slices.Contains([]VideoFormat{VideoMP4, VideoMOV, VideoMKV, VideoAVI}, format) {
			return fmt.Errorf("unsupported video format %q", format)
		}
		if seen[format] {
			return fmt.Errorf("duplicate video format %q", format)
		}
		seen[format] = true
	}
	return nil
}

func validateAudioFormats(formats []AudioFormat) error {
	seen := make(map[AudioFormat]bool, len(formats))
	for _, format := range formats {
		if !slices.Contains([]AudioFormat{AudioMP3, AudioWAV, AudioM4A, AudioAAC, AudioFLAC}, format) {
			return fmt.Errorf("unsupported audio format %q", format)
		}
		if seen[format] {
			return fmt.Errorf("duplicate audio format %q", format)
		}
		seen[format] = true
	}
	return nil
}
