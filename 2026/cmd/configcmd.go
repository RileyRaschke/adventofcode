package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/goccy/go-yaml"
	"github.com/rileyraschke/adventofcode/2026/internal/config"
	"github.com/urfave/cli/v3"
)

func configCmd() *cli.Command {
	return &cli.Command{
		Name: "config",
		Flags: []cli.Flag{
			defaultConfigFlag,
			dumpConfigFlag,
		},
		Usage: "print config template to stdout",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Bool(defaultConfigFlag.Name) {
				dc := config.DefaultConfig()
				data, err := yaml.Marshal(dc)
				if err != nil {
					return err
				}
				fmt.Fprint(os.Stdout, string(data))
				return nil
			}

			if cmd.Bool(dumpConfigFlag.Name) {
				var err error
				conf, err = config.ResolveConfig(cmd.String(configFlag.Name))
				if err != nil {
					slog.Error("Failed to resolve configuration", "error", err)
					return err
				}

				data, err := yaml.Marshal(conf)
				if err != nil {
					return err
				}
				fmt.Fprint(os.Stdout, string(data))
				return nil
			}

			// embedded yaml file with inline docs
			fmt.Fprint(os.Stdout, string(config.DocumentedYamlConfig))
			return nil
		},
	}
}
