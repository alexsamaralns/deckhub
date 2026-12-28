package config

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	appDirectoryName = "deckhub"
	configFileName   = "config.json"
)

func GetConfigPath() (string, error) {
	userConfigDir, err := os.UserConfigDir()

	if err != nil {
		return "", fmt.Errorf(
			"failed to get user configuration directory: %w",
			err,
		)
	}

	return filepath.Join(
		userConfigDir,
		appDirectoryName,
		configFileName,
	), nil
}
