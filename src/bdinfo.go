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

// bdinfoSourceDir is the disc folder, or the folder that holds the ISO.
// The report belongs to the source, never to the remux or demux output.
func bdinfoSourceDir(source bluraySource) (string, error) {
	switch source.Kind {
	case bluraySourceDirectory:
		if strings.TrimSpace(source.Input) == "" {
			return "", errors.New("blu-ray source folder is empty")
		}
		return source.Input, nil
	case bluraySourceISOCandidate:
		if strings.TrimSpace(source.Input) == "" {
			return "", errors.New("blu-ray iso path is empty")
		}
		return filepath.Dir(source.Input), nil
	case bluraySourcePhysicalDrive:
		info, err := os.Stat(source.Input)
		if err != nil || !info.IsDir() {
			return "", fmt.Errorf("cannot write a BDInfo report onto %s", source.Input)
		}
		return source.Input, nil
	default:
		return "", errors.New("bdinfo report is written next to the source")
	}
}

// bdinfoReportArgs scans the source disc and writes BDINFO.<label>.txt there.
func bdinfoReportArgs(sourcePath, destDir string) []string {
	return []string{"--whole", "--no-banner", sourcePath, destDir}
}

func writeBDInfoLog(ctx context.Context, tools toolPaths, source bluraySource) error {
	destDir, err := bdinfoSourceDir(source)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(destDir, 0755); err != nil {
		return err
	}
	bin, err := bdinfoExecutable(tools)
	if err != nil {
		return writeBDInfoFallback(destDir, err.Error())
	}
	started := time.Now().Add(-time.Second)
	cmd := exec.CommandContext(ctx, bin, bdinfoReportArgs(source.Input, destDir)...)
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
