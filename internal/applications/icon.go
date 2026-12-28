package applications

import "context"

type IconResolver interface {
	Resolve(ctx context.Context, reference string) (string, error)
}
