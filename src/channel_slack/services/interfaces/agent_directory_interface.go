package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
)

type AgentDirectoryInterface interface {
	GetAgent(ctx context.Context, collectionAddress string, collectionTokenId uint64) (*models.SlackAgent, error)
}
