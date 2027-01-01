//go:build windows || linux

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Blu-ray remux and demux write a classic BDInfo report with bundled bdinfo-rs.
func bdinfoExecutable(tools toolPaths) (string, error) {
	if strings.TrimSpace(tools.bdinfo) != "" {
		return tools.bdinfo, nil
	}
	if exe, err := os.Executable(); err == nil {
		if path := bdinfoBeside(filepath.Dir(exe)); path != "" {
			return path, nil
		}
	}
	if path := bdinfoBeside("/usr/lib/muksmatt"); path != "" {
		return path, nil
	}
	for _, name := range []string{"bdinfo-rs", "bdinfo-rs.exe"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("bdinfo-rs was not found beside muKsMaTT or on PATH")
}

func bdinfoBeside(root string) string {
	if strings.TrimSpace(root) == "" {
		return ""
	}
	candidates := []string{
		filepath.Join(root, "bdinfo-rs"),
		filepath.Join(root, "bdinfo-rs.exe"),
		filepath.Join(root, "bdinfo", "bdinfo-rs"),
		filepath.Join(root, "bdinfo", "bdinfo-rs.exe"),
		filepath.Join(root, "tools", "bdinfo", "bdinfo-rs"),
		filepath.Join(root, "tools", "bdinfo", "bdinfo-rs.exe"),
		filepath.Join(root, "muKsMaTTData", "tools", "bdinfo", "bdinfo-rs.exe"),
		filepath.Join(root, "muKsMaTTData", "tools", "bdinfo", "bdinfo-rs"),
	}
	for _, path := range candidates {
		if fileExists(path) {
			return path
		}
	}
	return ""
}

// bdinfoReportArgs scans one playlist and writes BDINFO.<label>.txt into destDir.
func bdinfoReportArgs(source string, playlist int, destDir string) []string {
	return []string{"--mpls", fmt.Sprintf("%05d", playlist), "--no-banner", source, destDir}
}

func writeBDInfoLog(ctx context.Context, tools toolPaths, source bluraySource, playlist int, destDir string) error {
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}
	bin, err := bdinfoExecutable(tools)
	if err != nil {
		return writeBDInfoFallback(destDir, err.Error())
	}
	started := time.Now().Add(-time.Second)
	cmd := exec.CommandContext(ctx, bin, bdinfoReportArgs(source.Input, playlist, destDir)...)
	hideCLIWindow(cmd)
	out, runErr := cmd.CombinedOutput()
	if bdinfoReportFresh(destDir, started) {
		return nil
	}
	text := strings.TrimSpace(string(out))
	if runErr != nil {
		if text != "" {
			text += "\n"
		}
		text += runErr.Error()
	}
	if strings.TrimSpace(text) == "" {
		text = "bdinfo-rs produced no report."
	}
	lower := strings.ToLower(text)
	if strings.Contains(lower, "aacs") || strings.Contains(lower, "exit status 4") {
		text += "\nbdinfo-rs does not measure an AACS-encrypted disc. Point muKsMaTT at a decrypted BDMV folder or a decrypted ISO."
	}
	return writeBDInfoFallback(destDir, text)
}

func bdinfoReportFresh(dir string, started time.Time) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, "BDINFO") || !strings.HasSuffix(strings.ToLower(name), ".txt") {
			continue
		}
		info, err := entry.Info()
		if err != nil || info.Size() == 0 || info.ModTime().Before(started) {
			continue
		}
		return true
	}
	return false
}

func writeBDInfoFallback(dir, text string) error {
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return os.WriteFile(filepath.Join(dir, "BDINFO.txt"), []byte(text), 0644)
}
