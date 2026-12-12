// Copyright 2026 R3D HILLS. All Rights Reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package core

import (
	"fmt"
	"os"
	"sync"
)

var (
	warningMu      sync.RWMutex
	warningHandler func(msg string)
)

// SetWarningHandler registers a callback to receive non-fatal core warnings.
// Passing nil restores the default behavior of writing to os.Stderr.
func SetWarningHandler(fn func(msg string)) {
	warningMu.Lock()
	defer warningMu.Unlock()
	warningHandler = fn
}

func emitWarning(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	warningMu.RLock()
	fn := warningHandler
	warningMu.RUnlock()

	if fn != nil {
		fn(msg)
		return
	}
	_, _ = fmt.Fprintln(os.Stderr, msg)
}
