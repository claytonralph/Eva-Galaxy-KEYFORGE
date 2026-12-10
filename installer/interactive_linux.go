//go:build linux && amd64

package main

func interactiveSupported() bool { return false }
func interactiveInstall() int    { return 1 }
