package repositories

import (
	"context"

	"errors"

	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"gorm.io/gorm"
)

type SlackAgentRepository struct {
	AbstractRepository[models.SlackAgent]
}

func NewSlackAgentRepository(
	client *runtime_db.DatabaseClient,
) *SlackAgentRepository {
	return &SlackAgentRepository{
		AbstractRepository: *NewAbstractRepository[models.SlackAgent](client),
	}
}

func (r *SlackAgentRepository) GetByCollectionAddressAndCollectionTokenId(
	ctx context.Context,
	collectionAddress string,
	collectionTokenId uint64,
) (*models.SlackAgent, error) {
	var entity models.SlackAgent
	err := r.client.GetDB(ctx).
		Where("collection_address = ? AND collection_token_id = ?", collectionAddress, collectionTokenId).
		First(&entity).
		Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &entity, nil
}

func (r *SlackAgentRepository) UpdateOwnerWallet(
	ctx context.Context,
	collectionAddress string,
	collectionTokenId uint64,
	ownerWallet string,
) error {
	result := r.client.GetDB(ctx).
		Model(&models.SlackAgent{}).
		Where("collection_address = ? AND collection_token_id = ?", collectionAddress, collectionTokenId).
		Update("owner_wallet", ownerWallet)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf(
			"error while updating owner wallet, no rows updated for collection_address %s and collection_token_id %d",
			collectionAddress,
			collectionTokenId,
		)
	}

	return nil
}

func (r *SlackAgentRepository) UpdateIconImageCid(
	ctx context.Context,
	collectionAddress string,
	collectionTokenId uint64,
	iconImageCid *string,
) error {
	result := r.client.GetDB(ctx).
		Model(&models.SlackAgent{}).
		Where("collection_address = ? AND collection_token_id = ?", collectionAddress, collectionTokenId).
		Update("icon_image_cid", iconImageCid)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf(
			"error while updating icon image cid, no rows updated for collection_address %s and collection_token_id %d",
			collectionAddress,
			collectionTokenId,
		)
	}

	return nil
}
