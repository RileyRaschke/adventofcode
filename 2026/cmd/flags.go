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
	inFileFlag = &cli.StringFlag{
		Name:    "i",
		Aliases: []string{"input_file"},
		Usage:   "use specified file for input data; provide `-` for stdin",
	}
)
