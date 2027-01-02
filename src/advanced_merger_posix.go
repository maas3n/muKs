//go:build linux || darwin

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func mergerTools(ctx context.Context) (toolPaths, error) {
	// A release folder that carries tools/ffmpeg is self-contained. Use it
	// instead of whatever ffmpeg happens to be on PATH.
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		ff := filepath.Join(dir, "tools", "ffmpeg", "ffmpeg")
		fp := filepath.Join(dir, "tools", "ffmpeg", "ffprobe")
		if fileExists(ff) && fileExists(fp) {
			return ensureTools(ctx, false, func(float64, string) {})
		}
	}
	if runtime.GOOS == "darwin" {
		return ensureTools(ctx, false, func(float64, string) {})
	}
	ffmpeg, e1 := exec.LookPath("ffmpeg")
	ffprobe, e2 := exec.LookPath("ffprobe")
	if e1 == nil && e2 == nil {
		return toolPaths{ffmpeg: ffmpeg, ffprobe: ffprobe}, nil
	}
	return ensureTools(ctx, false, func(float64, string) {})
}

func runMergerCommand(ctx context.Context, path string, args ...string) ([]byte, error) {
	return runCommand(ctx, path, args...)
}
