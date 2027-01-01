//go:build windows || linux

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBDInfoReportArgs(t *testing.T) {
	got := strings.Join(bdinfoReportArgs(filepath.Join("/disc", "movie.iso"), 800, filepath.Join("/out", "reports")), " ")
	want := "--mpls 00800 --no-banner " + filepath.Join("/disc", "movie.iso") + " " + filepath.Join("/out", "reports")
	if got != want {
		t.Fatalf("args = %q", got)
	}
}

func TestBDInfoBesidePackage(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "tools", "bdinfo", "bdinfo-rs")
	if err := os.MkdirAll(filepath.Dir(bin), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("x"), 0755); err != nil {
		t.Fatal(err)
	}
	if got := bdinfoBeside(root); got != bin {
		t.Fatalf("beside = %q", got)
	}
}

func TestWriteBDInfoLogUsesToolReport(t *testing.T) {
	dir := t.TempDir()
	tool := filepath.Join(dir, "bdinfo-rs")
	script := "#!/bin/sh\n" +
		"dest=\n" +
		"for arg do dest=\"$arg\"; done\n" +
		"printf 'DISC INFO\\n' > \"$dest/BDINFO.MOVIE.txt\"\n"
	if err := os.WriteFile(tool, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	err := writeBDInfoLog(context.Background(), toolPaths{bdinfo: tool}, bluraySource{Input: filepath.Join(dir, "disc")}, 42, out)
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(out, "BDINFO.MOVIE.txt"))
	if err != nil || !strings.Contains(string(body), "DISC INFO") {
		t.Fatalf("report = %q %v", body, err)
	}
	if _, err := os.Stat(filepath.Join(out, "BDINFO.txt")); !os.IsNotExist(err) {
		t.Fatal("fallback report should not replace a real BDInfo file")
	}
}

func TestWriteBDInfoLogFallback(t *testing.T) {
	dir := t.TempDir()
	tool := filepath.Join(dir, "bdinfo-rs")
	script := "#!/bin/sh\necho 'AACS encrypted' >&2\nexit 4\n"
	if err := os.WriteFile(tool, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	if err := writeBDInfoLog(context.Background(), toolPaths{bdinfo: tool}, bluraySource{Input: "disc.iso"}, 1, out); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(out, "BDINFO.txt"))
	if err != nil || !strings.Contains(string(body), "decrypted") {
		t.Fatalf("fallback = %q %v", body, err)
	}
}
