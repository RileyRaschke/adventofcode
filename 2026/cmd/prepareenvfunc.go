package cmd

import (
	"context"
	"errors"
	"log/slog"
	"slices"

	"github.com/rileyraschke/adventofcode/2026/internal/config"
	"github.com/urfave/cli/v3"
)

var (
	conf = config.DefaultConfig()
)

func prepareEnvFunc(ctx context.Context, cmd *cli.Command) (context.Context, error) {
	var err error
	// No config needed for config, and version
	if slices.Contains([]string{configCmd().Name, versionCmd().Name}, cmd.Args().First()) {
		return ctx, nil
	}

	// merge in yaml config (if provided)
	conf, err = config.ResolveConfig(cmd.String(configFlag.Name))
	if err != nil && !errors.Is(err, config.ErrNoConfigFound) {
		slog.Error("Failed to load configuration, see program help for configuration helpers", "error", err)
		return ctx, err
	}

	// initialize logging
	if logFile := cmd.String(logFileFlag.Name); logFile != "" {
		if logFile == "-" {
			conf.Log.Filename = ""
		} else {
			conf.Log.Filename = logFile
		}
	}
	// handle verbose flag
	if cmd.Bool(verboseFlag.Name) {
		conf.Log.Level = slog.LevelDebug.String()
	}
	// handle very verbose flag
	if cmd.Bool(vverboseFlag.Name) {
		conf.Log.Level = slog.LevelDebug.String()
		conf.Log.IncludeSource = true
	}
	logCloseFunc, err = config.InitLogger(conf.Log)
	return ctx, err
}
