//go:build linux || darwin

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func dvdRuntimeDir(dir string) bool {
	for _, name := range []string{"libdvdcss.so.2", "libdvdcss.dylib", "libdvdcss.2.dylib"} {
		if fileExists(filepath.Join(dir, name)) {
			return true
		}
	}
	return false
}

func darwinBundledLibDir(dir string) bool {
	if runtime.GOOS != "darwin" {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".dylib") {
			return true
		}
	}
	return false
}

// configureDVDLibrarySearch keeps muKsMaTT's private DVD libraries scoped to
// child media tools. libdvdread loads libdvdcss dynamically. On macOS the
// release also keeps FFmpeg and MediaInfo dependencies in a lib directory.
func configureDVDLibrarySearch(cmd *exec.Cmd, toolPath string) {
	if cmd == nil {
		return
	}
	var dirs []string
	add := func(dir string) {
		if dir == "" || (!dvdRuntimeDir(dir) && !darwinBundledLibDir(dir)) {
			return
		}
		for _, existing := range dirs {
			if existing == dir {
				return
			}
		}
		dirs = append(dirs, dir)
	}
	add(filepath.Dir(toolPath))
	add(filepath.Join(filepath.Dir(toolPath), "lib"))
	if exe, err := os.Executable(); err == nil {
		add(filepath.Dir(exe))
		add(filepath.Join(filepath.Dir(exe), "lib"))
	}
	if len(dirs) == 0 {
		return
	}
	value := strings.Join(dirs, string(os.PathListSeparator))
	env := cmd.Env
	if env == nil {
		env = os.Environ()
	}
	env = prependEnvPath(env, "LD_LIBRARY_PATH", value)
	if runtime.GOOS == "darwin" {
		env = prependEnvPath(env, "DYLD_LIBRARY_PATH", value)
		env = prependEnvPath(env, "DYLD_FALLBACK_LIBRARY_PATH", value)
	}
	cmd.Env = env
}

func prependEnvPath(env []string, key, value string) []string {
	prefix := key + "="
	old := ""
	out := make([]string, 0, len(env)+1)
	for _, item := range env {
		if strings.HasPrefix(item, prefix) {
			old = strings.TrimPrefix(item, prefix)
			continue
		}
		out = append(out, item)
	}
	if old != "" {
		value += string(os.PathListSeparator) + old
	}
	return append(out, prefix+value)
}
