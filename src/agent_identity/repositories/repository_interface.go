package repositories

import "context"

type RepositoryInterface[T any] interface {
	Save(ctx context.Context, entity *T) (*T, error)
}
