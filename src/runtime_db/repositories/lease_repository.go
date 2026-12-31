package repositories

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/runtime_common/models"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
)

type LeaseRepository struct {
	client *runtime_db.DatabaseClient
}

func NewLeaseRepository(client *runtime_db.DatabaseClient) *LeaseRepository {
	return &LeaseRepository{client: client}
}

func (r *LeaseRepository) Claim(
	ctx context.Context,
	name string,
	holderId string,
	duration time.Duration,
) (bool, error) {
	result := r.client.GetDB(ctx).Exec(
		`INSERT INTO leases (name, holder_id, expires_at)
		VALUES (?, ?, NOW() + make_interval(secs => ?))
		ON CONFLICT (name) DO UPDATE
		SET holder_id = EXCLUDED.holder_id, expires_at = EXCLUDED.expires_at
		WHERE leases.holder_id = EXCLUDED.holder_id OR leases.expires_at < NOW()`,
		name, holderId, duration.Seconds(),
	)
	return result.RowsAffected == 1, result.Error
}

func (r *LeaseRepository) Release(ctx context.Context, name string, holderId string) error {
	return r.client.GetDB(ctx).
		Where("name = ? AND holder_id = ?", name, holderId).
		Delete(&models.Lease{}).
		Error
}
