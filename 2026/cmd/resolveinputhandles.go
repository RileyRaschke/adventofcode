package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func resolveInputHandle(defaultFile, f string) (io.Reader, error) {
	var fPath string
	if f == "-" {
		return os.Stdin, nil
	}

	if f == "" {
		fPath = filepath.Join(
			filepath.Clean(conf.DataDir),
			defaultFile,
		)
	} else {
		fPath = filepath.Clean(f)
	}
	fh, err := os.OpenFile(fPath, os.O_RDONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %s - %s", fPath, err)
	}
	return fh, nil
}
