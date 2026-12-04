package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rileyraschke/adventofcode/2026/internal/config"
	"github.com/urfave/cli/v3"
)

var (
	exitCode     int = 0
	signals      chan os.Signal
	logCloseFunc func() error
	mainCmd      = &cli.Command{
		Name:    config.Me,
		Version: config.Version,
		Flags: []cli.Flag{
			configFlag,
		},
		Usage:  "do advent of code things for 2026",
		Before: prepareEnvFunc,
		Commands: []*cli.Command{
			day01Cmd(),
			day02Cmd(),
			day03Cmd(),
			configCmd(),
			versionCmd(),
		},
	}
)

func init() {
	signals = make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
}

func Handler() {
	timer := time.Now()
	done := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		err := mainCmd.Run(ctx, os.Args)
		if err != nil {
			slog.Error("exiting with error status", "err", err)
			fmt.Fprintln(os.Stderr, err)
			exitCode = 1
		}
		close(done)
	}()

	// block until interrupted or finished
	select {
	case <-done:
		// command finished on it's own, exit with it's status
	case i := <-signals:
		// interrupt signal, cancel command context
		cancel()
		fmt.Fprintf(os.Stderr, "%s - received signal: %v; ran for: %s\n",
			time.Now().Format(time.RFC3339), i, time.Since(timer))
		// allow 3 seconds for command to handle context cancel, or exit with error status
		select {
		case <-done:
			// done done
		case <-time.After(time.Second * 3):
			// exit timed out...
			exitCode = 1
		}
	}
	if logCloseFunc != nil {
		if err := logCloseFunc(); err != nil {
			fmt.Fprintf(os.Stderr, "error closing log file: %s\n", err)
		}
	}
	if exitCode == 0 {
		fmt.Printf("finished in %s\n", time.Since(timer))
	}
	os.Exit(exitCode)
}
