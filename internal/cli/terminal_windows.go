//go:build windows

// Copyright 2026 R3D HILLS. All Rights Reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cli

import (
	"os"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

const (
	enableProcessedOutput           uint32 = 0x0001
	enableVirtualTerminalProcessing uint32 = 0x0004
	fileTypePipe                    uint32 = 0x0003
	fileNameInfo                    uint32 = 2
	utf8CodePage                    uint32 = 65001
)

var (
	kernel32                         = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode               = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode               = kernel32.NewProc("SetConsoleMode")
	procGetConsoleOutputCP           = kernel32.NewProc("GetConsoleOutputCP")
	procGetFileType                  = kernel32.NewProc("GetFileType")
	procGetFileInformationByHandleEx = kernel32.NewProc("GetFileInformationByHandleEx")
)

type platformProbe struct {
	isTTY       bool
	ansiEnabled bool
	unicodeHint bool
}

type fileNameInfoStruct struct {
	FileNameLength uint32
	FileName       [syscall.MAX_PATH]uint16
}

func noopRestore() {}

// initPlatformStream inspects a Windows file stream, enables Virtual Terminal processing
// on real console handles when needed, and returns an idempotent restore callback.
func initPlatformStream(f *os.File) (platformProbe, func()) {
	if f == nil {
		return platformProbe{}, noopRestore
	}

	handle := syscall.Handle(f.Fd())
	if handle == 0 || handle == syscall.InvalidHandle {
		return platformProbe{}, noopRestore
	}

	var origMode uint32
	r1, _, _ := procGetConsoleMode.Call(uintptr(handle), uintptr(unsafe.Pointer(&origMode)))
	if r1 != 0 {
		probe := platformProbe{
			isTTY:       true,
			ansiEnabled: (origMode & enableVirtualTerminalProcessing) != 0,
			unicodeHint: getConsoleOutputCP() == utf8CodePage,
		}

		desiredMode := origMode | enableProcessedOutput | enableVirtualTerminalProcessing
		if desiredMode != origMode {
			r2, _, _ := procSetConsoleMode.Call(uintptr(handle), uintptr(desiredMode))
			if r2 != 0 {
				probe.ansiEnabled = true
				var once sync.Once
				restore := func() {
					once.Do(func() {
						_, _, _ = procSetConsoleMode.Call(uintptr(handle), uintptr(origMode))
					})
				}
				return probe, restore
			}
		}

		return probe, noopRestore
	}

	if isMinttyPipe(handle) {
		return platformProbe{
			isTTY:       true,
			ansiEnabled: true,
			unicodeHint: true,
		}, noopRestore
	}

	return platformProbe{
		isTTY:       false,
		ansiEnabled: false,
		unicodeHint: getConsoleOutputCP() == utf8CodePage,
	}, noopRestore
}

func getConsoleOutputCP() uint32 {
	if err := procGetConsoleOutputCP.Find(); err != nil {
		return 0
	}
	cp, _, _ := procGetConsoleOutputCP.Call()
	return uint32(cp)
}

// isMinttyPipe detects MSYS2/Git Bash/Cygwin interactive PTY pipes on Windows.
func isMinttyPipe(handle syscall.Handle) bool {
	if err := procGetFileType.Find(); err != nil {
		return false
	}
	ft, _, _ := procGetFileType.Call(uintptr(handle))
	if uint32(ft) != fileTypePipe {
		return false
	}

	if err := procGetFileInformationByHandleEx.Find(); err != nil {
		return false
	}

	var info fileNameInfoStruct
	r1, _, _ := procGetFileInformationByHandleEx.Call(
		uintptr(handle),
		uintptr(fileNameInfo),
		uintptr(unsafe.Pointer(&info)),
		unsafe.Sizeof(info),
	)
	if r1 == 0 {
		return false
	}

	charLen := int(info.FileNameLength / 2)
	if charLen <= 0 {
		return false
	}
	if charLen > len(info.FileName) {
		charLen = len(info.FileName)
	}

	name := strings.ToLower(syscall.UTF16ToString(info.FileName[:charLen]))
	return (strings.Contains(name, "msys-") || strings.Contains(name, "cygwin-")) && strings.Contains(name, "-pty")
}
