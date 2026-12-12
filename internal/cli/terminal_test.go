// Copyright 2026 R3D HILLS. All Rights Reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cli

import (
	"bytes"
	"strings"
	"testing"
)

func envMap(m map[string]string) func(string) string {
	return func(k string) string {
		return m[k]
	}
}

func TestDetectCapabilities(t *testing.T) {
	tests := []struct {
		name  string
		probe platformProbe
		goos  string
		env   map[string]string
		want  Capabilities
	}{
		{
			name:  "windows interactive VT console with CP65001",
			probe: platformProbe{isTTY: true, ansiEnabled: true, unicodeHint: true},
			goos:  "windows",
			env:   map[string]string{},
			want:  Capabilities{IsTTY: true, SupportsColor: true, SupportsCursor: true, SupportsUnicode: true},
		},
		{
			name:  "windows interactive VT console with legacy CP437",
			probe: platformProbe{isTTY: true, ansiEnabled: true, unicodeHint: false},
			goos:  "windows",
			env:   map[string]string{},
			want:  Capabilities{IsTTY: true, SupportsColor: true, SupportsCursor: true, SupportsUnicode: false},
		},
		{
			name:  "windows Terminal WT_SESSION overrides legacy hint",
			probe: platformProbe{isTTY: true, ansiEnabled: false, unicodeHint: false},
			goos:  "windows",
			env:   map[string]string{"WT_SESSION": "guid-123"},
			want:  Capabilities{IsTTY: true, SupportsColor: true, SupportsCursor: true, SupportsUnicode: true},
		},
		{
			name:  "windows ConEmuANSI=ON enables color and cursor",
			probe: platformProbe{isTTY: true, ansiEnabled: false, unicodeHint: false},
			goos:  "windows",
			env:   map[string]string{"ConEmuANSI": "on"},
			want:  Capabilities{IsTTY: true, SupportsColor: true, SupportsCursor: true, SupportsUnicode: false},
		},
		{
			name:  "windows ANSICON enables color and cursor",
			probe: platformProbe{isTTY: true, ansiEnabled: false, unicodeHint: false},
			goos:  "windows",
			env:   map[string]string{"ANSICON": "1"},
			want:  Capabilities{IsTTY: true, SupportsColor: true, SupportsCursor: true, SupportsUnicode: false},
		},
		{
			name:  "windows VS Code terminal enables VT and Unicode",
			probe: platformProbe{isTTY: true, ansiEnabled: false, unicodeHint: false},
			goos:  "windows",
			env:   map[string]string{"TERM_PROGRAM": "vscode"},
			want:  Capabilities{IsTTY: true, SupportsColor: true, SupportsCursor: true, SupportsUnicode: true},
		},
		{
			name:  "windows MSYS2 / Git Bash sets Unicode via MSYSTEM",
			probe: platformProbe{isTTY: true, ansiEnabled: true, unicodeHint: false},
			goos:  "windows",
			env:   map[string]string{"MSYSTEM": "MINGW64"},
			want:  Capabilities{IsTTY: true, SupportsColor: true, SupportsCursor: true, SupportsUnicode: true},
		},
		{
			name:  "windows Win7 CMD without VT or ANSICON degrades cleanly",
			probe: platformProbe{isTTY: true, ansiEnabled: false, unicodeHint: false},
			goos:  "windows",
			env:   map[string]string{},
			want:  Capabilities{IsTTY: true, SupportsColor: false, SupportsCursor: false, SupportsUnicode: false},
		},
		{
			name:  "NO_COLOR=1 disables color even with FORCE_COLOR=1",
			probe: platformProbe{isTTY: true, ansiEnabled: true, unicodeHint: true},
			goos:  "linux",
			env:   map[string]string{"TERM": "xterm-256color", "LANG": "en_US.UTF-8", "NO_COLOR": "1", "FORCE_COLOR": "1"},
			want:  Capabilities{IsTTY: true, SupportsColor: false, SupportsCursor: true, SupportsUnicode: true},
		},
		{
			name:  "empty NO_COLOR does not disable color",
			probe: platformProbe{isTTY: true, ansiEnabled: true, unicodeHint: true},
			goos:  "linux",
			env:   map[string]string{"TERM": "xterm-256color", "LANG": "en_US.UTF-8", "NO_COLOR": ""},
			want:  Capabilities{IsTTY: true, SupportsColor: true, SupportsCursor: true, SupportsUnicode: true},
		},
		{
			name:  "FORCE_COLOR=1 enables color on piped stdout without cursor",
			probe: platformProbe{isTTY: false, ansiEnabled: false, unicodeHint: false},
			goos:  "linux",
			env:   map[string]string{"FORCE_COLOR": "1", "LANG": "en_US.UTF-8"},
			want:  Capabilities{IsTTY: false, SupportsColor: true, SupportsCursor: false, SupportsUnicode: true},
		},
		{
			name:  "FORCE_COLOR=0 does not force color",
			probe: platformProbe{isTTY: false, ansiEnabled: false, unicodeHint: false},
			goos:  "linux",
			env:   map[string]string{"FORCE_COLOR": "0", "LANG": "en_US.UTF-8"},
			want:  Capabilities{IsTTY: false, SupportsColor: false, SupportsCursor: false, SupportsUnicode: true},
		},
		{
			name:  "CLICOLOR_FORCE=1 enables color on pipe",
			probe: platformProbe{isTTY: false},
			goos:  "darwin",
			env:   map[string]string{"CLICOLOR_FORCE": "1"},
			want:  Capabilities{IsTTY: false, SupportsColor: true, SupportsCursor: false, SupportsUnicode: true},
		},
		{
			name:  "CLICOLOR=0 disables color on TTY",
			probe: platformProbe{isTTY: true, ansiEnabled: true},
			goos:  "linux",
			env:   map[string]string{"TERM": "xterm-256color", "LANG": "en_US.UTF-8", "CLICOLOR": "0"},
			want:  Capabilities{IsTTY: true, SupportsColor: false, SupportsCursor: true, SupportsUnicode: true},
		},
		{
			name:  "TERM=dumb disables both color and cursor even with FORCE_COLOR",
			probe: platformProbe{isTTY: true, ansiEnabled: true},
			goos:  "linux",
			env:   map[string]string{"TERM": "dumb", "FORCE_COLOR": "1", "LANG": "en_US.UTF-8"},
			want:  Capabilities{IsTTY: true, SupportsColor: false, SupportsCursor: false, SupportsUnicode: true},
		},
		{
			name:  "linux TTY with empty TERM disables cursor and color",
			probe: platformProbe{isTTY: true, ansiEnabled: true},
			goos:  "linux",
			env:   map[string]string{"LANG": "en_US.UTF-8"},
			want:  Capabilities{IsTTY: true, SupportsColor: false, SupportsCursor: false, SupportsUnicode: true},
		},
		{
			name:  "LC_ALL=C disables Unicode even when LANG is UTF-8",
			probe: platformProbe{isTTY: true, ansiEnabled: true},
			goos:  "linux",
			env:   map[string]string{"TERM": "xterm-256color", "LC_ALL": "C", "LANG": "en_US.UTF-8"},
			want:  Capabilities{IsTTY: true, SupportsColor: true, SupportsCursor: true, SupportsUnicode: false},
		},
		{
			name:  "darwin with empty locale defaults to Unicode",
			probe: platformProbe{isTTY: true, ansiEnabled: true},
			goos:  "darwin",
			env:   map[string]string{"TERM": "xterm-256color"},
			want:  Capabilities{IsTTY: true, SupportsColor: true, SupportsCursor: true, SupportsUnicode: true},
		},
		{
			name:  "linux with empty locale falls back to ASCII",
			probe: platformProbe{isTTY: true, ansiEnabled: true},
			goos:  "linux",
			env:   map[string]string{"TERM": "xterm-256color"},
			want:  Capabilities{IsTTY: true, SupportsColor: true, SupportsCursor: true, SupportsUnicode: false},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := DetectCapabilities(tc.probe, tc.goos, envMap(tc.env))
			if got != tc.want {
				t.Fatalf("DetectCapabilities() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestTerminalColorizeAndInline(t *testing.T) {
	t.Run("color disabled returns plain text", func(t *testing.T) {
		var buf bytes.Buffer
		term := NewTerminal(&buf, Capabilities{SupportsColor: false})
		got := term.Cyan("hello")
		if got != "hello" {
			t.Fatalf("expected plain text, got %q", got)
		}
		if strings.Contains(got, "\x1b") {
			t.Fatalf("unexpected ANSI escape sequence in %q", got)
		}
	})

	t.Run("color enabled wraps text", func(t *testing.T) {
		var buf bytes.Buffer
		term := NewTerminal(&buf, Capabilities{SupportsColor: true})
		got := term.Red("error")
		if got != "\033[31merror\033[0m" {
			t.Fatalf("unexpected colorized text: %q", got)
		}
	})

	t.Run("PrintInline interactive vs non-interactive", func(t *testing.T) {
		var ttyBuf bytes.Buffer
		ttyTerm := NewTerminal(&ttyBuf, Capabilities{IsTTY: true, SupportsCursor: true})
		ttyTerm.PrintInline("Downloading... %.1f MB", 1.5)
		ttyTerm.FinishInline()
		if ttyBuf.String() != "\r\033[KDownloading... 1.5 MB\n" {
			t.Fatalf("unexpected interactive output: %q", ttyBuf.String())
		}

		var pipeBuf bytes.Buffer
		pipeTerm := NewTerminal(&pipeBuf, Capabilities{IsTTY: false, SupportsCursor: false})
		pipeTerm.PrintInline("Downloading... %.1f MB", 1.5)
		pipeTerm.FinishInline()
		if pipeBuf.String() != "Downloading... 1.5 MB\n" {
			t.Fatalf("unexpected pipe output: %q", pipeBuf.String())
		}
		if strings.ContainsAny(pipeBuf.String(), "\r\x1b") {
			t.Fatalf("pipe output leaked CR or ESC: %q", pipeBuf.String())
		}
	})
}
