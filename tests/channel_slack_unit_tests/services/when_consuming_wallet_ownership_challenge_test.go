package services_test

import (
	"context"

	"fmt"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services"
	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	runtime_common_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenConsumingWalletOwnershipChallengeTestingSuite struct {
	sut *services.WalletOwnershipChallenge

	mockCacheStorage runtime_common_mocks.MockCacheStorageInterface
}

func WhenConsumingWalletOwnershipChallengeBeforeEach(t *testing.T) *WhenConsumingWalletOwnershipChallengeTestingSuite {
	mockController := gomock.NewController(t)

	mockCacheStorage := runtime_common_mocks.NewMockCacheStorageInterface(mockController)

	sut := services.NewWalletOwnershipChallenge(mockCacheStorage)

	return &WhenConsumingWalletOwnershipChallengeTestingSuite{
		sut:              sut,
		mockCacheStorage: *mockCacheStorage,
	}
}

func TestWhenConsumingWalletOwnershipChallenge(t *testing.T) {
	t.Parallel()

	t.Run("Given error occurs while storing challenge", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenConsumingWalletOwnershipChallengeTestingSuite, nonce uuid.UUID) {
			suite.mockCacheStorage.EXPECT().
				Read(gomock.Any(), fmt.Sprintf(services.WALLET_OWNERSHIP_CHALLENGE_PATH_TEMPLATE, nonce.String())).
				Return(nil, assert.AnError)
		}

		t.Run("Should return error", func(t *testing.T) {
			t.Parallel()

			suite := WhenConsumingWalletOwnershipChallengeBeforeEach(t)

			uuid := uuid.New()

			initSuite(suite, uuid)

			_, err := suite.sut.ConsumeChallenge(context.Background(), &uuid)

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given challenge does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenConsumingWalletOwnershipChallengeTestingSuite, nonce uuid.UUID) {
			suite.mockCacheStorage.EXPECT().
				Read(gomock.Any(), fmt.Sprintf(services.WALLET_OWNERSHIP_CHALLENGE_PATH_TEMPLATE, nonce.String())).
				Return(nil, nil)
		}

		t.Run("Should return error", func(t *testing.T) {
			t.Parallel()

			suite := WhenConsumingWalletOwnershipChallengeBeforeEach(t)

			uuid := uuid.New()

			initSuite(suite, uuid)

			_, err := suite.sut.ConsumeChallenge(context.Background(), &uuid)

			var validationError *common_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "challenge", validationError.Field)
		})
	})

	t.Run("Given challenge exists", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenConsumingWalletOwnershipChallengeTestingSuite, nonce uuid.UUID, userId string) {
			suite.mockCacheStorage.EXPECT().
				Read(gomock.Any(), fmt.Sprintf(services.WALLET_OWNERSHIP_CHALLENGE_PATH_TEMPLATE, nonce.String())).
				Return(&userId, nil)
		}

		t.Run("Should return userId", func(t *testing.T) {
			t.Parallel()

			suite := WhenConsumingWalletOwnershipChallengeBeforeEach(t)

			uuid := uuid.New()
			userId := "userId"

			initSuite(suite, uuid, userId)

			result, err := suite.sut.ConsumeChallenge(context.Background(), &uuid)

			assert.NoError(t, err)
			assert.Equal(t, &userId, result)
		})
	})
}
