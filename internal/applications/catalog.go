package applications

import "context"

type Catalog interface {
	List(ctx context.Context) ([]Application, error)
}
