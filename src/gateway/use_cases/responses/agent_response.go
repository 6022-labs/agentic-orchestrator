package responses

import (
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/google/uuid"
)

type AgentResponse struct {
	ID uuid.UUID `json:"id"`

	Name       string            `json:"name"`
	Owner      *string           `json:"owner"`
	Creator    string            `json:"creator"`
	Images     map[string]string `json:"images"`
	CloneOf    *uint64           `json:"cloneOf"`
	Attributes map[string]string `json:"attributes"`
	EnsDomain  string            `json:"ensDomain"`
	Addresses  map[string]string `json:"addresses"`

	ProposalId        *uint64 `json:"proposalId"`
	CollectionTokenId *uint64 `json:"collectionTokenId"`
	CollectionAddress string  `json:"collectionAddress"`
}

func AgentResponseFromDirectory(source *interfaces.DirectoryAgent) *AgentResponse {
	if source == nil {
		return nil
	}
	return &AgentResponse{
		ID:                source.ID,
		Name:              source.Name,
		Owner:             source.Owner,
		Creator:           source.Creator,
		Images:            source.Images,
		CloneOf:           source.CloneOf,
		Attributes:        source.Attributes,
		EnsDomain:         source.EnsDomain,
		Addresses:         source.Addresses,
		ProposalId:        source.ProposalId,
		CollectionTokenId: source.CollectionTokenId,
		CollectionAddress: source.CollectionAddress,
	}
}
