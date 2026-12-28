package repositories

import (
	"context"

	"errors"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AgentRepository struct {
	*AbstractRepository[models.Agent]
	client *runtime_db.DatabaseClient
}

func NewAgentRepository(client *runtime_db.DatabaseClient) *AgentRepository {
	abstractRepository := NewAbstractRepository[models.Agent](client)

	return &AgentRepository{
		client:             client,
		AbstractRepository: abstractRepository,
	}
}

func (r *AgentRepository) Remove(ctx context.Context, agent *models.Agent) error {
	tx := r.client.GetDB(ctx).Delete(agent)
	if tx.Error != nil {
		return tx.Error
	}

	return nil
}

func (r *AgentRepository) Search(
	ctx context.Context,
	params repositories.AgentSearchParamsWithPagination,
) ([]*models.Agent, error) {
	agents := []*models.Agent{}

	db := r.applySearchParams(
		r.client.GetDB(ctx).Model(&models.Agent{}),
		params.AgentSearchParams,
	)

	if params.ElementsPerPage != nil {
		offset := 0
		if params.Page != nil && *params.Page > 0 {
			offset = int((*params.Page - 1) * *params.ElementsPerPage)
		}
		db = db.Offset(offset).Limit(int(*params.ElementsPerPage))
	}

	sortDirection := "asc"
	if params.SortDirection != nil {
		sortDirection = *params.SortDirection
	}

	sortBy := "created_at"
	if params.SortBy != nil {
		sortBy = *params.SortBy
	}

	// id breaks ties so OFFSET pages neither repeat nor skip agents sharing the sort value.
	db = db.Order(sortBy + " " + sortDirection).Order("id asc")

	tx := db.Find(&agents)
	if tx.Error != nil {
		return nil, tx.Error
	}

	return agents, nil
}

func (r *AgentRepository) SearchCount(ctx context.Context, params repositories.AgentSearchParams) (uint, error) {
	var count int64

	db := r.applySearchParams(r.client.GetDB(ctx).Model(&models.Agent{}), params)

	tx := db.Count(&count)
	if tx.Error != nil {
		return 0, tx.Error
	}

	return uint(count), nil
}

// applySearchParams translates AgentSearchParams into query filters.
func (r *AgentRepository) applySearchParams(db *gorm.DB, params repositories.AgentSearchParams) *gorm.DB {
	if params.IsMinted != nil {
		if *params.IsMinted {
			db = db.Where("collection_token_id IS NOT NULL")
		} else {
			db = db.Where("collection_token_id IS NULL")
		}
	}
	return db
}

func (r *AgentRepository) GetById(ctx context.Context, id uuid.UUID) (*models.Agent, error) {
	entity := new(models.Agent)
	tx := r.client.GetDB(ctx).First(entity, id)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if tx.Error != nil {
		return nil, tx.Error
	}

	return entity, nil
}

func (r *AgentRepository) GetByCollectionAddressAndCollectionTokenId(ctx context.Context,
	collectionAddress string,
	collectionTokenId uint64,
) (*models.Agent, error) {
	agent := &models.Agent{}

	tx := r.client.GetDB(ctx).
		Where("collection_address = ? AND collection_token_id = ?", collectionAddress, collectionTokenId).
		First(agent)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if tx.Error != nil {
		return nil, tx.Error
	}

	return agent, nil
}

func (r *AgentRepository) GetMintedByEnsDomain(ctx context.Context, ensDomain string) (*models.Agent, error) {
	agent := &models.Agent{}

	tx := r.client.GetDB(ctx).
		Where("ens_domain = ? AND collection_token_id IS NOT NULL", ensDomain).
		First(agent)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if tx.Error != nil {
		return nil, tx.Error
	}

	return agent, nil
}

func (r *AgentRepository) GetNotYetMintedByCollectionAddressAndProposalId(ctx context.Context,
	collectionAddress string,
	proposalId uint64,
) (*models.Agent, error) {
	agent := &models.Agent{}

	tx := r.client.GetDB(ctx).Where(
		"collection_token_id IS NULL AND collection_address = ? AND proposal_id = ?",
		collectionAddress,
		proposalId,
	).First(agent)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if tx.Error != nil {
		return nil, tx.Error
	}

	return agent, nil
}

func (r *AgentRepository) GetNotYetMintedByCollectionAddressNameAndAddresses(
	ctx context.Context,
	collectionAddress string,
	name string,
	addresses map[enums.AddressType]string,
) (*models.Agent, error) {
	if len(addresses) == 0 {
		return nil, nil
	}

	pairs := make([][]any, 0, len(addresses))
	for addressType, address := range addresses {
		pairs = append(pairs, []any{addressType, address})
	}

	db := r.client.GetDB(ctx)
	holders := db.Model(&models.AgentAddress{}).Select("agent_id").Where("(type, address) IN ?", pairs)

	agent := &models.Agent{}
	tx := db.Where(
		"collection_token_id IS NULL AND collection_address = ? AND name = ? AND id IN (?)",
		collectionAddress,
		name,
		holders,
	).First(agent)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if tx.Error != nil {
		return nil, tx.Error
	}

	return agent, nil
}
