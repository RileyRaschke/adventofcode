package cmd

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/rileyraschke/adventofcode/2026/internal/config"
	task "github.com/rileyraschke/adventofcode/2026/internal/day03"
	"github.com/urfave/cli/v3"
)

func day03Cmd() *cli.Command {
	return &cli.Command{
		Name:    task.PROC_PREFIX,
		Aliases: []string{"day3"},
		Usage:   fmt.Sprintf("Do %s things", task.PROC_PREFIX),
		Flags: []cli.Flag{
			inFileFlag,
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			slog.Info("running command", "cmd", task.PROC_PREFIX, "config.Version", config.Version, "config.SourceUrl", config.SourceUrl)
			return runTask(task.Run, task.PROC_PREFIX, cmd.String(inFileFlag.Name))
		},
	}
}
