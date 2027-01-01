//go:build windows || linux || darwin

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

// eac3toLogPath is eac3to.log.txt beside a remux file, or inside a demux folder.
func eac3toLogPath(beside string) string {
	const name = "eac3to.log.txt"
	if strings.TrimSpace(beside) == "" {
		return name
	}
	if st, err := os.Stat(beside); err == nil && st.IsDir() {
		return filepath.Join(beside, name)
	}
	if filepath.Ext(beside) == "" {
		return filepath.Join(beside, name)
	}
	return filepath.Join(filepath.Dir(beside), name)
}

func eac3toLogFlag(beside string) string {
	return "-log=" + eac3toLogPath(beside)
}

// ensureEac3toLog leaves a log eac3to already wrote. If it wrote nothing, the
// captured console text is saved under the same name.
func ensureEac3toLog(path, captured string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	if st, err := os.Stat(path); err == nil && st.Size() > 0 {
		return
	}
	text := captured
	if strings.TrimSpace(text) == "" {
		text = "eac3to produced no log.\n"
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	_ = os.WriteFile(path, []byte(text), 0644)
}

// eac3toRemuxArgs is `eac3to SOURCE [N)] -progressnumbers -log=eac3to.log.txt OUTPUT`.
// OUTPUT is last so callers can treat it as the file eac3to creates.
// A title of 0 is a single file (MKV, M2TS, MPLS) with no disc title selector.
func eac3toRemuxArgs(source string, title int, output string) []string {
	args := []string{source}
	if title > 0 && !isMKVSource(source) {
		args = append(args, fmt.Sprintf("%d)", title))
	}
	return append(args, "-progressnumbers", eac3toLogFlag(output), output)
}

// eac3toDemuxArgs is `eac3to SOURCE [N)] -demux` or one `ID:track-ID` per
// selected eac3to track, then -log inside destDir. Track numbers are eac3to's,
// not FFprobe indexes.
func eac3toDemuxArgs(source string, title int, tracks []int, destDir string) []string {
	args := []string{source}
	if title > 0 && !isMKVSource(source) {
		args = append(args, fmt.Sprintf("%d)", title))
	}
	if len(tracks) == 0 {
		args = append(args, "-demux")
	} else {
		for _, id := range tracks {
			args = append(args, fmt.Sprintf("%d:track-%02d", id, id))
		}
	}
	return append(args, eac3toLogFlag(destDir))
}

func runEac3to(ctx context.Context, bin, dir string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	configureEac3toCommand(cmd, bin)
	out, err := cmd.CombinedOutput()
	logPath := ""
	for _, arg := range args {
		if strings.HasPrefix(arg, "-log=") {
			logPath = strings.TrimPrefix(arg, "-log=")
			break
		}
	}
	ensureEac3toLog(logPath, string(out))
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
