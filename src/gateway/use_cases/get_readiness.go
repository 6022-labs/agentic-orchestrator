package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
)

type GetReadinessInterface interface {
	Get(ctx context.Context) (*responses.GetReadinessResponse, error)
}

// GetReadiness tells whether requests can be served, which needs the runtime the gateway forwards to.
type GetReadiness struct {
	runtimeReadinessClient interfaces.RuntimeReadinessClientInterface
}

func NewGetReadiness(runtimeReadinessClient interfaces.RuntimeReadinessClientInterface) *GetReadiness {
	return &GetReadiness{runtimeReadinessClient: runtimeReadinessClient}
}

func (uc *GetReadiness) Get(ctx context.Context) (*responses.GetReadinessResponse, error) {
	if err := uc.runtimeReadinessClient.Check(ctx); err != nil {
		return nil, err
	}
	return &responses.GetReadinessResponse{Status: "ready"}, nil
}
