package cmd

import (
	"context"
	"fmt"

	"github.com/rileyraschke/adventofcode/2026/internal/config"
	"github.com/urfave/cli/v3"
)

func versionCmd() *cli.Command {
	return &cli.Command{
		Name:  "version",
		Usage: "show version and source URL",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Printf("%s - %s\nSource Url: https://%s\n", config.Me, config.Version, config.SourceUrl)
			return nil
		},
	}
}
