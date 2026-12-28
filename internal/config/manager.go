package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func Load(path string) (Config, error) {
	settings, err := read(path)

	if err == nil {
		return settings, nil
	}

	switch {
	case errors.Is(err, os.ErrNotExist):
		return restoreDefaults(path)

	case errors.Is(err, errInvalidConfig):
		if err := backupInvalidConfig(path); err != nil {
			return Config{}, err
		}

		return restoreDefaults(path)

	default:
		return Config{}, err
	}
}

func restoreDefaults(path string) (Config, error) {
	settings := DefaultConfig()

	if err := Save(path, settings); err != nil {
		return Config{}, fmt.Errorf(
			"failed to restore default configuration: %w",
			err,
		)
	}

	return settings, nil
}

func backupInvalidConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf(
			"failed to read invalid configuration: %w",
			err,
		)
	}

	backupFile, err := os.CreateTemp(
		filepath.Dir(path),
		filepath.Base(path)+".invalid-*",
	)
	if err != nil {
		return fmt.Errorf(
			"failed to create configuration backup: %w",
			err,
		)
	}

	completed := false

	defer func() {
		backupFile.Close()

		if !completed {
			os.Remove(backupFile.Name())
		}
	}()

	if _, err := backupFile.Write(data); err != nil {
		return fmt.Errorf(
			"failed to write configuration backup: %w",
			err,
		)
	}

	if err := backupFile.Sync(); err != nil {
		return fmt.Errorf(
			"failed to synchronize configuration backup: %w",
			err,
		)
	}

	if err := backupFile.Close(); err != nil {
		return fmt.Errorf(
			"failed to close configuration backup: %w",
			err,
		)
	}

	completed = true

	return nil
}
