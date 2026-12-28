package linux

import (
	"os"
	"path/filepath"
	"strings"
)

const maxIconFileSize = 5 * 1024 * 1024

var supportedIconExtensions = []string{".png", ".svg"}

func isSupportedIconExtension(extension string) bool {
	for _, supported := range supportedIconExtensions {
		if strings.EqualFold(extension, supported) {
			return true
		}
	}
	return false
}

func iconFileNames(reference string) []string {
	if reference == "" || reference == "." || reference == ".." ||
		strings.ContainsAny(reference, "/\\\x00") {
		return nil
	}
	if isSupportedIconExtension(filepath.Ext(reference)) {
		return []string{reference}
	}
	names := make([]string, 0, len(supportedIconExtensions))
	for _, extension := range supportedIconExtensions {
		names = append(names, reference+extension)
	}
	return names
}

func isValidIconFile(path string) bool {
	if !isSupportedIconExtension(filepath.Ext(path)) {
		return false
	}
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode().IsRegular() &&
		info.Size() > 0 &&
		info.Size() <= maxIconFileSize
}
