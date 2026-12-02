package fileutil

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// CreateOutputTemp 在目标目录创建同卷临时文件，扩展名保留容器识别信息。
func CreateOutputTemp(directory, extension string) (string, error) {
	file, err := os.CreateTemp(directory, ".av-split-*-"+extension)
	if err != nil {
		return "", fmt.Errorf("create temporary output: %w", err)
	}
	path := file.Name()
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("close temporary output: %w", err)
	}
	return path, nil
}

// PublishNoReplace 用同目录硬链接原子发布文件，任何冲突都不会覆盖已有文件。
func PublishNoReplace(tempPath, directory, baseName, extension string) (string, error) {
	for index := 0; index < 10000; index++ {
		name := baseName
		if index > 0 {
			name = fmt.Sprintf("%s_%d", baseName, index)
		}
		target := filepath.Join(directory, name+extension)
		err := os.Link(tempPath, target)
		if err == nil {
			if err := os.Remove(tempPath); err != nil {
				return target, fmt.Errorf("remove published temporary file: %w", err)
			}
			return target, nil
		}
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		return "", fmt.Errorf("publish output without overwrite: %w", err)
	}
	return "", fmt.Errorf("too many output filename conflicts")
}
