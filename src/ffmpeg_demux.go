//go:build windows || linux || darwin

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// macOS has no eac3to. Demux there is FFmpeg stream copy. Windows and Linux stay on eac3to.
func demuxEngineIsFFmpeg() bool { return runtime.GOOS == "darwin" }

func ffmpegDemuxLogPath(dir string) string {
	return filepath.Join(dir, "ffmpeg.log.txt")
}

func ffmpegCopyArgs(source string, title, index int, codec string, format demuxFormat, dest string) []string {
	args := []string{"-hide_banner", "-y"}
	if title > 0 && !isMKVSource(source) {
		args = appendDesktopDVDInput(args, title, source)
	} else {
		args = appendDesktopMediaInput(args, source)
	}
	return blurayDemuxOutputArgs(args, blurayStream{Index: index, Codec: codec}, format, dest)
}

type ffmpegDemuxItem struct {
	Index  int
	Codec  string
	Format demuxFormat
	Path   string
}

func ffmpegDemuxItems(ctx context.Context, ffmpeg, source string, title int, destDir string, items []ffmpegDemuxItem) error {
	if strings.TrimSpace(ffmpeg) == "" {
		_ = os.WriteFile(ffmpegDemuxLogPath(destDir), []byte("ffmpeg was not found.\n"), 0644)
		return fmt.Errorf("ffmpeg was not found")
	}
	if len(items) == 0 {
		return fmt.Errorf("select at least one track")
	}
	var log strings.Builder
	for _, item := range items {
		if err := os.MkdirAll(filepath.Dir(item.Path), 0755); err != nil {
			return err
		}
		args := ffmpegCopyArgs(source, title, item.Index, item.Codec, item.Format, item.Path)
		fmt.Fprintf(&log, "ffmpeg %s\n", strings.Join(args, " "))
		out, err := runMergerCommand(ctx, ffmpeg, args...)
		log.Write(out)
		if !strings.HasSuffix(log.String(), "\n") {
			log.WriteByte('\n')
		}
		if err != nil {
			fmt.Fprintf(&log, "ffmpeg failed: %s\n", err.Error())
			_ = os.WriteFile(ffmpegDemuxLogPath(destDir), []byte(log.String()), 0644)
			return fmt.Errorf("ffmpeg demux failed: %s", strings.TrimSpace(tail(string(out), 2000)))
		}
	}
	return os.WriteFile(ffmpegDemuxLogPath(destDir), []byte(log.String()), 0644)
}

func ffmpegRemuxArgs(source string, title int, indexes []int, chapters bool, partial string) []string {
	args := []string{"-hide_banner", "-nostdin", "-y"}
	if title > 0 && !isMKVSource(source) {
		args = appendDesktopDVDInput(args, title, source)
	} else {
		args = appendDesktopMediaInput(args, source)
	}
	if len(indexes) == 0 {
		args = append(args, "-map", "0")
	} else {
		for _, index := range indexes {
			args = append(args, "-map", fmt.Sprintf("0:%d", index))
		}
	}
	chapterMap := "-1"
	if chapters {
		chapterMap = "0"
	}
	return append(args, "-map_metadata", "0", "-map_chapters", chapterMap, "-c", "copy", "-f", "matroska", partial)
}

func ffmpegRunLogged(ctx context.Context, ffmpeg, logDir string, args []string) error {
	if strings.TrimSpace(ffmpeg) == "" {
		_ = os.WriteFile(ffmpegDemuxLogPath(logDir), []byte("ffmpeg was not found.\n"), 0644)
		return fmt.Errorf("ffmpeg was not found")
	}
	var log strings.Builder
	fmt.Fprintf(&log, "ffmpeg %s\n", strings.Join(args, " "))
	out, err := runMergerCommand(ctx, ffmpeg, args...)
	log.Write(out)
	if err != nil {
		fmt.Fprintf(&log, "ffmpeg failed: %s\n", err.Error())
		_ = os.WriteFile(ffmpegDemuxLogPath(logDir), []byte(log.String()), 0644)
		return fmt.Errorf("ffmpeg remux failed: %s", strings.TrimSpace(tail(string(out), 2000)))
	}
	return os.WriteFile(ffmpegDemuxLogPath(logDir), []byte(log.String()), 0644)
}

func ffmpegRemuxFile(ctx context.Context, ffmpeg, source string, title int, indexes []int, chapters bool, partial string) error {
	return ffmpegRunLogged(ctx, ffmpeg, filepath.Dir(partial), ffmpegRemuxArgs(source, title, indexes, chapters, partial))
}
