// Copyright 2026 R3D HILLS. All Rights Reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cli

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSpinner_NonInteractive(t *testing.T) {
	t.Run("ASCII without color", func(t *testing.T) {
		var buf bytes.Buffer
		term := NewTerminal(&buf, Capabilities{
			IsTTY:           false,
			SupportsColor:   false,
			SupportsCursor:  false,
			SupportsUnicode: false,
		})

		s := NewSpinnerWithTerminal(term)
		s.Start("Generating Context")
		s.Update(29, 45367)
		s.LogLine("[FILTERED] .env (Sensitive File)")
		s.Stop()
		s.Stop() // verify idempotency

		out := buf.String()
		if strings.ContainsAny(out, "\r\x1b") {
			t.Fatalf("non-interactive output leaked CR or ESC: %q", out)
		}

		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		if len(lines) != 2 {
			t.Fatalf("expected exactly 2 lines (log + final summary), got %d:\n%q", len(lines), out)
		}
		if lines[0] != "[FILTERED] .env (Sensitive File)" {
			t.Fatalf("unexpected log line: %q", lines[0])
		}
		if !strings.HasPrefix(lines[1], "[OK] Generating Context... | Files: 29 | Tokens: 45367 | Time: ") {
			t.Fatalf("unexpected final line: %q", lines[1])
		}
	})

	t.Run("Unicode with FORCE_COLOR", func(t *testing.T) {
		var buf bytes.Buffer
		term := NewTerminal(&buf, Capabilities{
			IsTTY:           false,
			SupportsColor:   true,
			SupportsCursor:  false,
			SupportsUnicode: true,
		})

		s := NewSpinnerWithTerminal(term)
		s.Start("Restoring Project")
		s.Update(10, 500)
		s.Stop()

		out := buf.String()
		if strings.Contains(out, "\r") || strings.Contains(out, "\033[K") {
			t.Fatalf("non-TTY FORCE_COLOR output must not emit CR or erase-line: %q", out)
		}
		if !strings.Contains(out, "✓") || !strings.Contains(out, "\033[32m") {
			t.Fatalf("expected Unicode checkmark and green ANSI color, got %q", out)
		}
	})
}

func TestSpinner_InteractiveAndConcurrentLogLine(t *testing.T) {
	var buf bytes.Buffer
	term := NewTerminal(&buf, Capabilities{
		IsTTY:           true,
		SupportsColor:   true,
		SupportsCursor:  true,
		SupportsUnicode: true,
	})

	s := NewSpinnerWithTerminal(term)
	s.Start("Generating Context")

	var wg sync.WaitGroup
	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			s.Update(n*3, n*100)
			if n%3 == 0 {
				s.LogLine("[FILTERED] secret_%d.env", n)
			}
		}(i)
	}
	wg.Wait()

	stopStart := time.Now()
	s.Stop()
	stopElapsed := time.Since(stopStart)

	if stopElapsed >= 80*time.Millisecond {
		t.Fatalf("Stop() took %v; expected prompt Ticker cancellation (< 80ms)", stopElapsed)
	}

	out := buf.String()
	if !strings.Contains(out, "\r\033[K") {
		t.Fatalf("expected interactive spinner to emit \\r\\033[K, got %q", out)
	}
	if !strings.Contains(out, "✓") {
		t.Fatalf("expected final checkmark in interactive spinner output, got %q", out)
	}
	if !strings.Contains(out, "[FILTERED] secret_3.env\n") {
		t.Fatalf("expected LogLine output, got %q", out)
	}
}
