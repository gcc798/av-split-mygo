package media

import (
	"testing"
	"time"
)

func TestParseProbeJSONSelectsDefaultAudioAndIgnoresCover(t *testing.T) {
	data := []byte(`{"format":{"format_name":"mov,mp4","duration":"4.8"},"streams":[{"index":0,"codec_type":"video","codec_name":"hevc","width":544,"height":960,"disposition":{"attached_pic":0}},{"index":1,"codec_type":"video","codec_name":"mjpeg","width":300,"height":300,"disposition":{"attached_pic":1}},{"index":2,"codec_type":"audio","codec_name":"aac","disposition":{"default":1}}]}`)
	info, err := ParseProbeJSON(data, "/tmp/sample.mp4", 1024)
	if err != nil {
		t.Fatal(err)
	}
	if len(info.VideoStreams) != 1 || info.VideoStreams[0].Codec != "hevc" {
		t.Fatalf("unexpected video streams: %+v", info.VideoStreams)
	}
	if info.SelectedAudioIndex != 2 || info.Duration != 4800*time.Millisecond {
		t.Fatalf("unexpected audio selection or duration: index=%d duration=%s", info.SelectedAudioIndex, info.Duration)
	}
}

func TestAudioArgumentsUseRequestedCodecAndStream(t *testing.T) {
	args, err := AudioArguments("input.mp4", 3, AudioMP3, "output.mp3")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"-i", "input.mp4", "-map", "0:3", "-vn", "-c:a", "libmp3lame", "-b:a", "192k"}
	for i := 0; i < len(want); i++ {
		found := false
		for j := 0; j < len(args); j++ {
			if args[j] == want[i] {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("arguments %q do not contain %q", args, want[i])
		}
	}
}
