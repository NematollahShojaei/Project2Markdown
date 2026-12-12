// Copyright 2026 R3D HILLS. All Rights Reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/nematollahshojaei/project2markdown/v2/internal/cli"
	"github.com/nematollahshojaei/project2markdown/v2/internal/core"
	"github.com/nematollahshojaei/project2markdown/v2/internal/remote"
	"github.com/nematollahshojaei/project2markdown/v2/internal/server"
	"github.com/nematollahshojaei/project2markdown/v2/web"
)

func main() {
	os.Exit(run())
}

func run() int {
	restoreTerminal := cli.Init()
	defer restoreTerminal()

	sigCh := make(chan os.Signal, 1)
	done := make(chan struct{})
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer func() {
		signal.Stop(sigCh)
		close(done)
	}()
	go func() {
		select {
		case <-sigCh:
			restoreTerminal()
			os.Exit(130)
		case <-done:
		}
	}()

	// Override default flag usage with our Enterprise Help Menu
	flag.Usage = cli.CustomHelp

	// Parse CLI flags
	restoreFlag := flag.String("restore", "", "Path to the markdown file to restore the project from")
	cliFlag := flag.Bool("cli", false, "Run in CLI mode to generate context in the current directory without UI")
	formatFlag := flag.String("format", "md", "Output format for CLI mode: md, xml, json")
	outputFlag := flag.String("output", "", "Specify the output directory (default: source directory)")
	includeFlag := flag.String("include", "", "Comma-separated list of files/folders to strictly include")
	removeCommentsFlag := flag.Bool("remove-comments", false, "Remove comment lines to save tokens")
	removeEmptyLinesFlag := flag.Bool("remove-empty-lines", false, "Remove empty lines to save tokens")
	aiInstructionsFlag := flag.Bool("ai-instructions", false, "Inject strict restore instructions for AI")
	allowSecretsFlag := flag.Bool("allow-secrets", false, "Allow inclusion of sensitive files (.env, keys)")
	customPromptFlag := flag.String("custom-prompt", "", "Inject a custom prompt at the top of the file")
	uiFlag := flag.Bool("ui", false, "Launch the visual web interface (Default behavior)")
	remoteFlag := flag.String("remote", "", "GitHub repository URL or owner/repo to process remotely")
	flag.Parse()

	// Route 1: Reverse Generation Engine (CLI)
	if *restoreFlag != "" {
		spinner := cli.NewSpinner()
		fmt.Println(cli.Default.Cyan(fmt.Sprintf("Project2Markdown: Initiating Reverse Generation from [%s]", *restoreFlag)))

		core.SetWarningHandler(func(msg string) {
			spinner.LogLine("%s", cli.Default.Yellow(msg))
		})
		defer core.SetWarningHandler(nil)

		spinner.Start("Restoring Project")

		onProgress := func(filesProcessed, currentTokens int, currentPath string) {
			spinner.Update(filesProcessed, currentTokens)
		}

		// Zero-Bug Policy: Apply the output flag to the restore engine as well
		err := core.RestoreProject(*restoreFlag, *outputFlag, onProgress)
		spinner.Stop()

		if err != nil {
			fmt.Fprintf(os.Stderr, "\n%s\n", cli.Stderr.Red(fmt.Sprintf("Fatal Error: %v", err)))
			return 1
		}
		cli.PrintSummaryBox("SUCCESS! Project Restored", *restoreFlag, 0, 0)
		return 0
	}

	// Route 2: Fast CLI Generation Mode
	if *cliFlag || *remoteFlag != "" {
		targetDir := ""
		cleanupDir := ""
		outName := ""
		outputDir := *outputFlag

		if *remoteFlag != "" {
			fmt.Printf("Downloading remote repository: %s...\n", *remoteFlag)

			onDownloadProgress := func(downloaded, total int64) {
				mb := float64(downloaded) / (1024 * 1024)
				if total > 0 {
					totalMB := float64(total) / (1024 * 1024)
					cli.Default.PrintInline("Downloading... %.1f MB / %.1f MB", mb, totalMB)
				} else {
					cli.Default.PrintInline("Downloading... %.1f MB", mb)
				}
			}

			extractedPath, tmpDir, err := remote.DownloadAndExtractRepo(*remoteFlag, onDownloadProgress)
			cli.Default.FinishInline()

			if err != nil {
				fmt.Fprintf(os.Stderr, "%s\n", cli.Stderr.Red(fmt.Sprintf("Fatal Error downloading repo: %v", err)))
				return 1
			}
			targetDir = extractedPath
			cleanupDir = tmpDir

			// Zero-Bug Policy: Prevent saving the output file inside the temporary directory
			if outputDir == "" {
				cwd, _ := os.Getwd()
				outputDir = cwd
			}

			parts := strings.Split(strings.Trim(strings.TrimPrefix(strings.TrimPrefix(*remoteFlag, "https://github.com/"), "github.com/"), "/"), "/")
			repoName := "repo"
			if len(parts) >= 2 {
				repoName = parts[1]
			}
			outName = repoName + "_context." + *formatFlag
		}

		spinner := cli.NewSpinner()
		fmt.Println(cli.Default.Cyan(fmt.Sprintf("Project2Markdown: Processing folder in %s format", strings.ToUpper(*formatFlag))))

		// UX Standard: Warn the user explicitly if they bypass the security blacklist
		if *allowSecretsFlag {
			fmt.Println(cli.Default.Yellow(fmt.Sprintf("%s WARNING: Sensitive files inclusion is enabled. Ensure you do not leak production secrets to AI.", cli.Default.Symbols.Warning)))
		}

		core.SetWarningHandler(func(msg string) {
			spinner.LogLine("%s", cli.Default.Yellow(msg))
		})
		defer core.SetWarningHandler(nil)

		spinner.Start("Generating Context")

		onProgress := func(filesProcessed, currentTokens int, currentPath string) {
			spinner.Update(filesProcessed, currentTokens)
		}

		onBlocked := func(path string) {
			spinner.LogLine("%s %s (Sensitive File)", cli.Default.Yellow("[FILTERED]"), path)
		}

		outputFile, tokens, filtered, err := core.GenerateProject(
			targetDir, outputDir, outName, "", *formatFlag, *includeFlag,
			*removeCommentsFlag, *removeEmptyLinesFlag, *aiInstructionsFlag,
			*customPromptFlag, *allowSecretsFlag, onProgress, onBlocked,
		)

		spinner.Stop()

		if cleanupDir != "" {
			os.RemoveAll(cleanupDir)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "\n%s\n", cli.Stderr.Red(fmt.Sprintf("Fatal Error: %v", err)))
			return 1
		}
		cli.PrintSummaryBox("SUCCESS! Context Generated", outputFile, tokens, filtered)
		return 0
	}

	// Route 3: Default to Web UI (Double-click friendly)
	// If no flags are provided, or --ui is explicitly called, launch the UI.
	_ = uiFlag // Ignored, as UI is now the default fallback

	// server.StartUI exits directly via os.Exit(0) on /api/shutdown or /api/disconnect,
	// bypassing deferred cleanup; restore the parent console mode beforehand.
	restoreTerminal()
	server.StartUI("8989", web.UIHTML)
	return 0
}
