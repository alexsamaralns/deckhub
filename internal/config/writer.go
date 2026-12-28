package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func Save(path string, settings Config) error {
	if err := settings.Validate(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode configuration: %w", err)
	}

	data = append(data, '\n')

	directory := filepath.Dir(path)

	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf("failed to create configuration directory: %w", err)
	}

	tempFile, err := os.CreateTemp(directory, ".deckhub-config-*")
	if err != nil {
		return fmt.Errorf("failed to create temporary configuration file: %w", err)
	}

	tempPath := tempFile.Name()

	defer os.Remove(tempPath)
	defer tempFile.Close()

	if _, err := tempFile.Write(data); err != nil {
		return fmt.Errorf("failed to write configuration: %w", err)
	}

	if err := tempFile.Sync(); err != nil {
		return fmt.Errorf("failed to synchronize configuration: %w", err)
	}

	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("failed to close configuration file: %w", err)
	}

	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("failed to replace configuration file: %w", err)
	}

	return nil
}
