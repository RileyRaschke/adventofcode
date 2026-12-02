package config

import (
	"io"
	"log/slog"
	"os"
)

type LogConfig struct {
	Filename      string `yaml:"filename"`
	Level         string `yaml:"level"` // `log/slog` default levels (debug, info, warn, error)
	IncludeSource bool   `yaml:"include_source"`
	JsonFormat    bool   `yaml:"json"`
}

var (
	GlobalLevel slog.Level = slog.LevelInfo
)

func DefaultLogConfig() LogConfig {
	return LogConfig{
		Level: GlobalLevel.String(),
	}
}

func InitLogger(cfg LogConfig) (func() error, error) {
	var logFileH *os.File
	if err := GlobalLevel.UnmarshalText([]byte(cfg.Level)); err != nil {
		GlobalLevel = slog.LevelInfo
	}
	// choose output
	var err error
	var w io.Writer = os.Stdout
	if cfg.Filename != "" {
		logFileH, err = os.OpenFile(cfg.Filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, err
		}
		w = logFileH
	}
	// default textHandler format
	var handler slog.Handler = slog.NewTextHandler(w, &slog.HandlerOptions{
		Level:     GlobalLevel,
		AddSource: cfg.IncludeSource, // optional: include source file/line
	})
	// optionally json format
	if cfg.JsonFormat {
		handler = slog.NewJSONHandler(w, &slog.HandlerOptions{
			Level:     GlobalLevel,
			AddSource: cfg.IncludeSource, // optional: include source file/line
		})
	}
	slog.SetDefault(slog.New(handler))
	return logFileH.Close, nil
}
