package repositories

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models/enums"
	"github.com/google/uuid"
)

type AgentSearchParams struct {
	// IsMinted filters on mint state: true = minted only, false = proposals only, nil = all.
	IsMinted *bool
}

type AgentSearchParamsWithPagination struct {
	AgentSearchParams
	Page            *uint
	ElementsPerPage *uint
	SortBy          *string
	SortDirection   *string
}

type AgentRepositoryInterface interface {
	RepositoryInterface[models.Agent]
	Search(ctx context.Context, params AgentSearchParamsWithPagination) ([]*models.Agent, error)
	SearchCount(ctx context.Context, params AgentSearchParams) (uint, error)
	Remove(ctx context.Context, agent *models.Agent) error
	GetById(ctx context.Context, id uuid.UUID) (*models.Agent, error)
	GetMintedByEnsDomain(ctx context.Context, ensDomain string) (*models.Agent, error)
	GetByCollectionAddressAndCollectionTokenId(ctx context.Context,
		collectionAddress string,
		collectionTokenId uint64,
	) (*models.Agent, error)
	GetNotYetMintedByCollectionAddressAndProposalId(
		ctx context.Context,
		collectionAddress string,
		proposalId uint64,
	) (*models.Agent, error)
	// GetNotYetMintedByCollectionAddressNameAndAddresses returns the collection's proposal with that name
	// holding one of the typed addresses, or nil.
	GetNotYetMintedByCollectionAddressNameAndAddresses(
		ctx context.Context,
		collectionAddress string,
		name string,
		addresses map[enums.AddressType]string,
	) (*models.Agent, error)
}
