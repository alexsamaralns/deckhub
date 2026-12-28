package platform

import (
	"github.com/alexsamaralns/deckhub/internal/applications"
	"github.com/alexsamaralns/deckhub/internal/platform/linux"
)

func NewCatalog() applications.Catalog {
	return linux.NewCatalog()
}
