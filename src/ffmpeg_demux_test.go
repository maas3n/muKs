//go:build windows || linux || darwin

package main

import (
	"runtime"
	"strings"
	"testing"
)

func TestMacDemuxUsesFFmpeg(t *testing.T) {
	if runtime.GOOS == "darwin" && !demuxEngineIsFFmpeg() {
		t.Fatal("macOS demux must use ffmpeg")
	}
	if runtime.GOOS != "darwin" && demuxEngineIsFFmpeg() {
		t.Fatal("only macOS demux uses ffmpeg")
	}
}

func TestFFmpegDemuxCopiesTheSelectedStream(t *testing.T) {
	args := strings.Join(ffmpegCopyArgs("/movies/title.mkv", 0, 2, "h264", demuxFormat{"h264", "h264", "h264_mp4toannexb"}, "/out/track.h264"), " ")
	for _, want := range []string{"-i /movies/title.mkv", "-map 0:2", "-c copy", "-bsf:v h264_mp4toannexb", "-f h264 /out/track.h264"} {
		if !strings.Contains(args, want) {
			t.Fatalf("missing %q in %s", want, args)
		}
	}
}

func TestFFmpegDemuxUsesDVDTitleInput(t *testing.T) {
	args := strings.Join(ffmpegCopyArgs("/disc/VIDEO_TS", 1, 0, "mpeg2video", demuxFormat{"mpeg2", "mpeg2video", ""}, "/out/video.mpeg2"), " ")
	if !strings.Contains(args, "-f dvdvideo -title 1 -i /disc/VIDEO_TS") {
		t.Fatalf("args = %s", args)
	}
}
