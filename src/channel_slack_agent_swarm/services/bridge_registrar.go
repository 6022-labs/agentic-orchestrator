package services

import (
	"context"
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/settings"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/mappers"
	"go.uber.org/zap"
)

// BridgeRegistrar upserts the configured Slack bridge id, so conversations can reference it.
type BridgeRegistrar struct {
	logger         *zap.Logger
	registerBridge use_cases.RegisterBridgeInterface
	slackSettings  *settings.SlackSettings
	mapper         mappers.BridgeMapper
}

func NewBridgeRegistrar(
	logger *zap.Logger,
	registerBridge use_cases.RegisterBridgeInterface,
	slackSettings *settings.SlackSettings,
) *BridgeRegistrar {
	return &BridgeRegistrar{
		logger:         logger,
		registerBridge: registerBridge,
		slackSettings:  slackSettings,
	}
}

func (r *BridgeRegistrar) Run(ctx context.Context) error {
	bridge, err := r.registerBridge.Register(ctx, r.mapper.ToRegisterBridgeRequest(r.slackSettings))
	if err != nil {
		return fmt.Errorf("failed to register the slack bridge: %w", err)
	}

	r.logger.Info("Slack bridge registered", zap.String("bridgeId", bridge.ID.String()))
	return nil
}
