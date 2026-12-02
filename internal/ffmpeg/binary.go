package ffmpeg

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Binaries 定位安装包随附的目标平台 FFmpeg 与 FFprobe。
type Binaries struct {
	FFmpeg  string // FFmpeg 可执行文件绝对路径。
	FFprobe string // FFprobe 可执行文件绝对路径。
}

// Resolve 从 MyGo 资源目录定位本机架构资源，不回退到系统 PATH。
func Resolve(resourcesDirectory string) (Binaries, error) {
	platformDirectory := runtime.GOOS + "-" + runtime.GOARCH
	for _, directory := range []string{resourcesDirectory, filepath.Join(resourcesDirectory, platformDirectory)} {
		ffmpegPath := filepath.Join(directory, executableName("ffmpeg"))
		ffprobePath := filepath.Join(directory, executableName("ffprobe"))
		if isExecutable(ffmpegPath) && isExecutable(ffprobePath) {
			return Binaries{FFmpeg: ffmpegPath, FFprobe: ffprobePath}, nil
		}
	}
	return Binaries{}, fmt.Errorf("bundled FFmpeg resources are missing for %s", platformDirectory)
}

// ResolveExplicitPaths validates developer-selected executables without searching PATH.
func ResolveExplicitPaths(ffmpegPath, ffprobePath string) (Binaries, error) {
	if !isExecutable(ffmpegPath) || !isExecutable(ffprobePath) {
		return Binaries{}, fmt.Errorf("explicit FFmpeg and FFprobe paths must point to executable files")
	}
	return Binaries{FFmpeg: ffmpegPath, FFprobe: ffprobePath}, nil
}

func executableName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	return runtime.GOOS == "windows" || info.Mode().Perm()&0o111 != 0
}
