package linux

import (
	"fmt"
	"os"
	"path/filepath"
)

func applicationDirectories() ([]string, error) {
	dataHome := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(dataHome) {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to determine user home directory: %w", err)
		}
		dataHome = filepath.Join(home, ".local", "share")
	}

	dataDirs := os.Getenv("XDG_DATA_DIRS")
	if dataDirs == "" {
		dataDirs = "/usr/local/share:/usr/share"
	}

	roots := []string{dataHome}
	roots = append(roots, filepath.SplitList(dataDirs)...)
	roots = append(roots,
		filepath.Join(dataHome, "flatpak", "exports", "share"),
		"/var/lib/flatpak/exports/share",
		"/var/lib/snapd/desktop",
	)

	directories := make([]string, 0, len(roots))
	seen := make(map[string]struct{})

	for _, root := range roots {
		if !filepath.IsAbs(root) {
			continue
		}
		directory := filepath.Join(root, "applications")
		if _, exists := seen[directory]; exists {
			continue
		}
		seen[directory] = struct{}{}
		directories = append(directories, directory)
	}

	return directories, nil
}
