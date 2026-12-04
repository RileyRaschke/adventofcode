package cmd

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"os"
)

type TaskFunc func(*bytes.Reader) error

func runTask(task TaskFunc, taskName string, inFile string) error {
	inputHandle, err := resolveInputHandle(taskName, inFile)
	if err != nil {
		slog.Warn("No part 1 input file")
		return err
	}
	// close input IF it is a file
	defer func() {
		if x, okay := inputHandle.(*os.File); okay {
			x.Close()
		}
	}()
	if inputHandle != nil {
		data, err := io.ReadAll(inputHandle)
		if err != nil {
			return err
		}
		reader := bytes.NewReader(data)
		err = task(reader)
		if err != nil {
			return err
		}
	} else {
		fmt.Fprintf(os.Stderr, "No input data provided or found!")
	}
	return err
}
