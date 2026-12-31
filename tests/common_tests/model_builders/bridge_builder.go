package model_builders

import (
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/google/uuid"
)

type BridgeBuilder struct {
	id        uuid.UUID
	kind      enums.BridgeKind
	createdAt time.Time
	updatedAt time.Time
}

func NewBridgeBuilder() *BridgeBuilder {
	return &BridgeBuilder{
		id:        uuid.New(),
		kind:      enums.BridgeKindSlack,
		createdAt: time.Now(),
		updatedAt: time.Now(),
	}
}

func (b *BridgeBuilder) WithID(id uuid.UUID) *BridgeBuilder {
	b.id = id
	return b
}

func (b *BridgeBuilder) WithKind(kind enums.BridgeKind) *BridgeBuilder {
	b.kind = kind
	return b
}

func (b *BridgeBuilder) Build() *models.Bridge {
	return &models.Bridge{
		ID:        b.id,
		Kind:      b.kind,
		CreatedAt: b.createdAt,
		UpdatedAt: b.updatedAt,
	}
}
