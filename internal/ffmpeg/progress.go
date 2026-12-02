package ffmpeg

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxErrorLogBytes = 64 * 1024

// Progress contains the latest machine-readable progress reported by FFmpeg.
type Progress struct {
	Time  time.Duration // 媒体时间轴位置。
	Speed string        // FFmpeg 报告的处理速度。
	Done  bool          // 当前输出任务是否已结束。
}

// Run starts one FFmpeg process, drains both pipes, and reports progress.
func Run(ctx context.Context, executable string, args []string, onProgress func(Progress)) error {
	command := exec.CommandContext(ctx, executable, args...)
	configureCommand(command)
	stdout, err := command.StdoutPipe()
	if err != nil {
		return fmt.Errorf("open ffmpeg progress pipe: %w", err)
	}
	stderr, err := command.StderrPipe()
	if err != nil {
		return fmt.Errorf("open ffmpeg error pipe: %w", err)
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("start ffmpeg: %w", err)
	}
	var logTail tailBuffer
	readerErrors := make(chan error, 2)
	var readers sync.WaitGroup
	readers.Go(func() {
		readerErrors <- readProgress(stdout, onProgress)
	})
	readers.Go(func() {
		readerErrors <- copyTail(&logTail, stderr)
	})
	waitErr := command.Wait()
	readers.Wait()
	close(readerErrors)
	for readErr := range readerErrors {
		if readErr != nil {
			return fmt.Errorf("read ffmpeg output: %w", readErr)
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if waitErr != nil {
		if detail := logTail.String(); detail != "" {
			return fmt.Errorf("ffmpeg failed: %s", detail)
		}
		return fmt.Errorf("ffmpeg failed: %w", waitErr)
	}
	return nil
}

func readProgress(reader io.Reader, callback func(Progress)) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), 64*1024)
	values := make(map[string]string, 8)
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), "=")
		if !ok {
			continue
		}
		values[key] = value
		if key != "progress" {
			continue
		}
		if callback != nil {
			callback(Progress{Time: progressTime(values), Speed: values["speed"], Done: value == "end"})
		}
		clear(values)
	}
	return scanner.Err()
}

func progressTime(values map[string]string) time.Duration {
	if microseconds, err := strconv.ParseInt(values["out_time_us"], 10, 64); err == nil && microseconds >= 0 {
		return time.Duration(microseconds) * time.Microsecond
	}
	parts := strings.Split(values["out_time"], ":")
	if len(parts) != 3 {
		return 0
	}
	hours, errH := strconv.ParseInt(parts[0], 10, 64)
	minutes, errM := strconv.ParseInt(parts[1], 10, 64)
	seconds, errS := strconv.ParseFloat(parts[2], 64)
	if errH != nil || errM != nil || errS != nil || hours < 0 || minutes < 0 || seconds < 0 {
		return 0
	}
	return time.Duration(float64(time.Hour)*float64(hours) + float64(time.Minute)*float64(minutes) + seconds*float64(time.Second))
}

func copyTail(tail *tailBuffer, reader io.Reader) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		tail.Add(scanner.Bytes())
	}
	return scanner.Err()
}

type tailBuffer struct {
	mu   sync.Mutex
	data []byte
}

func (tail *tailBuffer) Add(line []byte) {
	tail.mu.Lock()
	defer tail.mu.Unlock()
	tail.data = append(tail.data, line...)
	tail.data = append(tail.data, '\n')
	if len(tail.data) > maxErrorLogBytes {
		tail.data = bytes.Clone(tail.data[len(tail.data)-maxErrorLogBytes:])
	}
}

func (tail *tailBuffer) String() string {
	tail.mu.Lock()
	defer tail.mu.Unlock()
	return strings.TrimSpace(string(tail.data))
}
