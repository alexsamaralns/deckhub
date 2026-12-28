package linux

import (
	"context"
	"path/filepath"
)

func findIconTheme(directories []string, name string) (iconTheme, bool) {
	if !isValidIconThemeName(name) {
		return iconTheme{}, false
	}
	for _, directory := range directories {
		path := filepath.Join(directory, name, "index.theme")
		theme, err := readIconTheme(path)
		if err == nil {
			return theme, true
		}
	}
	return iconTheme{}, false
}

func iconThemeOrder(ctx context.Context, directories []string, activeTheme string) ([]string, error) {
	order := make([]string, 0)
	visited := make(map[string]struct{})
	var visit func(string) error
	visit = func(name string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !isValidIconThemeName(name) || name == defaultIconTheme {
			return nil
		}
		if _, exists := visited[name]; exists {
			return nil
		}
		visited[name] = struct{}{}
		order = append(order, name)
		theme, found := findIconTheme(directories, name)
		if !found {
			return nil
		}
		for _, inherited := range theme.Inherits {
			if err := visit(inherited); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(activeTheme); err != nil {
		return nil, err
	}
	order = append(order, defaultIconTheme)
	return order, nil
}
