package repositories

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
)

type AbstractRepository[T any] struct {
	client *runtime_db.DatabaseClient
}

func NewAbstractRepository[T any](client *runtime_db.DatabaseClient) *AbstractRepository[T] {
	return &AbstractRepository[T]{client: client}
}

func (r *AbstractRepository[T]) Save(ctx context.Context, entity *T) (*T, error) {
	if err := r.client.GetDB(ctx).Save(entity).Error; err != nil {
		return nil, err
	}
	return entity, nil
}
