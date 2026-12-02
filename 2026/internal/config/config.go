package config

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/goccy/go-yaml"
)

//go:embed example.yaml
var DocumentedYamlConfig []byte

var (
	Me                = "aoc-2026"
	Version           = "version unknown - please use makefile to build"
	SourceUrl         = "unknown"
	DefaultConfigName = Me + ".yaml"
	ConfigSearchPaths = []string{".", "./etc", "$HOME/etc", "/etc"}
	EnvConfigKey      = "AOC_CONFIG"
	ErrNoConfigFound  = errors.New("no configuration found")
)

type Config struct {
	DataDir string    `yaml:"data_dir"`
	Log     LogConfig `yaml:"log"`
}

// Validator is implemented by configuration types that can validate themselves
// after YAML has been unmarshaled.
type Validator interface {
	Validate() error
}

func DefaultConfig() *Config {
	return &Config{
		DataDir: "./input_data",
		Log:     DefaultLogConfig(),
	}
}

func ResolveConfig(optFile string) (*Config, error) {
	return merge[Config](
		optFile,
		DefaultConfig(),
	)
}

// call internally by `loader.Merge()` since it exists on the type
func (c *Config) Validate() error {
	d, err := os.Stat(filepath.Clean(c.DataDir))
	if err != nil || !d.IsDir() {
		return fmt.Errorf("configured data dir(%s) is not a directory", c.DataDir)
	}
	return nil
}

func merge[T any](cArg string, defaultCfg *T) (*T, error) {
	configFileArg, err := resolveConfigFile(cArg)
	if err != nil {
		if errors.Is(ErrNoConfigFound, err) {
			return defaultCfg, err
		}
		return nil, err
	}
	data, err := os.ReadFile(configFileArg)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", configFileArg, err)
	}

	if err := yaml.Unmarshal(data, defaultCfg); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", configFileArg, err)
	}

	if validator, ok := any(defaultCfg).(Validator); ok {
		if err := validator.Validate(); err != nil {
			return nil, fmt.Errorf("validate config %q: %w", configFileArg, err)
		}
	}
	return defaultCfg, nil
}

func resolveConfigFile(cArg string) (string, error) {
	// for file
	if cArg != "" {
		return cArg, nil
	}
	// from ENV override
	if EnvConfigKey != "" {
		if oc := os.Getenv(EnvConfigKey); oc != "" {
			return oc, nil
		}
	}
	// search paths
	for _, tPath := range ConfigSearchPaths {
		ft := filepath.Join(expandPath(tPath), DefaultConfigName)
		if fileExists(ft) {
			return ft, nil
		} else {
			continue
		}
	}
	return "", ErrNoConfigFound
}

func fileExists(path string) bool {
	e, err := os.Stat(path)
	if err != nil {
		// Check if the error indicates that the file does not exist
		return errors.Is(err, os.ErrNotExist) == false
	}
	return !e.IsDir() // True if it's not a directory
}

func expandPath(path string) string {
	if strings.HasPrefix(path, "$HOME") {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			fmt.Printf("WARN: Failed to resolve home directory, defaulting to \"/\": %s\n", err)
			homeDir = "/"
		}
		return filepath.Join(homeDir, strings.TrimPrefix(path, "$HOME"))
	}
	return path
}
