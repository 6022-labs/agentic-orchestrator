package services_test

import (
	"context"

	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/settings"
	broker_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/metrics_mocks/interfaces_mocks"
	runtime_common_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenReadingCachedX402PaymentChallengeTestingSuite struct {
	mockBrokerMetrics *broker_metrics_mocks.MockBrokerMetricsInterface
	sut               *services.X402PaymentChallengeCache

	cacheStorage *runtime_common_mocks.MockCacheStorageInterface
}

func WhenReadingCachedX402PaymentChallengeBeforeEach(t *testing.T) *WhenReadingCachedX402PaymentChallengeTestingSuite {
	mockController := gomock.NewController(t)

	mockBrokerMetrics := broker_metrics_mocks.NewMockBrokerMetricsInterface(mockController)
	cacheStorage := runtime_common_mocks.NewMockCacheStorageInterface(mockController)

	sut := services.NewX402PaymentChallengeCache(
		zap.NewNop(),
		mockBrokerMetrics,
		cacheStorage,
		&settings.X402PaymentSettings{
			ChallengeCacheTtlSeconds: 300,
		},
	)

	return &WhenReadingCachedX402PaymentChallengeTestingSuite{
		mockBrokerMetrics: mockBrokerMetrics,
		sut:               sut,
		cacheStorage:      cacheStorage,
	}
}

func TestWhenReadingCachedX402PaymentChallenge(t *testing.T) {
	t.Parallel()

	t.Run("Given a cached requirements document", func(t *testing.T) {
		t.Parallel()

		t.Run("Should decode it from the normalized domain key", func(t *testing.T) {
			t.Parallel()

			suite := WhenReadingCachedX402PaymentChallengeBeforeEach(t)
			suite.mockBrokerMetrics.EXPECT().RecordCacheResult(gomock.Any(), "x402_payment_challenge", true)
			suite.cacheStorage.EXPECT().
				Read(gomock.Any(), "x402-payment-challenges/agent.eth").
				Return(lo.ToPtr(`{"x402Version":2,"accepts":[{"scheme":"exact","network":"eip155:80002"}]}`), nil)

			paymentChallenge, ok := suite.sut.Read(context.Background(), " Agent.ETH ")

			assert.True(t, ok)
			assert.Equal(t, models.X402Version, paymentChallenge.X402Version)
			assert.Len(t, paymentChallenge.Accepts, 1)
		})
	})

	t.Run("Given a cache miss", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report not found", func(t *testing.T) {
			t.Parallel()

			suite := WhenReadingCachedX402PaymentChallengeBeforeEach(t)
			suite.mockBrokerMetrics.EXPECT().RecordCacheResult(gomock.Any(), "x402_payment_challenge", false)
			suite.cacheStorage.EXPECT().
				Read(gomock.Any(), "x402-payment-challenges/agent.eth").
				Return(nil, nil)

			paymentChallenge, ok := suite.sut.Read(context.Background(), "agent.eth")

			assert.False(t, ok)
			assert.Nil(t, paymentChallenge)
		})
	})
	t.Run("Given the cache read fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report not found", func(t *testing.T) {
			t.Parallel()

			suite := WhenReadingCachedX402PaymentChallengeBeforeEach(t)
			suite.mockBrokerMetrics.EXPECT().RecordCacheResult(gomock.Any(), "x402_payment_challenge", false)
			suite.cacheStorage.EXPECT().
				Read(gomock.Any(), "x402-payment-challenges/agent.eth").
				Return(nil, assert.AnError)

			paymentChallenge, ok := suite.sut.Read(context.Background(), "agent.eth")

			assert.False(t, ok)
			assert.Nil(t, paymentChallenge)
		})
	})

	t.Run("Given a corrupted cache entry", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report not found", func(t *testing.T) {
			t.Parallel()

			suite := WhenReadingCachedX402PaymentChallengeBeforeEach(t)
			suite.mockBrokerMetrics.EXPECT().RecordCacheResult(gomock.Any(), "x402_payment_challenge", false)
			suite.cacheStorage.EXPECT().
				Read(gomock.Any(), "x402-payment-challenges/agent.eth").
				Return(lo.ToPtr("not-json"), nil)

			paymentChallenge, ok := suite.sut.Read(context.Background(), "agent.eth")

			assert.False(t, ok)
			assert.Nil(t, paymentChallenge)
		})
	})
}
