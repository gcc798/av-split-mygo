package media

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"av-split-mygo/internal/ffmpeg"
	"av-split-mygo/internal/fileutil"
)

// TaskProgress reports real FFmpeg media time and equal-weight overall progress.
type TaskProgress struct {
	Format          string        // 当前处理的输出格式。
	Duration        time.Duration // 输入媒体时长，未知时为零。
	Processed       time.Duration // FFmpeg 报告的媒体时间。
	Completed       int           // 已结束的输出任务数，失败任务也计入。
	Succeeded       int           // 已成功发布的输出文件数。
	Total           int           // 请求中的输出任务总数。
	OverallFraction float64       // 整体进度；时长未知时为 -1。
}

type outputTask struct {
	format    string
	extension string
	video     VideoFormat
	audio     AudioFormat
}

// Split 串行处理每个格式，验证输出流后才以不覆盖的方式发布。
func Split(ctx context.Context, ffmpegPath, ffprobePath string, request Request, info MediaInfo, onProgress func(TaskProgress)) (SplitResult, error) {
	if err := ValidateRequest(request, info); err != nil {
		return SplitResult{}, err
	}
	tasks := outputTasks(request, info.Name)
	result := SplitResult{Outputs: make([]OutputResult, 0, len(tasks))}
	completed, succeeded := 0, 0
	var lastFraction float64
	for _, task := range tasks {
		if ctx.Err() != nil {
			result.Cancelled = true
			break
		}
		tempPath, err := fileutil.CreateOutputTemp(request.OutputDirectory, task.extension)
		if err == nil {
			err = runTask(ctx, ffmpegPath, task, request.InputPath, info, tempPath, func(processed time.Duration) {
				fraction := taskFraction(processed, info.Duration)
				overall := -1.0
				if fraction >= 0 {
					candidate := (float64(completed) + fraction) / float64(len(tasks))
					lastFraction = max(lastFraction, min(candidate, 0.999999))
					overall = lastFraction
				}
				if onProgress != nil {
					onProgress(TaskProgress{Format: task.format, Duration: info.Duration, Processed: processed, Completed: completed, Succeeded: succeeded, Total: len(tasks), OverallFraction: overall})
				}
			})
		}
		if err == nil {
			err = validateOutput(ctx, ffprobePath, tempPath, task.video != "")
		}
		published := ""
		if err == nil {
			inputStem := strings.TrimSuffix(filepath.Base(info.Name), filepath.Ext(info.Name))
			kind := "audio"
			if task.video != "" {
				kind = "video"
			}
			published, err = fileutil.PublishNoReplace(tempPath, request.OutputDirectory, inputStem+"_"+kind, task.extension)
		}
		if err != nil && tempPath != "" {
			_ = os.Remove(tempPath)
		}
		result.Outputs = append(result.Outputs, OutputResult{Format: task.format, Path: published, Err: err})
		completed++
		if err == nil {
			succeeded++
		}
		if ctx.Err() != nil {
			result.Cancelled = true
			break
		}
		if onProgress != nil {
			fraction := float64(completed) / float64(len(tasks))
			lastFraction = max(lastFraction, fraction)
			onProgress(TaskProgress{Format: task.format, Duration: info.Duration, Processed: info.Duration, Completed: completed, Succeeded: succeeded, Total: len(tasks), OverallFraction: lastFraction})
		}
	}
	return result, nil
}

func outputTasks(request Request, inputName string) []outputTask {
	tasks := make([]outputTask, 0, len(request.VideoFormats)+len(request.AudioFormats))
	for _, format := range request.VideoFormats {
		tasks = append(tasks, outputTask{format: strings.ToUpper(string(format)), extension: "." + string(format), video: format})
	}
	for _, format := range request.AudioFormats {
		tasks = append(tasks, outputTask{format: strings.ToUpper(string(format)), extension: "." + string(format), audio: format})
	}
	return tasks
}

func runTask(ctx context.Context, ffmpegPath string, task outputTask, inputPath string, info MediaInfo, outputPath string, progress func(time.Duration)) error {
	var args []string
	var err error
	if task.video != "" {
		args, err = VideoArguments(inputPath, info.VideoStreams[0].Index, task.video, outputPath)
	} else {
		args, err = AudioArguments(inputPath, info.SelectedAudioIndex, task.audio, outputPath)
	}
	if err != nil {
		return err
	}
	if err := ffmpeg.Run(ctx, ffmpegPath, args, func(update ffmpeg.Progress) { progress(update.Time) }); err != nil {
		if task.video == "" || ctx.Err() != nil {
			return err
		}
		args = replaceVideoCopy(args)
		return ffmpeg.Run(ctx, ffmpegPath, args, func(update ffmpeg.Progress) { progress(update.Time) })
	}
	return nil
}

func replaceVideoCopy(args []string) []string {
	updated := slices.Clone(args)
	for i := 0; i+1 < len(updated); i++ {
		if updated[i] == "-c:v" && updated[i+1] == "copy" {
			updated[i+1] = "mpeg4"
			updated = slices.Insert(updated, i+2, "-q:v", "3")
			return updated
		}
	}
	return updated
}

func validateOutput(ctx context.Context, ffprobePath, path string, wantVideo bool) error {
	info, err := ProbeOutput(ctx, ffprobePath, path)
	if err != nil {
		return fmt.Errorf("verify output streams: %w", err)
	}
	fileInfo, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat output: %w", err)
	}
	if !fileInfo.Mode().IsRegular() || fileInfo.Size() == 0 {
		return fmt.Errorf("output file is empty or invalid")
	}
	if wantVideo && (len(info.VideoStreams) == 0 || len(info.AudioStreams) != 0) {
		return fmt.Errorf("video output must contain video and no audio stream")
	}
	if !wantVideo && (len(info.AudioStreams) == 0 || len(info.VideoStreams) != 0) {
		return fmt.Errorf("audio output must contain audio and no video stream")
	}
	return nil
}

func taskFraction(processed, duration time.Duration) float64 {
	if duration <= 0 || processed < 0 {
		return -1
	}
	fraction := float64(processed) / float64(duration)
	if math.IsNaN(fraction) || math.IsInf(fraction, 0) {
		return -1
	}
	return max(0, min(fraction, 1))
}
