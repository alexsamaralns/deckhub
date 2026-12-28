package linux

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/alexsamaralns/deckhub/internal/applications"
)

type Catalog struct{}

var _ applications.Catalog = (*Catalog)(nil)

func NewCatalog() *Catalog {
	return &Catalog{}
}

func (c *Catalog) List(ctx context.Context) ([]applications.Application, error) {
	directories, err := applicationDirectories()
	if err != nil {
		return nil, err
	}

	result := make([]applications.Application, 0)
	seen := make(map[string]struct{})
	locale := currentLocale()

	for _, directory := range directories {
		err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, walkErr error) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if walkErr != nil {
				if !errors.Is(walkErr, fs.ErrNotExist) {
					log.Printf("Failed to access application entry: %v", walkErr)
				}
				return nil
			}
			if entry.IsDir() || filepath.Ext(path) != ".desktop" {
				return nil
			}
			relativePath, err := filepath.Rel(directory, path)
			if err != nil {
				return nil
			}
			id := strings.ReplaceAll(relativePath, string(filepath.Separator), "-")
			if _, exists := seen[id]; exists {
				return nil
			}
			seen[id] = struct{}{}

			info, err := os.Stat(path)
			if err != nil || !info.Mode().IsRegular() {
				return nil
			}
			values, err := readDesktopEntry(path)
			if err != nil {
				log.Printf("Failed to read desktop entry: %s: %v", path, err)
				return nil
			}
			if !isVisibleDesktopEntry(values) {
				return nil
			}

			name := localizedDesktopString(values, "Name", locale)
			if strings.TrimSpace(name) == "" {
				return nil
			}
			result = append(result, applications.Application{
				ID:            id,
				Name:          name,
				Description:   localizedDesktopString(values, "Comment", locale),
				Categories:    desktopList(values["Categories"]),
				IconReference: localizedDesktopString(values, "Icon", locale),
			})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	sort.Slice(result, func(i, j int) bool {
		left := strings.ToLower(result[i].Name)
		right := strings.ToLower(result[j].Name)
		if left == right {
			return result[i].ID < result[j].ID
		}
		return left < right
	})

	return result, nil
}
