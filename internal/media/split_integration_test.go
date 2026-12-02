package media

import (
	"os"
	"testing"
)

func TestSplitWithLocalMediaTools(t *testing.T) {
	inputPath := os.Getenv("AV_SPLIT_TEST_MEDIA")
	outputDirectory := os.Getenv("AV_SPLIT_TEST_OUTPUT")
	ffmpegPath := os.Getenv("AV_SPLIT_TEST_FFMPEG")
	ffprobePath := os.Getenv("AV_SPLIT_TEST_FFPROBE")
	if inputPath == "" || outputDirectory == "" || ffmpegPath == "" || ffprobePath == "" {
		t.Skip("set AV_SPLIT_TEST_MEDIA, AV_SPLIT_TEST_OUTPUT, AV_SPLIT_TEST_FFMPEG and AV_SPLIT_TEST_FFPROBE to run the local media integration test")
	}
	info, err := Probe(t.Context(), ffprobePath, inputPath)
	if err != nil {
		t.Fatal(err)
	}
	request := Request{
		InputPath:       info.Path,
		VideoFormats:    []VideoFormat{VideoMP4, VideoMOV, VideoMKV, VideoAVI},
		AudioFormats:    []AudioFormat{AudioMP3, AudioWAV, AudioM4A, AudioAAC, AudioFLAC},
		OutputDirectory: outputDirectory,
	}
	result, err := Split(t.Context(), ffmpegPath, ffprobePath, request, info, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, output := range result.Outputs {
		if output.Err != nil {
			t.Errorf("%s output failed: %v", output.Format, output.Err)
		}
		if output.Path == "" {
			t.Errorf("%s output was not published", output.Format)
		}
	}
}
