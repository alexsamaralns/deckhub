package linux

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type iconThemeDirectory struct {
	Size      int
	Scale     int
	MinSize   int
	MaxSize   int
	Threshold int
	Type      string
}

type iconTheme struct {
	Directories []string
	Inherits    []string
	Metadata    map[string]iconThemeDirectory
}

func readIconTheme(path string) (iconTheme, error) {
	file, err := os.Open(path)
	if err != nil {
		return iconTheme{}, err
	}
	defer file.Close()
	theme := iconTheme{
		Metadata: make(map[string]iconThemeDirectory),
	}
	var scaledDirectories []string
	var section string
	var foundSection bool
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			if section == "Icon Theme" {
				foundSection = true
			}
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found || section == "" {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if section == "Icon Theme" {
			switch key {
			case "Directories":
				theme.Directories = splitIconThemeList(value)
			case "ScaledDirectories":
				scaledDirectories = splitIconThemeList(value)
			case "Inherits":
				theme.Inherits = splitIconThemeList(value)
			}
			continue
		}
		metadata, exists := theme.Metadata[section]
		if !exists {
			metadata = iconThemeDirectory{
				Scale:     1,
				Threshold: 2,
				Type:      "Threshold",
			}
		}
		updateIconDirectoryMetadata(&metadata, key, value)
		theme.Metadata[section] = metadata
	}
	if err := scanner.Err(); err != nil {
		return iconTheme{}, err
	}
	if !foundSection {
		return iconTheme{}, fmt.Errorf("missing Icon Theme section in %s", path)
	}
	theme.Directories = append(theme.Directories, scaledDirectories...)
	return theme, nil
}

func updateIconDirectoryMetadata(metadata *iconThemeDirectory, key, value string) {
	if key == "Type" {
		switch value {
		case "Fixed", "Scalable", "Threshold":
			metadata.Type = value
		}
		return
	}
	number, err := strconv.Atoi(value)
	if err != nil || number < 0 || number > 8192 {
		return
	}
	switch key {
	case "Size":
		metadata.Size = number
	case "Scale":
		if number > 0 {
			metadata.Scale = number
		}
	case "MinSize":
		metadata.MinSize = number
	case "MaxSize":
		metadata.MaxSize = number
	case "Threshold":
		metadata.Threshold = number
	}
}

func splitIconThemeList(value string) []string {
	result := make([]string, 0)
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}
