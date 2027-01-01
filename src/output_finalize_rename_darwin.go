//go:build darwin

package main

import "golang.org/x/sys/unix"

func renameNoReplace(partial, final string) error {
	return unix.RenameatxNp(unix.AT_FDCWD, partial, unix.AT_FDCWD, final, unix.RENAME_EXCL)
}
