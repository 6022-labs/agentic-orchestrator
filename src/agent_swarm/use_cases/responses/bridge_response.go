package responses

import (
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/google/uuid"
)

type BridgeResponse struct {
	ID        uuid.UUID        `json:"id"`
	Kind      enums.BridgeKind `json:"kind"`
	CreatedAt time.Time        `json:"createdAt"`
	UpdatedAt time.Time        `json:"updatedAt"`
}

func BridgeResponseFromModel(bridge *models.Bridge) *BridgeResponse {
	if bridge == nil {
		return nil
	}
	return &BridgeResponse{
		ID:        bridge.ID,
		Kind:      bridge.Kind,
		CreatedAt: bridge.CreatedAt,
		UpdatedAt: bridge.UpdatedAt,
	}
}
