package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

var (
	errInvalidConfig      = errors.New("invalid configuration")
	errUnsupportedVersion = errors.New(
		"unsupported configuration version",
	)
)

func read(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf(
			"failed to read configuration file: %w",
			err,
		)
	}

	header := &struct {
		Version int `json:"version"`
	}{
		Version: CurrentVersion,
	}

	if err := json.Unmarshal(data, &header); err != nil {
		return Config{}, fmt.Errorf(
			"%w: %w",
			errInvalidConfig,
			err,
		)
	}

	if header == nil {
		return Config{}, fmt.Errorf(
			"%w: empty configuration object",
			errInvalidConfig,
		)
	}

	if header.Version != CurrentVersion {
		return Config{}, fmt.Errorf(
			"%w: %d",
			errUnsupportedVersion,
			header.Version,
		)
	}

	settings := DefaultConfig()

	if err := json.Unmarshal(data, &settings); err != nil {
		return Config{}, fmt.Errorf(
			"%w: %w",
			errInvalidConfig,
			err,
		)
	}

	if err := settings.Validate(); err != nil {
		return Config{}, fmt.Errorf(
			"%w: %w",
			errInvalidConfig,
			err,
		)
	}

	return settings, nil
}
