package services

import (
	"context"
	"fmt"

	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/repositories"
	external_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/settings"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"go.uber.org/zap"
)

const USER_SYNC_CACHE_KEY_TEMPLATE = "slack_user_sync:%s"

const slackUserCacheName = "slack_user"

type SlackUserSynchronizerCached struct {
	channelMetrics metrics_interfaces.ChannelMetricsInterface

	logger                *zap.Logger
	cacheSettings         *settings.CacheSettings
	cacheStorage          runtime_common_interfaces.CacheStorageInterface
	slackUserRepository   repositories.SlackUserRepositoryInterface
	slackUserSynchronizer external_interfaces.SlackUserSynchronizerInterface
}

func NewSlackUserSynchronizerCached(
	channelMetrics metrics_interfaces.ChannelMetricsInterface,
	logger *zap.Logger,
	cacheSettings *settings.CacheSettings,
	cacheStorage runtime_common_interfaces.CacheStorageInterface,
	slackUserRepository repositories.SlackUserRepositoryInterface,
	slackUserSynchronizer external_interfaces.SlackUserSynchronizerInterface,
) *SlackUserSynchronizerCached {
	return &SlackUserSynchronizerCached{
		channelMetrics: channelMetrics,

		logger:                logger,
		cacheStorage:          cacheStorage,
		cacheSettings:         cacheSettings,
		slackUserRepository:   slackUserRepository,
		slackUserSynchronizer: slackUserSynchronizer,
	}
}

func (s *SlackUserSynchronizerCached) Sync(ctx context.Context, id string) (*models.SlackUser, error) {
	inDatabaseUser, err := s.slackUserRepository.GetById(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("error getting user %s from database: %w", id, err)
	}

	userSyncKey := fmt.Sprintf(USER_SYNC_CACHE_KEY_TEMPLATE, id)
	cachedSync, err := s.cacheStorage.Read(ctx, userSyncKey)
	if err != nil {
		return nil, fmt.Errorf("error reading cache for user %s: %w", id, err)
	}

	s.channelMetrics.RecordCacheResult(ctx, slackUserCacheName,
		cachedSync != nil && inDatabaseUser != nil)

	if cachedSync == nil || inDatabaseUser == nil {
		s.logger.Debug("User sync not found in cache, syncing from Slack", zap.String("id", id))

		inDatabaseUser, err = s.slackUserSynchronizer.Sync(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("error syncing user %s: %w", id, err)
		}

		s.cacheStorage.Store(ctx, userSyncKey, "true", &s.cacheSettings.SlackUserSynchronizerTTLMinutes)
	}

	return inDatabaseUser, nil
}
