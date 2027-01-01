//go:build windows || linux

package main

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Remux and demux run eac3to. Scanning and metadata still use FFmpeg/FFprobe.
func eac3toExecutable(tools toolPaths) (string, error) {
	if strings.TrimSpace(tools.eac3to) != "" {
		return tools.eac3to, nil
	}
	for _, name := range []string{"eac3to", "eac3to.exe"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", errors.New("eac3to was not found on PATH. Install eac3to (on Linux, a Wine wrapper named eac3to is fine) and retry")
}

// eac3toRemuxArgs is `eac3to SOURCE [N)] -progressnumbers OUTPUT`.
// OUTPUT is last so callers can treat it as the file eac3to creates.
// A title of 0 is a single file (MKV, M2TS, MPLS) with no disc title selector.
func eac3toRemuxArgs(source string, title int, output string) []string {
	args := []string{source}
	if title > 0 && !isMKVSource(source) {
		args = append(args, fmt.Sprintf("%d)", title))
	}
	return append(args, "-progressnumbers", output)
}

// eac3toDemuxArgs is `eac3to SOURCE [N)] -demux` or one `ID:track-ID` per
// selected eac3to track. Track numbers are eac3to's, not FFprobe indexes.
func eac3toDemuxArgs(source string, title int, tracks []int) []string {
	args := []string{source}
	if title > 0 && !isMKVSource(source) {
		args = append(args, fmt.Sprintf("%d)", title))
	}
	if len(tracks) == 0 {
		return append(args, "-demux")
	}
	for _, id := range tracks {
		args = append(args, fmt.Sprintf("%d:track-%02d", id, id))
	}
	return args
}

func runEac3to(ctx context.Context, bin, dir string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	if err != nil {
		detail := strings.TrimSpace(tail(string(out), 4000))
		if detail == "" {
			detail = err.Error()
		}
		return out, fmt.Errorf("eac3to failed: %s", detail)
	}
	return out, nil
}
