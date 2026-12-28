package services_test

import (
	"context"

	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/runtime_redis/services"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/container_builders"
	redis_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_redis_mocks/metrics_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type WhenReadingTestingSuite struct {
	redisClient *redis.Client
	sut         *services.RedisStorage
}

func WhenReadingBeforeEach(t *testing.T) *WhenReadingTestingSuite {
	redisClient := container_builders.GetRedisContainerBuilder().Create()

	redisMetrics := redis_metrics_mocks.NewMockRedisMetricsInterface(gomock.NewController(t))
	redisMetrics.EXPECT().RecordOperation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	sut := services.NewRedisStorage(
		redisClient,
		redisMetrics,
	)

	return &WhenReadingTestingSuite{
		redisClient: redisClient,
		sut:         sut,
	}
}

func WhenReadingAfterEach(suite *WhenReadingTestingSuite) {
	container_builders.GetRedisContainerBuilder().DropConnection(suite.redisClient)
}

func TestWhenReading(t *testing.T) {
	t.Parallel()

	t.Run("Given the context is cancelled", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		t.Run("Should return the context error", func(t *testing.T) {
			t.Parallel()

			suite := WhenReadingBeforeEach(t)
			defer WhenReadingAfterEach(suite)

			_, err := suite.sut.Read(ctx, uuid.New().String())

			assert.ErrorIs(t, err, context.Canceled)
		})
	})

	t.Run("Given key exists", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return value", func(t *testing.T) {
			t.Parallel()

			suite := WhenReadingBeforeEach(t)
			defer WhenReadingAfterEach(suite)

			key := uuid.New().String()
			err := suite.sut.Store(context.Background(), key, "test-value", nil)
			assert.Nil(t, err)

			value, err := suite.sut.Read(context.Background(), key)
			assert.Nil(t, err)
			require.NotNil(t, value)
			assert.Equal(t, "test-value", *value)
		})
	})

	t.Run("Given key does not exist", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			suite := WhenReadingBeforeEach(t)
			defer WhenReadingAfterEach(suite)

			key := uuid.New().String()
			value, err := suite.sut.Read(context.Background(), key)
			assert.Nil(t, err)
			assert.Nil(t, value)
		})
	})
}
