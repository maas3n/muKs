//go:build windows || linux || darwin

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBDInfoReportArgs(t *testing.T) {
	disc := filepath.Join("/movies", "MOVIE")
	got := strings.Join(bdinfoReportArgs(disc, disc), " ")
	want := "--whole --no-banner " + disc + " " + disc
	if got != want {
		t.Fatalf("args = %q", got)
	}
}

func TestBDInfoSourceDir(t *testing.T) {
	root := t.TempDir()
	disc := filepath.Join(root, "MOVIE")
	if err := os.Mkdir(disc, 0755); err != nil {
		t.Fatal(err)
	}
	got, err := bdinfoSourceDir(bluraySource{Kind: bluraySourceDirectory, Input: disc})
	if err != nil || got != disc {
		t.Fatalf("folder = %q %v", got, err)
	}
	iso := filepath.Join(root, "movie.iso")
	got, err = bdinfoSourceDir(bluraySource{Kind: bluraySourceISOCandidate, Input: iso})
	if err != nil || got != root {
		t.Fatalf("iso folder = %q %v", got, err)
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
	disc := filepath.Join(dir, "MOVIE")
	if err := os.Mkdir(disc, 0755); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "remux-out")
	if err := os.Mkdir(output, 0755); err != nil {
		t.Fatal(err)
	}
	err := writeBDInfoLog(context.Background(), toolPaths{bdinfo: tool}, bluraySource{Kind: bluraySourceDirectory, Input: disc})
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(disc, "BDINFO.MOVIE.txt"))
	if err != nil || !strings.Contains(string(body), "DISC INFO") {
		t.Fatalf("report = %q %v", body, err)
	}
	if _, err := os.Stat(filepath.Join(output, "BDINFO.MOVIE.txt")); !os.IsNotExist(err) {
		t.Fatal("BDInfo report must not be written into the output folder")
	}
}

func TestWriteBDInfoLogFallback(t *testing.T) {
	dir := t.TempDir()
	tool := filepath.Join(dir, "bdinfo-rs")
	script := "#!/bin/sh\necho 'AACS encrypted' >&2\nexit 4\n"
	if err := os.WriteFile(tool, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	iso := filepath.Join(dir, "movie.iso")
	if err := os.WriteFile(iso, []byte("iso"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := writeBDInfoLog(context.Background(), toolPaths{bdinfo: tool}, bluraySource{Kind: bluraySourceISOCandidate, Input: iso}); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "BDINFO.txt"))
	if err != nil || !strings.Contains(string(body), "decrypted") {
		t.Fatalf("fallback = %q %v", body, err)
	}
}
