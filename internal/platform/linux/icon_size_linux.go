package linux

import "sort"

const preferredIconSize = 128

func iconSizeDistance(metadata iconThemeDirectory, targetSize int) int {
	if metadata.Size <= 0 {
		return 1 << 30
	}
	scale := max(1, metadata.Scale)
	minimum := metadata.Size
	maximum := metadata.Size
	switch metadata.Type {
	case "Scalable":
		if metadata.MinSize > 0 {
			minimum = metadata.MinSize
		}
		if metadata.MaxSize > 0 {
			maximum = metadata.MaxSize
		}
	case "Threshold":
		minimum = max(0, metadata.Size-metadata.Threshold)
		maximum = metadata.Size + metadata.Threshold
	}
	if minimum > maximum {
		minimum = metadata.Size
		maximum = metadata.Size
	}
	minimum *= scale
	maximum *= scale
	if targetSize < minimum {
		return minimum - targetSize
	}
	if targetSize > maximum {
		return targetSize - maximum
	}
	return 0
}

func prioritizedIconDirectories(theme iconTheme, targetSize int) []string {
	directories := append([]string(nil), theme.Directories...)
	sort.SliceStable(directories, func(i, j int) bool {
		first := theme.Metadata[directories[i]]
		second := theme.Metadata[directories[j]]
		firstDistance := iconSizeDistance(first, targetSize)
		secondDistance := iconSizeDistance(second, targetSize)
		if firstDistance == secondDistance {
			return first.Size*max(1, first.Scale) > second.Size*max(1, second.Scale)
		}
		return firstDistance < secondDistance
	})
	return directories
}
