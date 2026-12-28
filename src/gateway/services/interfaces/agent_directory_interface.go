package interfaces

import (
	"context"

	"github.com/google/uuid"
)

type ListRegistryAgentsRequest struct {
	Page            *uint
	ElementsPerPage *uint
	SortBy          *string
	SortDirection   *string
	// IsMinted filters on mint state: true = minted only, false = proposals only, nil = all.
	IsMinted *bool
}

type DirectoryAgent struct {
	ID uuid.UUID

	Name       string
	Owner      *string
	Creator    string
	Images     map[string]string
	CloneOf    *uint64
	Attributes map[string]string
	EnsDomain  string
	Addresses  map[string]string

	ProposalId        *uint64
	CollectionTokenId *uint64
	CollectionAddress string
}

type DirectoryAgentPage struct {
	Page            uint
	ElementsPerPage uint
	TotalElements   uint
	Agents          []*DirectoryAgent
}

type DirectoryAgentCollection struct {
	Address string
	Name    string
	Symbol  string
}

type AgentDirectoryInterface interface {
	ListAgents(ctx context.Context, request *ListRegistryAgentsRequest) (*DirectoryAgentPage, error)
	GetAgent(
		ctx context.Context,
		agentCollectionAddress string,
		agentCollectionTokenId uint64,
	) (*DirectoryAgent, error)
	ListAgentCollections(ctx context.Context) ([]*DirectoryAgentCollection, error)
}
