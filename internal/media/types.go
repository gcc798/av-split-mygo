package media

import (
	"errors"
	"time"
)

var (
	ErrInvalidInput = errors.New("invalid media input")
	ErrNoVideo      = errors.New("no video stream")
	ErrNoAudio      = errors.New("no audio stream")
)

// VideoFormat 是后端允许生成的视频容器格式。
type VideoFormat string

// AudioFormat 是后端允许生成的独立音频格式。
type AudioFormat string

const (
	VideoMP4 VideoFormat = "mp4"
	VideoMOV VideoFormat = "mov"
	VideoMKV VideoFormat = "mkv"
	VideoAVI VideoFormat = "avi"

	AudioMP3  AudioFormat = "mp3"
	AudioWAV  AudioFormat = "wav"
	AudioM4A  AudioFormat = "m4a"
	AudioAAC  AudioFormat = "aac"
	AudioFLAC AudioFormat = "flac"
)

// Stream 描述通过 FFprobe 确认的一条媒体流。
type Stream struct {
	Index           int    // FFmpeg 输入文件内的流索引。
	Kind            string // 流类型，仅包含有效视频或音频。
	Codec           string // FFprobe 返回的编码器名称。
	Width           int    // 视频宽度，单位为像素；音频流为零。
	Height          int    // 视频高度，单位为像素；音频流为零。
	Default         bool   // 是否被源文件标记为默认音轨。
	AttachedPicture bool   // 是否为封面图而非实际视频内容。
}

// MediaInfo 保存已校验的输入文件及其有效媒体流信息。
type MediaInfo struct {
	Path               string        // 输入文件绝对路径。
	Name               string        // 输入文件名。
	Size               int64         // 输入文件大小，单位为字节。
	Container          string        // FFprobe 返回的容器格式名称。
	Duration           time.Duration // 已知时长；未知或无效时为零。
	VideoStreams       []Stream      // 排除封面图后的有效视频流。
	AudioStreams       []Stream      // 有效音轨，按源文件顺序排列。
	SelectedAudioIndex int           // 默认音轨或第一条有效音轨的流索引。
}

// Request 描述一次单视频、多格式的分离请求。
type Request struct {
	InputPath       string        // 输入视频绝对路径。
	VideoFormats    []VideoFormat // 要生成的视频容器白名单值。
	AudioFormats    []AudioFormat // 要生成的音频格式白名单值。
	OutputDirectory string        // 已存在且可写的输出目录。
}

// OutputResult 描述一个格式输出任务的完成结果。
type OutputResult struct {
	Format string // 已处理的格式。
	Path   string // 成功发布的完整路径；失败时为空。
	Err    error  // 失败原因；成功时为空。
}

// SplitResult 汇总一组串行输出任务的独立结果。
type SplitResult struct {
	Outputs   []OutputResult // 每种格式各有一个结果。
	Cancelled bool           // 是否因用户取消而提前结束。
}
