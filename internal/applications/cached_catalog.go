package applications

import (
	"context"
	"slices"
	"sync"
	"time"
)

type CachedCatalog struct {
	source    Catalog
	ttl       time.Duration
	mu        sync.Mutex
	items     []Application
	expiresAt time.Time
}

var _ Catalog = (*CachedCatalog)(nil)

func NewCachedCatalog(source Catalog, ttl time.Duration) *CachedCatalog {
	return &CachedCatalog{
		source: source,
		ttl:    ttl,
	}
}

func (catalog *CachedCatalog) List(ctx context.Context) ([]Application, error) {
	catalog.mu.Lock()
	defer catalog.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if time.Now().Before(catalog.expiresAt) {
		return cloneApplicationList(catalog.items), nil
	}
	items, err := catalog.source.List(ctx)
	if err != nil {
		return nil, err
	}
	catalog.items = cloneApplicationList(items)
	catalog.expiresAt = time.Now().Add(catalog.ttl)
	return cloneApplicationList(catalog.items), nil
}

func cloneApplicationList(items []Application) []Application {
	result := make([]Application, len(items))
	copy(result, items)
	for index := range result {
		result[index].Categories = slices.Clone(items[index].Categories)
	}
	return result
}
