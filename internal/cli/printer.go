// Copyright 2026 R3D HILLS. All Rights Reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
)

const summaryBoxInnerWidth = 58

// PrintSummaryBox draws a structured summary box using the default stdout terminal.
func PrintSummaryBox(title, path string, tokens int, filtered int) {
	Default.PrintSummaryBox(title, path, tokens, filtered)
}

// PrintSummaryBox draws a structured summary box tailored to the terminal's capabilities.
func (t *Terminal) PrintSummaryBox(title, path string, tokens int, filtered int) {
	if t == nil {
		return
	}

	sym := t.Symbols
	col := t.Colors
	horizRule := strings.Repeat(sym.Horiz, summaryBoxInnerWidth+2)

	titleCell := padRight(truncateRight(title, summaryBoxInnerWidth), summaryBoxInnerWidth)
	pathValue := padRight(truncateLeft(path, 50), 50)
	tokensValue := padRight(truncateRight(strconv.Itoa(tokens), 50), 50)
	filteredValue := padRight(truncateRight(strconv.Itoa(filtered), 48), 48)

	t.mu.Lock()
	defer t.mu.Unlock()

	_, _ = fmt.Fprintln(t.Out)
	_, _ = fmt.Fprintf(t.Out, "%s%s%s%s%s\n", col.Green, sym.TopLeft, horizRule, sym.TopRight, col.Reset)
	_, _ = fmt.Fprintf(t.Out, "%s%s %s %s%s\n", col.Green, sym.Vert, titleCell, sym.Vert, col.Reset)
	_, _ = fmt.Fprintf(t.Out, "%s%s%s%s%s\n", col.Green, sym.MidLeft, horizRule, sym.MidRight, col.Reset)
	_, _ = fmt.Fprintf(t.Out, "%s%s %sPath:   %s%s %s%s\n", col.Green, sym.Vert, col.Reset, pathValue, col.Green, sym.Vert, col.Reset)

	if tokens > 0 {
		_, _ = fmt.Fprintf(t.Out, "%s%s %sTokens: %s%s %s%s\n", col.Green, sym.Vert, col.Reset, tokensValue, col.Green, sym.Vert, col.Reset)
	}
	if filtered > 0 {
		_, _ = fmt.Fprintf(t.Out, "%s%s %sFiltered: %s%s %s%s\n", col.Yellow, sym.Vert, col.Reset, filteredValue, col.Yellow, sym.Vert, col.Reset)
	}

	_, _ = fmt.Fprintf(t.Out, "%s%s%s%s%s\n", col.Green, sym.BotLeft, horizRule, sym.BotRight, col.Reset)
}

// CustomHelp overrides the default flag.Usage to provide an Enterprise-grade help menu.
func CustomHelp() {
	w := flag.CommandLine.Output()
	if w == os.Stdout {
		Default.PrintHelp(w)
		return
	}
	Stderr.PrintHelp(w)
}

// PrintHelp renders the CLI usage guide onto w (or t.Out when w is nil) using t's color settings.
func (t *Terminal) PrintHelp(w io.Writer) {
	if t == nil {
		return
	}
	if w == nil {
		w = t.Out
	}

	col := t.Colors
	banner := `
 ____  ____  __  __ 
(  _ \(___ \(  \/  )
 )___/ / __/ )    ( 
(__)  (____)(_/\/\_)
`

	t.mu.Lock()
	defer t.mu.Unlock()

	_, _ = fmt.Fprintln(w, col.Cyan+banner+col.Reset)
	_, _ = fmt.Fprintln(w, col.Green+"Project2Markdown (P2M) - Enterprise AI Context Engine"+col.Reset)
	_, _ = fmt.Fprintln(w, col.Gray+"Version: 2.0.2 | Zero-Dependency"+col.Reset)

	_, _ = fmt.Fprintln(w, "\n"+col.Yellow+"USAGE:"+col.Reset)
	_, _ = fmt.Fprintln(w, "  p2m [flags]")

	_, _ = fmt.Fprintln(w, "\n"+col.Yellow+"CORE FLAGS:"+col.Reset)
	_, _ = fmt.Fprintf(w, "  %s--cli%s                  Run in CLI mode (bypasses the Web UI)\n", col.Cyan, col.Reset)
	_, _ = fmt.Fprintf(w, "  %s--restore <path>%s       Restore a project from a generated context file\n", col.Cyan, col.Reset)
	_, _ = fmt.Fprintf(w, "  %s--remote <url>%s         Process a remote GitHub repository (e.g., owner/repo)\n", col.Cyan, col.Reset)

	_, _ = fmt.Fprintln(w, "\n"+col.Yellow+"GENERATION OPTIONS:"+col.Reset)
	_, _ = fmt.Fprintf(w, "  %s--format <type>%s        Output format: md, xml, json (Default: md)\n", col.Cyan, col.Reset)
	_, _ = fmt.Fprintf(w, "  %s--output <path>%s        Specify the output directory (Default: current directory)\n", col.Cyan, col.Reset)
	_, _ = fmt.Fprintf(w, "  %s--include <rules>%s      Comma-separated list of files/folders to strictly include\n", col.Cyan, col.Reset)
	_, _ = fmt.Fprintf(w, "  %s--remove-comments%s      Strip comments from code to save AI tokens\n", col.Cyan, col.Reset)
	_, _ = fmt.Fprintf(w, "  %s--remove-empty-lines%s   Strip empty lines to save AI tokens\n", col.Cyan, col.Reset)
	_, _ = fmt.Fprintf(w, "  %s--ai-instructions%s      Inject strict restore instructions for AI at the top\n", col.Cyan, col.Reset)
	_, _ = fmt.Fprintf(w, "  %s--custom-prompt%s        Inject a custom prompt at the top of the file\n", col.Cyan, col.Reset)
	_, _ = fmt.Fprintf(w, "  %s--allow-secrets%s        Allow inclusion of sensitive files (.env, keys)\n", col.Cyan, col.Reset)

	_, _ = fmt.Fprintln(w, "\n"+col.Yellow+"EXAMPLES:"+col.Reset)
	_, _ = fmt.Fprintln(w, "  p2m --cli")
	_, _ = fmt.Fprintln(w, "  p2m --cli --format=xml --remove-comments")
	_, _ = fmt.Fprintln(w, "  p2m --cli --remote=NematollahShojaei/Project2Markdown")
	_, _ = fmt.Fprintln(w, "  p2m --restore=my_project_context.xml")
	_, _ = fmt.Fprintln(w)
}

func runeWidth(r rune) int {
	if r < 0x20 || (r >= 0x7f && r < 0xa0) {
		return 0
	}
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r) {
		return 0
	}
	if isWideRune(r) {
		return 2
	}
	return 1
}

func isWideRune(r rune) bool {
	return (r >= 0x1100 && r <= 0x115F) ||
		(r >= 0x2E80 && r <= 0x9FFF && r != 0x303F) ||
		(r >= 0xAC00 && r <= 0xD7A3) ||
		(r >= 0xF900 && r <= 0xFAFF) ||
		(r >= 0xFE10 && r <= 0xFE19) ||
		(r >= 0xFE30 && r <= 0xFE6F) ||
		(r >= 0xFF00 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6) ||
		(r >= 0x1F300 && r <= 0x1FAFF) ||
		(r >= 0x20000 && r <= 0x3FFFD)
}

func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		w += runeWidth(r)
	}
	return w
}

func truncateLeft(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if displayWidth(s) <= maxWidth {
		return s
	}

	runes := []rune(s)
	if maxWidth <= 3 {
		used := 0
		cut := len(runes)
		for i := len(runes) - 1; i >= 0; i-- {
			w := runeWidth(runes[i])
			if used+w > maxWidth {
				break
			}
			used += w
			if w > 0 {
				cut = i
			}
		}
		return string(runes[cut:])
	}

	budget := maxWidth - 3
	used := 0
	cut := len(runes)
	for i := len(runes) - 1; i >= 0; i-- {
		w := runeWidth(runes[i])
		if used+w > budget {
			break
		}
		used += w
		// Advance cut only when including a spacing rune so a trailing combining mark
		// is never left orphaned without its base rune.
		if w > 0 {
			cut = i
		}
	}
	return "..." + string(runes[cut:])
}

func truncateRight(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if displayWidth(s) <= maxWidth {
		return s
	}

	runes := []rune(s)
	if maxWidth <= 3 {
		used := 0
		end := 0
		for i, r := range runes {
			w := runeWidth(r)
			if used+w > maxWidth {
				break
			}
			used += w
			end = i + 1
		}
		return string(runes[:end])
	}

	budget := maxWidth - 3
	used := 0
	end := 0
	for i, r := range runes {
		w := runeWidth(r)
		if used+w > budget {
			break
		}
		used += w
		end = i + 1
	}
	return string(runes[:end]) + "..."
}

func padRight(s string, targetWidth int) string {
	w := displayWidth(s)
	if w >= targetWidth {
		return s
	}
	return s + strings.Repeat(" ", targetWidth-w)
}
