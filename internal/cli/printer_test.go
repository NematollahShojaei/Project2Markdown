// Copyright 2026 R3D HILLS. All Rights Reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cli

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

var ansiCSIRe = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripANSI(s string) string {
	return ansiCSIRe.ReplaceAllString(s, "")
}

func assertBoxAlignment(t *testing.T, rendered string) {
	t.Helper()
	plain := stripANSI(rendered)
	lines := strings.Split(strings.TrimSpace(plain), "\n")
	if len(lines) < 5 {
		t.Fatalf("expected at least 5 lines in box, got %d:\n%s", len(lines), plain)
	}

	expectedWidth := displayWidth(lines[0])
	if expectedWidth != summaryBoxInnerWidth+4 {
		t.Fatalf("expected box line width %d, got %d (%q)", summaryBoxInnerWidth+4, expectedWidth, lines[0])
	}

	for i, line := range lines {
		if w := displayWidth(line); w != expectedWidth {
			t.Errorf("line %d has display width %d, want %d: %q", i, w, expectedWidth, line)
		}
	}
}

func TestPrintSummaryBox_UnicodeAndColor(t *testing.T) {
	var buf bytes.Buffer
	term := NewTerminal(&buf, Capabilities{
		IsTTY:           true,
		SupportsColor:   true,
		SupportsCursor:  true,
		SupportsUnicode: true,
	})

	term.PrintSummaryBox("SUCCESS! Context Generated", `E:\Github\Project2Markdown\Project2Markdown_context.md`, 45367, 2)
	out := buf.String()

	if !strings.Contains(out, "\033[32m") || !strings.Contains(out, "\033[33m") {
		t.Fatalf("expected ANSI green and yellow sequences in output:\n%s", out)
	}
	if !strings.Contains(out, "╭") || !strings.Contains(out, "╰") || !strings.Contains(out, "│") {
		t.Fatalf("expected Unicode box drawing characters in output:\n%s", out)
	}
	assertBoxAlignment(t, out)
}

func TestPrintSummaryBox_ASCIIAndNoColor(t *testing.T) {
	var buf bytes.Buffer
	term := NewTerminal(&buf, Capabilities{
		IsTTY:           false,
		SupportsColor:   false,
		SupportsCursor:  false,
		SupportsUnicode: false,
	})

	term.PrintSummaryBox("SUCCESS! Context Generated", `E:\Github\Project2Markdown\Project2Markdown_context.md`, 45367, 1)
	out := buf.String()

	if strings.Contains(out, "\x1b") {
		t.Fatalf("expected zero ESC bytes when color is disabled, got:\n%q", out)
	}
	if !strings.Contains(out, "+---") || !strings.Contains(out, "|") {
		t.Fatalf("expected ASCII box borders, got:\n%s", out)
	}
	assertBoxAlignment(t, out)
}

func TestPrintSummaryBox_UnicodePathTruncationAndAlignment(t *testing.T) {
	paths := []struct {
		name string
		path string
	}{
		{
			name: "long Persian path",
			path: `E:\پروژه‌ها\نمونه_بزرگ\پوشه_طولانی_اول\زیرپوشه_بسیار_طولانی_دوم\خروجی_نهایی_پروژه.md`,
		},
		{
			name: "long CJK wide path",
			path: `/Users/开发者/工作区/超长项目目录名称测试/子目录/项目上下文输出文件_context.md`,
		},
		{
			name: "long emoji path",
			path: `/tmp/🚀/📁/🔥_very_long_directory_name_for_unicode_truncation_test/output_context.md`,
		},
	}

	for _, tc := range paths {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			term := NewTerminal(&buf, Capabilities{
				IsTTY:           true,
				SupportsColor:   false,
				SupportsCursor:  true,
				SupportsUnicode: true,
			})

			term.PrintSummaryBox("SUCCESS! Context Generated", tc.path, 12345, 0)
			out := buf.String()

			if !utf8.ValidString(out) {
				t.Fatalf("output contains invalid UTF-8: %q", out)
			}
			if strings.ContainsRune(out, '\ufffd') {
				t.Fatalf("output contains replacement character U+FFFD: %q", out)
			}
			assertBoxAlignment(t, out)
		})
	}
}

func TestPrintHelp_NoColor(t *testing.T) {
	var buf bytes.Buffer
	term := NewTerminal(&buf, Capabilities{SupportsColor: false})
	term.PrintHelp(&buf)

	out := buf.String()
	if strings.Contains(out, "\x1b") {
		t.Fatalf("PrintHelp emitted ANSI escape sequences when color is disabled: %q", out)
	}
	if !strings.Contains(out, "USAGE:") || !strings.Contains(out, "--cli") {
		t.Fatalf("PrintHelp output missing expected sections:\n%s", out)
	}
}
