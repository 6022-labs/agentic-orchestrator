package models

import (
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Bridge is a chat platform connected to the broker; its Kind selects the strategy that delivers completions.
type Bridge struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey;not null" json:"id"`

	Kind enums.BridgeKind `gorm:"type:text;not null;index:idx_bridges_kind" json:"kind"`

	CreatedAt time.Time `gorm:"type:timestamptz;not null" json:"createdAt"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null" json:"updatedAt"`
}

func (entity *Bridge) BeforeCreate(tx *gorm.DB) (err error) {
	if entity.ID == uuid.Nil {
		entity.ID = uuid.New()
	}
	if entity.CreatedAt.IsZero() {
		entity.CreatedAt = time.Now()
	}
	return
}

func (entity *Bridge) BeforeSave(tx *gorm.DB) (err error) {
	entity.UpdatedAt = time.Now()
	return
}
