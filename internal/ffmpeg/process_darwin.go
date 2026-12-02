//go:build darwin

package ffmpeg

import "os/exec"

func configureCommand(*exec.Cmd) {}
