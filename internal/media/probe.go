package media

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type probeResult struct {
	Format struct {
		Name     string `json:"format_name"`
		Duration string `json:"duration"`
	} `json:"format"`
	Streams []struct {
		Index       int    `json:"index"`
		CodecType   string `json:"codec_type"`
		CodecName   string `json:"codec_name"`
		Width       int    `json:"width"`
		Height      int    `json:"height"`
		Disposition struct {
			Default     int `json:"default"`
			AttachedPic int `json:"attached_pic"`
		} `json:"disposition"`
	} `json:"streams"`
}

// Probe 使用指定的 FFprobe 子进程读取文件元数据，不读取媒体主体到内存。
func Probe(ctx context.Context, ffprobePath, inputPath string) (MediaInfo, error) {
	info, err := probe(ctx, ffprobePath, inputPath)
	if err != nil {
		return MediaInfo{}, err
	}
	if len(info.VideoStreams) == 0 {
		return MediaInfo{}, ErrNoVideo
	}
	return info, nil
}

// ProbeOutput parses an output file whose valid streams are checked by its caller.
func ProbeOutput(ctx context.Context, ffprobePath, inputPath string) (MediaInfo, error) {
	return probe(ctx, ffprobePath, inputPath)
}

func probe(ctx context.Context, ffprobePath, inputPath string) (MediaInfo, error) {
	absPath, err := filepath.Abs(inputPath)
	if err != nil {
		return MediaInfo{}, fmt.Errorf("resolve input path: %w", err)
	}
	info, err := os.Stat(absPath)
	if err != nil {
		return MediaInfo{}, fmt.Errorf("stat input: %w", err)
	}
	if !info.Mode().IsRegular() {
		return MediaInfo{}, fmt.Errorf("%w: input is not a regular file", ErrInvalidInput)
	}
	command := exec.CommandContext(ctx, ffprobePath, "-v", "error", "-show_format", "-show_streams", "-of", "json", absPath)
	data, err := command.Output()
	if err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) {
			return MediaInfo{}, fmt.Errorf("ffprobe failed: %s", strings.TrimSpace(string(exitError.Stderr)))
		}
		return MediaInfo{}, fmt.Errorf("run ffprobe: %w", err)
	}
	return ParseProbeJSON(data, absPath, info.Size())
}

// ParseProbeJSON 验证 FFprobe 元数据并移除封面图流。
func ParseProbeJSON(data []byte, inputPath string, size int64) (MediaInfo, error) {
	var result probeResult
	if err := json.Unmarshal(data, &result); err != nil {
		return MediaInfo{}, fmt.Errorf("decode ffprobe metadata: %w", err)
	}
	info := MediaInfo{
		Path:               inputPath,
		Name:               filepath.Base(inputPath),
		Size:               size,
		Container:          result.Format.Name,
		Duration:           parseDuration(result.Format.Duration),
		SelectedAudioIndex: -1,
	}
	for _, raw := range result.Streams {
		switch raw.CodecType {
		case "video":
			stream := Stream{Index: raw.Index, Kind: raw.CodecType, Codec: raw.CodecName, Width: raw.Width, Height: raw.Height, AttachedPicture: raw.Disposition.AttachedPic != 0}
			if !stream.AttachedPicture {
				info.VideoStreams = append(info.VideoStreams, stream)
			}
		case "audio":
			info.AudioStreams = append(info.AudioStreams, Stream{Index: raw.Index, Kind: raw.CodecType, Codec: raw.CodecName, Default: raw.Disposition.Default != 0})
		}
	}
	for _, stream := range info.AudioStreams {
		if info.SelectedAudioIndex < 0 || stream.Default {
			info.SelectedAudioIndex = stream.Index
		}
		if stream.Default {
			break
		}
	}
	return info, nil
}

func parseDuration(value string) time.Duration {
	seconds, err := strconv.ParseFloat(value, 64)
	if err != nil || seconds <= 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return 0
	}
	return time.Duration(seconds * float64(time.Second))
}
