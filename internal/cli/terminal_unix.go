//go:build !windows

// Copyright 2026 R3D HILLS. All Rights Reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cli

import "os"

type platformProbe struct {
	isTTY       bool
	ansiEnabled bool
	unicodeHint bool
}

func noopRestore() {}

// initPlatformStream detects whether f points to an interactive character device,
// explicitly excluding /dev/null.
func initPlatformStream(f *os.File) (platformProbe, func()) {
	if f == nil {
		return platformProbe{}, noopRestore
	}

	info, err := f.Stat()
	if err != nil {
		return platformProbe{}, noopRestore
	}

	isCharDev := (info.Mode() & os.ModeCharDevice) != 0
	if isCharDev {
		if devNull, err := os.Stat(os.DevNull); err == nil && os.SameFile(info, devNull) {
			isCharDev = false
		}
	}

	return platformProbe{
		isTTY:       isCharDev,
		ansiEnabled: isCharDev,
		unicodeHint: false,
	}, noopRestore
}
