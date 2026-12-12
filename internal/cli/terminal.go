// Copyright 2026 R3D HILLS. All Rights Reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cli

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
)

// Capabilities describes the rendering capabilities detected for an output stream.
type Capabilities struct {
	IsTTY           bool
	SupportsColor   bool
	SupportsCursor  bool
	SupportsUnicode bool
}

// Palette holds ANSI color sequences, or empty strings when color is disabled.
type Palette struct {
	Reset  string
	Red    string
	Green  string
	Yellow string
	Blue   string
	Cyan   string
	Gray   string
}

// SymbolSet holds box-drawing, spinner, and status glyphs for Unicode or ASCII output.
type SymbolSet struct {
	TopLeft       string
	Horiz         string
	TopRight      string
	Vert          string
	MidLeft       string
	MidRight      string
	BotLeft       string
	BotRight      string
	SpinnerFrames []string
	Check         string
	Warning       string
}

// Terminal wraps an output writer alongside its detected capabilities, palette, and symbols.
type Terminal struct {
	Out     io.Writer
	Caps    Capabilities
	Colors  Palette
	Symbols SymbolSet
	mu      sync.Mutex
}

// Default and Stderr are initialized to safe non-color defaults and updated by Init.
var (
	Default = NewTerminal(os.Stdout, Capabilities{})
	Stderr  = NewTerminal(os.Stderr, Capabilities{})
)

// Init initializes terminal capabilities for stdout and stderr, enabling Windows VT100
// processing where supported. The returned function safely restores prior console modes.
func Init() func() {
	outProbe, restoreOut := initPlatformStream(os.Stdout)
	errProbe, restoreErr := initPlatformStream(os.Stderr)

	Default = NewTerminal(os.Stdout, DetectCapabilities(outProbe, runtime.GOOS, os.Getenv))
	Stderr = NewTerminal(os.Stderr, DetectCapabilities(errProbe, runtime.GOOS, os.Getenv))

	var once sync.Once
	return func() {
		once.Do(func() {
			restoreErr()
			restoreOut()
		})
	}
}

// DetectCapabilities resolves terminal capabilities from a platform stream probe and environment lookup.
func DetectCapabilities(probe platformProbe, goos string, lookupEnv func(string) string) Capabilities {
	if lookupEnv == nil {
		lookupEnv = func(string) string { return "" }
	}

	term := strings.ToLower(strings.TrimSpace(lookupEnv("TERM")))
	isDumb := term == "dumb"

	var supportsCursor bool
	if probe.isTTY && !isDumb {
		if goos == "windows" {
			supportsCursor = probe.ansiEnabled ||
				lookupEnv("WT_SESSION") != "" ||
				strings.EqualFold(strings.TrimSpace(lookupEnv("ConEmuANSI")), "ON") ||
				lookupEnv("ANSICON") != "" ||
				strings.EqualFold(strings.TrimSpace(lookupEnv("TERM_PROGRAM")), "vscode")
		} else {
			supportsCursor = term != ""
		}
	}

	var supportsColor bool
	switch {
	case lookupEnv("NO_COLOR") != "":
		supportsColor = false
	case isDumb:
		supportsColor = false
	case isTruthyColorEnv(lookupEnv("FORCE_COLOR")) || isTruthyColorEnv(lookupEnv("CLICOLOR_FORCE")):
		supportsColor = true
	case strings.TrimSpace(lookupEnv("CLICOLOR")) == "0":
		supportsColor = false
	default:
		supportsColor = supportsCursor
	}

	return Capabilities{
		IsTTY:           probe.isTTY,
		SupportsColor:   supportsColor,
		SupportsCursor:  supportsCursor,
		SupportsUnicode: detectUnicode(probe, goos, lookupEnv),
	}
}

func isTruthyColorEnv(val string) bool {
	trimmed := strings.TrimSpace(val)
	return trimmed != "" && trimmed != "0"
}

func detectUnicode(probe platformProbe, goos string, lookupEnv func(string) string) bool {
	for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if loc := strings.TrimSpace(lookupEnv(key)); loc != "" {
			lower := strings.ToLower(loc)
			return strings.Contains(lower, "utf-8") || strings.Contains(lower, "utf8")
		}
	}

	switch goos {
	case "windows":
		return probe.unicodeHint ||
			lookupEnv("WT_SESSION") != "" ||
			strings.EqualFold(strings.TrimSpace(lookupEnv("TERM_PROGRAM")), "vscode") ||
			lookupEnv("MSYSTEM") != ""
	case "darwin":
		return true
	default:
		return false
	}
}

// NewTerminal constructs a Terminal configured for out using the provided capabilities.
func NewTerminal(out io.Writer, caps Capabilities) *Terminal {
	if out == nil {
		out = io.Discard
	}

	var colors Palette
	if caps.SupportsColor {
		colors = Palette{
			Reset:  "\033[0m",
			Red:    "\033[31m",
			Green:  "\033[32m",
			Yellow: "\033[33m",
			Blue:   "\033[34m",
			Cyan:   "\033[36m",
			Gray:   "\033[90m",
		}
	}

	var symbols SymbolSet
	if caps.SupportsUnicode {
		symbols = SymbolSet{
			TopLeft:       "╭",
			Horiz:         "─",
			TopRight:      "╮",
			Vert:          "│",
			MidLeft:       "├",
			MidRight:      "┤",
			BotLeft:       "╰",
			BotRight:      "╯",
			SpinnerFrames: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
			Check:         "✓",
			Warning:       "⚠",
		}
	} else {
		symbols = SymbolSet{
			TopLeft:       "+",
			Horiz:         "-",
			TopRight:      "+",
			Vert:          "|",
			MidLeft:       "+",
			MidRight:      "+",
			BotLeft:       "+",
			BotRight:      "+",
			SpinnerFrames: []string{"|", "/", "-", "\\"},
			Check:         "[OK]",
			Warning:       "[WARN]",
		}
	}

	return &Terminal{
		Out:     out,
		Caps:    caps,
		Colors:  colors,
		Symbols: symbols,
	}
}

// Colorize wraps text in the given ANSI color sequence when color output is enabled.
func (t *Terminal) Colorize(color, text string) string {
	if t == nil || !t.Caps.SupportsColor || color == "" {
		return text
	}
	return color + text + t.Colors.Reset
}

// Cyan wraps text in cyan when color output is enabled.
func (t *Terminal) Cyan(text string) string {
	if t == nil {
		return text
	}
	return t.Colorize(t.Colors.Cyan, text)
}

// Green wraps text in green when color output is enabled.
func (t *Terminal) Green(text string) string {
	if t == nil {
		return text
	}
	return t.Colorize(t.Colors.Green, text)
}

// Yellow wraps text in yellow when color output is enabled.
func (t *Terminal) Yellow(text string) string {
	if t == nil {
		return text
	}
	return t.Colorize(t.Colors.Yellow, text)
}

// Red wraps text in red when color output is enabled.
func (t *Terminal) Red(text string) string {
	if t == nil {
		return text
	}
	return t.Colorize(t.Colors.Red, text)
}

// Gray wraps text in gray when color output is enabled.
func (t *Terminal) Gray(text string) string {
	if t == nil {
		return text
	}
	return t.Colorize(t.Colors.Gray, text)
}

// PrintInline writes a single-line status update, overwriting the current line in interactive
// VT terminals or writing clean newline-terminated lines in non-interactive streams.
func (t *Terminal) PrintInline(format string, args ...any) {
	if t == nil {
		return
	}
	msg := fmt.Sprintf(format, args...)
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Caps.IsTTY && t.Caps.SupportsCursor {
		_, _ = fmt.Fprintf(t.Out, "\r\033[K%s", msg)
	} else {
		_, _ = fmt.Fprintf(t.Out, "%s\n", msg)
	}
}

// FinishInline completes an inline progress sequence by emitting a newline on interactive terminals.
func (t *Terminal) FinishInline() {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Caps.IsTTY && t.Caps.SupportsCursor {
		_, _ = fmt.Fprintln(t.Out)
	}
}
