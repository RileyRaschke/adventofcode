package cmd

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/rileyraschke/adventofcode/2026/internal/config"
	"github.com/urfave/cli/v3"
)

func day01Cmd() *cli.Command {
	return &cli.Command{
		Name:    "day1",
		Aliases: []string{"day01"},
		Usage:   "day1",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			slog.Info("running day01 command", "config.Version", config.Version, "config.SourceUrl", config.SourceUrl)
			fmt.Println("reading data from standard input...")
			return nil
		},
	}
}
