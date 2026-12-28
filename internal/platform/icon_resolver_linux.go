package platform

import (
	"context"

	"github.com/alexsamaralns/deckhub/internal/applications"
	"github.com/alexsamaralns/deckhub/internal/platform/linux"
)

func NewIconResolver(ctx context.Context) (applications.IconResolver, error) {
	return linux.NewIconResolver(ctx)
}
