package linux

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func readDesktopEntry(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open desktop entry: %w", err)
	}
	defer file.Close()

	values := make(map[string]string)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	found := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			if found {
				break
			}
			found = line == "[Desktop Entry]"
			continue
		}
		if !found {
			continue
		}
		key, value, exists := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !exists || key == "" {
			continue
		}
		values[key] = strings.TrimSpace(value)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read desktop entry: %w", err)
	}
	if !found {
		return nil, fmt.Errorf("desktop entry group not found")
	}
	return values, nil
}
