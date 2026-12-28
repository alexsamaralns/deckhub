package linux

import (
	"os"
	"path/filepath"
)

func iconDirectories() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	appDirectories, err := applicationDirectories()
	if err != nil {
		return nil, err
	}
	directories := []string{filepath.Join(home, ".icons")}
	for _, directory := range appDirectories {
		directories = append(directories, filepath.Join(filepath.Dir(directory), "icons"))
	}
	directories = append(directories, "/usr/share/pixmaps")
	result := make([]string, 0, len(directories))
	seen := make(map[string]struct{})
	for _, directory := range directories {
		directory = filepath.Clean(directory)
		if _, exists := seen[directory]; exists {
			continue
		}
		seen[directory] = struct{}{}
		result = append(result, directory)
	}
	return result, nil
}
