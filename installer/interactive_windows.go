//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func interactiveSupported() bool { return true }

func setupDialog(message string, flags uintptr) uintptr {
	title, _ := syscall.UTF16PtrFromString("EVA-GALAXY KEYFORGE 1.0 Setup")
	text, err := syscall.UTF16PtrFromString(message)
	if err != nil {
		return 0
	}
	proc := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	result, _, _ := proc.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), flags|0x10000)
	return result
}

func interactiveInstall() int {
	// Use the existing per-user directory. The installer still applies its
	// exact fixed-NTFS, ownership, ACL, manifest and no-overwrite checks.
	root, err := os.UserCacheDir()
	if err != nil || !filepath.IsAbs(root) {
		setupDialog("Cannot find your local application data directory. No files were installed.", 0x10)
		return 1
	}
	dest := filepath.Join(root, "VTM Labs", "KEYFORGE", destination)
	if setupDialog("Install KEYFORGE 1.0 for your Windows account?\n\nDestination:\n"+dest+"\n\nThe installer checks all application files and does not overwrite an existing installation.", 0x24|0x100) != 6 {
		return 0
	}
	// Route through the same audited command-line path, including bundle pin.
	os.Args = append(os.Args, "--install-root", root)
	if err = run(); err != nil {
		setupDialog("Installation did not complete.\n\n"+err.Error()+"\n\nYou can run the portable application from the extracted keyforge-nexus folder. Do not bypass permission errors.", 0x10)
		fmt.Fprintln(os.Stderr, "FAIL:", err)
		return 1
	}
	if setupDialog("KEYFORGE 1.0 installed successfully.\n\nLaunch KEYFORGE now?", 0x24) == 6 {
		cmd := exec.Command(filepath.Join(dest, "keyforge-nexus.exe"))
		cmd.Dir = dest
		if err := cmd.Start(); err != nil {
			setupDialog("Installed successfully, but the application could not start. Open:\n"+filepath.Join(dest, "keyforge-nexus.exe"), 0x10)
		}
	}
	return 0
}
