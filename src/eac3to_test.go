//go:build windows || linux

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEac3toRemuxArgs(t *testing.T) {
	got := strings.Join(eac3toRemuxArgs("/dvd/VIDEO_TS", 3, "/out/movie.mkv"), " ")
	want := "/dvd/VIDEO_TS 3) -progressnumbers /out/movie.mkv"
	if got != want {
		t.Fatalf("remux args = %q", got)
	}
	got = strings.Join(eac3toRemuxArgs("/movies/film.mkv", 1, "/out/film-remux.mkv"), " ")
	if got != "/movies/film.mkv -progressnumbers /out/film-remux.mkv" {
		t.Fatalf("mkv remux args = %q", got)
	}
}

func TestEac3toDemuxArgs(t *testing.T) {
	got := strings.Join(eac3toDemuxArgs("/dvd", 1, nil), " ")
	if got != "/dvd 1) -demux" {
		t.Fatalf("demux args = %q", got)
	}
	got = strings.Join(eac3toDemuxArgs("title.m2ts", 0, []int{2, 4}), " ")
	if got != "title.m2ts 2:track-02 4:track-04" {
		t.Fatalf("selected demux args = %q", got)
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
