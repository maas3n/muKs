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

func TestFFmpegRemuxKeepsSelectedStreamsAndChapters(t *testing.T) {
	args := strings.Join(ffmpegRemuxArgs("/movies/title.mkv", 0, []int{0, 2}, true, "/out/partial.mkv"), " ")
	for _, want := range []string{"-i /movies/title.mkv", "-map 0:0", "-map 0:2", "-map_chapters 0", "-c copy", "-f matroska /out/partial.mkv"} {
		if !strings.Contains(args, want) {
			t.Fatalf("missing %q in %s", want, args)
		}
	}
	without := strings.Join(ffmpegRemuxArgs("/disc/VIDEO_TS", 3, nil, false, "/out/partial.mkv"), " ")
	for _, want := range []string{"-f dvdvideo -title 3 -i /disc/VIDEO_TS", "-map 0", "-map_chapters -1"} {
		if !strings.Contains(without, want) {
			t.Fatalf("missing %q in %s", want, without)
		}
	}
}

func TestFFmpegDemuxUsesDVDTitleInput(t *testing.T) {
	args := strings.Join(ffmpegCopyArgs("/disc/VIDEO_TS", 1, 0, "mpeg2video", demuxFormat{"mpeg2", "mpeg2video", ""}, "/out/video.mpeg2"), " ")
	if !strings.Contains(args, "-f dvdvideo -title 1 -i /disc/VIDEO_TS") {
		t.Fatalf("args = %s", args)
	}
}
