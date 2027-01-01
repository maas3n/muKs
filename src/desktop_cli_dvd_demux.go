//go:build linux || darwin || windows

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DVD DEMUX CLI parses options and calls demuxTab, the same function as the
// REMUX/DEMUX tab. There is no second CLI demux engine. The ADVANCED tab can
// still demux a checked selection in the GUI.
func cliDVDDemux(ctx context.Context, args []string) {
	fs := flag.NewFlagSet("demux", flag.ExitOnError)
	titleN := fs.Int("title", 0, "DVD title number (0 = longest)")
	output := fs.String("output", "", "existing output directory (default: beside ISO/VIDEO_TS)")
	streams := fs.String("streams", "", "comma-separated absolute stream indexes (default: all media)")
	video := fs.String("video", "mpeg2", "MPEG-2 video output: mpeg2 or vob")
	noChapters := fs.Bool("no-chapters", false, "do not export Chapters.txt")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: muksmatt-cli demux [--title N] [--output DIR] [--streams 0,1,2] [--video mpeg2|vob] [--no-chapters] SOURCE\n")
	}
	_ = fs.Parse(cliFlagsFirst(args))
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "streams" && *streams == "" {
			fatalIf(errors.New("--streams must not be empty"))
		}
	})
	if *video != "mpeg2" && *video != "vob" {
		fatalIf(fmt.Errorf("--video must be mpeg2 or vob (got %q)", *video))
	}
	indexes, err := parseCLIStreams(*streams)
	fatalIf(err)
	source, err := resolveDVDSource(fs.Arg(0))
	fatalIf(err)
	outDir := strings.TrimSpace(*output)
	if outDir == "" {
		outDir, err = defaultDVDOutputDir(source.Input)
		fatalIf(err)
	}
	outDir, err = filepath.Abs(outDir)
	fatalIf(err)
	fatalIf(validateOutputDir(outDir))
	tools := mustTools(ctx, false)
	title := mustResolveTitle(ctx, source.Input, *titleN, tools)
	fmt.Fprintf(os.Stderr, "Demuxing DVD title %d directly (no intermediate MKV).\n", title.Number)
	final, err := demuxTab(ctx, tools, source.Input, title.Number, outDir, indexes, !*noChapters, *video)
	fatalIf(err)
	fmt.Println(final)
}

func dvdCLIExamples() []string {
	return []string{
		`muksmatt-cli demux --title 1 --output "OUTPUT_DIR" --video mpeg2 "SOURCE"`,
	}
}
