//go:build linux || darwin

package main

import "os/exec"

func hideCLIWindow(cmd *exec.Cmd) {}
