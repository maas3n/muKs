//go:build windows || linux

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Remux and demux run eac3to. Scanning and metadata still use FFmpeg/FFprobe.
func eac3toExecutable(tools toolPaths) (string, error) {
	if strings.TrimSpace(tools.eac3to) != "" {
		return tools.eac3to, nil
	}
	if exe, err := os.Executable(); err == nil {
		if path := eac3toBeside(filepath.Dir(exe)); path != "" {
			return path, nil
		}
	}
	if path := eac3toBeside("/usr/lib/muksmatt"); path != "" {
		return path, nil
	}
	for _, name := range []string{"eac3to", "eac3to.exe"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", errors.New("eac3to was not found beside muKsMaTT or on PATH")
}

// eac3toBeside finds an unmodified eac3to package shipped with muKsMaTT.
func eac3toBeside(root string) string {
	if strings.TrimSpace(root) == "" {
		return ""
	}
	candidates := []string{
		filepath.Join(root, "muKsMaTTData", "tools", "eac3to", "eac3to.exe"),
		filepath.Join(root, "tools", "eac3to", "eac3to.exe"),
		filepath.Join(root, "tools", "eac3to", "eac3to"),
		filepath.Join(root, "eac3to", "eac3to.exe"),
		filepath.Join(root, "eac3to", "eac3to"),
		filepath.Join(root, "eac3to_4.02_linux_test", "eac3to"),
		filepath.Join(root, "tools", "eac3to_4.02_linux_test", "eac3to"),
	}
	for _, path := range candidates {
		if fileExists(path) {
			return path
		}
	}
	return ""
}

// eac3to DLLs and shared libraries load from the package directory.
func configureEac3toCommand(cmd *exec.Cmd, bin string) {
	if cmd == nil || strings.TrimSpace(bin) == "" {
		return
	}
	dir := filepath.Dir(bin)
	env := cmd.Env
	if env == nil {
		env = os.Environ()
	}
	prepend := func(key, value string) {
		prefix := key + "="
		for i, entry := range env {
			if strings.HasPrefix(entry, prefix) {
				rest := strings.TrimPrefix(entry, prefix)
				if rest == "" {
					env[i] = prefix + value
				} else {
					env[i] = prefix + value + string(os.PathListSeparator) + rest
				}
				return
			}
		}
		env = append(env, prefix+value)
	}
	prepend("PATH", dir)
	prepend("LD_LIBRARY_PATH", dir)
	cmd.Env = env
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
	configureEac3toCommand(cmd, bin)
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
