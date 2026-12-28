package server

import (
	"bytes"
	"encoding/xml"
	"errors"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxIconResponseSize = 5 * 1024 * 1024
	maxIconDimension    = 4096
)

var errInvalidIconImage = errors.New("invalid icon image")

func readIconImage(path string) ([]byte, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, "", err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxIconResponseSize {
		return nil, "", errInvalidIconImage
	}
	data, err := io.ReadAll(io.LimitReader(file, maxIconResponseSize+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) == 0 || len(data) > maxIconResponseSize {
		return nil, "", errInvalidIconImage
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		if !isValidPNG(data) {
			return nil, "", errInvalidIconImage
		}
		return data, "image/png", nil
	case ".svg":
		if !isValidSVG(data) {
			return nil, "", errInvalidIconImage
		}
		return data, "image/svg+xml", nil
	default:
		return nil, "", errInvalidIconImage
	}
}

func isValidPNG(data []byte) bool {
	config, err := png.DecodeConfig(bytes.NewReader(data))
	return err == nil &&
		config.Width > 0 &&
		config.Height > 0 &&
		config.Width <= maxIconDimension &&
		config.Height <= maxIconDimension
}

func isValidSVG(data []byte) bool {
	var document struct {
		XMLName xml.Name
	}
	if err := xml.Unmarshal(data, &document); err != nil {
		return false
	}
	return document.XMLName.Local == "svg" &&
		document.XMLName.Space == "http://www.w3.org/2000/svg"
}
