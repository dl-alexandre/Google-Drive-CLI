package main

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/alecthomas/kong"
	"github.com/dl-alexandre/gdrv/internal/cache"
	"github.com/dl-alexandre/gdrv/internal/cli"
	"github.com/dl-alexandre/gdrv/internal/types"
	"github.com/dl-alexandre/gdrv/internal/utils"
	"github.com/dl-alexandre/gdrv/pkg/version"
	"github.com/google/uuid"
)

func runWithArgs(args []string, stdout, stderr io.Writer) int {
	var c cli.CLI
	exitCode := -1
	parser, err := kong.New(
		&c,
		kong.Name("gdrv"),
		kong.Description(`gdrv is a command-line tool for interacting with Google Drive.
It supports file operations, folder management, permissions, and more.

All commands support JSON output for automation and scripting.`),
		kong.Vars{"version": version.Version},
		kong.UsageOnError(),
		kong.Writers(stdout, stderr),
		kong.Exit(func(code int) { exitCode = code }),
	)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gdrv: error: %v\n", err)
		return 1
	}

	ctx, err := parser.Parse(args)
	if exitCode >= 0 {
		return exitCode
	}
	if err != nil {
		if machineOutputRequested(args) {
			if writeErr := writeParseErrorJSON(stderr, err); writeErr != nil {
				_, _ = fmt.Fprintf(stderr, "gdrv: error: could not write parse error: %v\n", writeErr)
				return 1
			}
			return utils.ExitInvalidArgument
		}
		parser.FatalIfErrorf(err)
		return exitCode
	}

	// Perform automatic update check in background (non-blocking).
	updateCache := cache.NewMemoryCache(cache.MemoryCacheOptions{DefaultTTL: 24 * time.Hour})
	cli.AutoUpdateCheck(updateCache)

	if err := ctx.Run(&c.Globals); err != nil {
		parser.Fatalf("error: %v", err)
		return exitCode
	}
	return 0
}

func machineOutputRequested(args []string) bool {
	for i, arg := range args {
		switch {
		case arg == "--json", arg == "--json=true", arg == "--output=json":
			return true
		case arg == "--output" && i+1 < len(args) && args[i+1] == "json":
			return true
		}
	}
	return false
}

func writeParseErrorJSON(w io.Writer, parseErr error) error {
	cliErr := utils.NewCLIError(utils.ErrCodeInvalidArgument, parseErr.Error()).
		WithContext("stage", "parse").
		Build()
	output := types.CLIOutput{
		SchemaVersion: utils.SchemaVersion,
		TraceID:       uuid.NewString(),
		Command:       "parse",
		Data:          nil,
		Warnings:      []types.CLIWarning{},
		Errors:        []types.CLIError{cliErr},
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
}
