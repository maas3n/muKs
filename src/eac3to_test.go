//go:build windows || linux || darwin

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEac3toRemuxArgs(t *testing.T) {
	got := strings.Join(eac3toRemuxArgs("/dvd/VIDEO_TS", 3, filepath.Join("/out", "movie.mkv")), " ")
	want := "/dvd/VIDEO_TS 3) -progressnumbers -log=" + filepath.Join("/out", "eac3to.log.txt") + " " + filepath.Join("/out", "movie.mkv")
	if got != want {
		t.Fatalf("remux args = %q", got)
	}
	got = strings.Join(eac3toRemuxArgs(filepath.Join("/movies", "film.mkv"), 1, filepath.Join("/out", "film-remux.mkv")), " ")
	want = filepath.Join("/movies", "film.mkv") + " -progressnumbers -log=" + filepath.Join("/out", "eac3to.log.txt") + " " + filepath.Join("/out", "film-remux.mkv")
	if got != want {
		t.Fatalf("mkv remux args = %q", got)
	}
}

func TestEac3toDemuxArgs(t *testing.T) {
	got := strings.Join(eac3toDemuxArgs("/dvd", 1, nil, "/out"), " ")
	want := "/dvd 1) -demux -log=" + filepath.Join("/out", "eac3to.log.txt")
	if got != want {
		t.Fatalf("demux args = %q", got)
	}
	got = strings.Join(eac3toDemuxArgs("title.m2ts", 0, []int{2, 4}, filepath.Join("/demux", "out")), " ")
	want = "title.m2ts 2:track-02 4:track-04 -log=" + filepath.Join("/demux", "out", "eac3to.log.txt")
	if got != want {
		t.Fatalf("selected demux args = %q", got)
	}
}

func TestEac3toLogBesideFileAndFolder(t *testing.T) {
	dir := t.TempDir()
	if got := eac3toLogPath(filepath.Join(dir, "movie.mkv")); got != filepath.Join(dir, "eac3to.log.txt") {
		t.Fatalf("beside file = %q", got)
	}
	if got := eac3toLogPath(dir); got != filepath.Join(dir, "eac3to.log.txt") {
		t.Fatalf("inside folder = %q", got)
	}
	ensureEac3toLog(filepath.Join(dir, "eac3to.log.txt"), "")
	body, err := os.ReadFile(filepath.Join(dir, "eac3to.log.txt"))
	if err != nil || !strings.Contains(string(body), "no log") {
		t.Fatalf("fallback log = %q %v", body, err)
	}
}

func TestEac3toBesidePackage(t *testing.T) {
	root := t.TempDir()
	pkg := filepath.Join(root, "tools", "eac3to")
	if err := os.MkdirAll(pkg, 0755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(pkg, "eac3to.exe")
	if err := os.WriteFile(bin, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := eac3toBeside(root); got != bin {
		t.Fatalf("beside = %q", got)
	}
}
