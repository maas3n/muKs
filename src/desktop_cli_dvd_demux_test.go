//go:build linux || darwin || windows

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDVDCLIExamplesUseDemux(t *testing.T) {
	examples := dvdCLIExamples()
	if len(examples) != 1 || !strings.Contains(examples[0], "muksmatt-cli demux ") ||
		strings.Contains(examples[0], "advanced demux") {
		t.Fatalf("expected one DVD demux preset, got %v", examples)
	}
	parsed, err := splitCLICommand(examples[0])
	if err != nil || len(parsed) < 5 || strings.Contains(examples[0], ".mkv") {
		t.Fatalf("invalid direct DVD demux example %q: %v", examples[0], err)
	}
}

// Optional integration test: source must be an authored, unencrypted DVD.
func TestDVDCLIDemuxAuthoredFixture(t *testing.T) {
	source := os.Getenv("MATTRIP_TEST_DEMUX_DVD")
	if source == "" {
		t.Skip("set MATTRIP_TEST_DEMUX_DVD to an authored DVD directory")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	tools, err := desktopCLITools(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	final, err := demuxTab(ctx, tools, source, 1, out, nil, true, "mpeg2")
	if err != nil {
		t.Fatal(err)
	}
	var video, audio bool
	err = filepath.WalkDir(final, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasSuffix(strings.ToLower(path), ".mkv") {
			t.Errorf("unexpected MKV: %s", path)
		}
		if !entry.IsDir() {
			st, err := entry.Info()
			if err != nil {
				return err
			}
			if st.Size() == 0 {
				t.Errorf("empty output: %s", path)
			}
			if strings.HasSuffix(path, ".mpeg2") {
				video = true
			}
			if strings.HasSuffix(path, ".ac3") {
				audio = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !video || !audio {
		t.Fatalf("missing streams: video=%v audio=%v in %s", video, audio, final)
	}
}
