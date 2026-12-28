package linux

import (
	"context"
	"io/fs"
	"path/filepath"

	"github.com/alexsamaralns/deckhub/internal/applications"
)

type IconResolver struct {
	directories []string
}

var _ applications.IconResolver = (*IconResolver)(nil)

func NewIconResolver(ctx context.Context) (*IconResolver, error) {
	directories, err := iconDirectories()
	if err != nil {
		return nil, err
	}
	activeTheme := currentIconTheme(ctx)
	themes, err := iconThemeOrder(ctx, directories, activeTheme)
	if err != nil {
		return nil, err
	}
	searchDirectories := make([]string, 0)
	for _, name := range themes {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		theme, found := findIconTheme(directories, name)
		if !found {
			continue
		}
		for _, directory := range prioritizedIconDirectories(theme, preferredIconSize) {
			if !filepath.IsLocal(directory) || filepath.Clean(directory) == "." {
				continue
			}
			for _, base := range directories {
				searchDirectories = append(searchDirectories, filepath.Join(base, name, directory))
			}
		}
	}
	searchDirectories = append(searchDirectories, directories...)
	return &IconResolver{directories: searchDirectories}, nil
}

func (resolver *IconResolver) Resolve(ctx context.Context, reference string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if filepath.IsAbs(reference) {
		if isValidIconFile(reference) {
			return filepath.Clean(reference), nil
		}
		return "", fs.ErrNotExist
	}
	names := iconFileNames(reference)
	if len(names) == 0 {
		return "", fs.ErrNotExist
	}
	for _, directory := range resolver.directories {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		for _, name := range names {
			path := filepath.Join(directory, name)
			if isValidIconFile(path) {
				return path, nil
			}
		}
	}
	return "", fs.ErrNotExist
}
