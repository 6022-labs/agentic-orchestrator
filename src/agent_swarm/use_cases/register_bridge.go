package use_cases

import (
	"context"

	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/responses"
)

type RegisterBridgeInterface interface {
	// Register upserts a bridge.
	Register(ctx context.Context, request *requests.RegisterBridgeRequest) (*responses.BridgeResponse, error)
}

type RegisterBridge struct {
	bridgeRepository repositories.BridgeRepositoryInterface
}

func NewRegisterBridge(bridgeRepository repositories.BridgeRepositoryInterface) *RegisterBridge {
	return &RegisterBridge{bridgeRepository: bridgeRepository}
}

func (uc *RegisterBridge) Register(
	ctx context.Context,
	request *requests.RegisterBridgeRequest,
) (*responses.BridgeResponse, error) {
	if err := request.Validate(); err != nil {
		return nil, err
	}

	if request.ID != nil {
		existing, err := uc.bridgeRepository.GetById(ctx, *request.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to load existing bridge: %w", err)
		}
		if existing != nil {
			if existing.Kind == request.Kind {
				return responses.BridgeResponseFromModel(existing), nil
			}
			existing.Kind = request.Kind
			saved, err := uc.bridgeRepository.Save(ctx, existing)
			if err != nil {
				return nil, fmt.Errorf("failed to update existing bridge: %w", err)
			}
			return responses.BridgeResponseFromModel(saved), nil
		}
	}

	bridge := &models.Bridge{Kind: request.Kind}
	if request.ID != nil {
		bridge.ID = *request.ID
	}

	saved, err := uc.bridgeRepository.Save(ctx, bridge)
	if err != nil {
		return nil, fmt.Errorf("failed to save bridge: %w", err)
	}

	return responses.BridgeResponseFromModel(saved), nil
}
