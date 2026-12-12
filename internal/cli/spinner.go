// Copyright 2026 R3D HILLS. All Rights Reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cli

import (
	"fmt"
	"strconv"
	"sync"
	"time"
)

// Spinner handles the animated loading state and live metrics in the terminal.
type Spinner struct {
	term   *Terminal
	mu     sync.Mutex
	active bool
	action string
	files  int
	tokens int
	start  time.Time
	stop   chan struct{}
	done   chan struct{}
}

// NewSpinner initializes a thread-safe CLI spinner bound to the default stdout terminal.
func NewSpinner() *Spinner {
	return NewSpinnerWithTerminal(Default)
}

// NewSpinnerWithTerminal initializes a thread-safe CLI spinner bound to the given terminal.
func NewSpinnerWithTerminal(t *Terminal) *Spinner {
	if t == nil {
		t = Default
	}
	return &Spinner{term: t}
}

// Start begins the spinner animation on interactive VT terminals, or tracks metrics silently
// until Stop is called in non-interactive environments.
func (s *Spinner) Start(action string) {
	s.mu.Lock()
	if s.active {
		s.mu.Unlock()
		return
	}
	s.active = true
	s.action = action
	s.files = 0
	s.tokens = 0
	s.start = time.Now()

	interactive := s.term.Caps.IsTTY && s.term.Caps.SupportsCursor
	if !interactive {
		s.stop = nil
		s.done = nil
		s.mu.Unlock()
		return
	}

	stop := make(chan struct{})
	done := make(chan struct{})
	s.stop = stop
	s.done = done
	s.mu.Unlock()

	go func() {
		defer close(done)
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		i := 0
		s.renderFrame(action, i)
		i++

		for {
			select {
			case <-stop:
				s.renderFinal(action)
				return
			case <-ticker.C:
				s.renderFrame(action, i)
				i++
			}
		}
	}()
}

// Update safely modifies the live metrics displayed by the spinner.
func (s *Spinner) Update(files, tokens int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active {
		s.files = files
		s.tokens = tokens
	}
}

// LogLine prints a line safely without colliding with an active interactive spinner line.
func (s *Spinner) LogLine(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)

	s.mu.Lock()
	active := s.active
	s.mu.Unlock()

	interactive := s.term.Caps.IsTTY && s.term.Caps.SupportsCursor

	s.term.mu.Lock()
	defer s.term.mu.Unlock()
	if interactive && active {
		_, _ = fmt.Fprintf(s.term.Out, "\r\033[K%s\n", msg)
	} else {
		_, _ = fmt.Fprintf(s.term.Out, "%s\n", msg)
	}
}

// Stop halts the spinner animation and prints the final summary line.
func (s *Spinner) Stop() {
	s.mu.Lock()
	if !s.active {
		s.mu.Unlock()
		return
	}
	s.active = false
	action := s.action
	stop := s.stop
	done := s.done
	s.stop = nil
	s.done = nil
	s.mu.Unlock()

	if stop != nil {
		close(stop)
		<-done
		return
	}

	s.renderFinal(action)
}

func (s *Spinner) snapshot() (files, tokens int, elapsed time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.files, s.tokens, time.Since(s.start)
}

func (s *Spinner) renderFrame(action string, frameIdx int) {
	f, t, elapsed := s.snapshot()
	m, sec, ms := splitElapsed(elapsed)

	frames := s.term.Symbols.SpinnerFrames
	frame := frames[frameIdx%len(frames)]

	s.term.mu.Lock()
	defer s.term.mu.Unlock()
	_, _ = fmt.Fprintf(
		s.term.Out,
		"\r\033[K%s %s... | Files: %s | Tokens: %s | Time: %02d:%02d.%03d",
		s.term.Cyan(frame),
		action,
		s.term.Green(strconv.Itoa(f)),
		s.term.Yellow(strconv.Itoa(t)),
		m, sec, ms,
	)
}

func (s *Spinner) renderFinal(action string) {
	f, t, elapsed := s.snapshot()
	m, sec, ms := splitElapsed(elapsed)

	prefix := ""
	if s.term.Caps.IsTTY && s.term.Caps.SupportsCursor {
		prefix = "\r\033[K"
	}

	s.term.mu.Lock()
	defer s.term.mu.Unlock()
	_, _ = fmt.Fprintf(
		s.term.Out,
		"%s%s %s... | Files: %s | Tokens: %s | Time: %02d:%02d.%03d\n",
		prefix,
		s.term.Green(s.term.Symbols.Check),
		action,
		s.term.Green(strconv.Itoa(f)),
		s.term.Yellow(strconv.Itoa(t)),
		m, sec, ms,
	)
}

func splitElapsed(d time.Duration) (minutes, seconds, millis int) {
	minutes = int(d.Minutes())
	seconds = int(d.Seconds()) % 60
	millis = int(d.Milliseconds()) % 1000
	return minutes, seconds, millis
}
