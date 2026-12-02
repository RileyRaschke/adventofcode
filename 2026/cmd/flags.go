package cmd

import "github.com/urfave/cli/v3"

var (
	configFlag = &cli.StringFlag{
		Name:    "conf",
		Aliases: []string{"C"},
		Usage:   "use specified config file",
	}
	logFileFlag = &cli.StringFlag{
		Name:    "log_file",
		Aliases: []string{"log", "l"},
		Usage:   "use log file, provide `-` to override configured logging for stdout",
	}
	verboseFlag = &cli.BoolFlag{
		Name:    "verbose",
		Aliases: []string{"v"},
		Usage:   "force debug level logging",
	}
	vverboseFlag = &cli.BoolFlag{
		Name:    "very_verbose",
		Aliases: []string{"vv"},
		Usage:   "force debug level logging and include source",
	}
	defaultConfigFlag = &cli.BoolFlag{
		Name:    "default",
		Aliases: []string{"defaultStruct"},
		Usage:   "dump default config struct rather than embedded example",
	}
	dumpConfigFlag = &cli.BoolFlag{
		Name:  "dump",
		Usage: "dump resolved configuration",
	}
	part1InFileFlag = &cli.StringFlag{
		Name:    "i1",
		Aliases: []string{"part1input"},
		Usage:   "use specified file for part 1 input data; - for stdin",
	}
	part2InFileFlag = &cli.StringFlag{
		Name:    "i2",
		Aliases: []string{"part2input"},
		Usage:   "use specified file for part 2 input data; - for stdin",
	}
)
