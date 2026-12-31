package use_cases_test

import (
	"context"
	"testing"

	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/settings"
	traces_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/traces/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	channel_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/metrics_mocks/interfaces_mocks"
	external_interfaces_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/services_mocks/interfaces_mocks"
	channel_traces_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/traces_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenVerifyingWalletOwnershipTestingSuite struct {
	sut *use_cases.VerifyWalletOwnership

	mockChannelMetrics *channel_metrics_mocks.MockChannelMetricsInterface

	verifyWalletOwnershipSettings   *settings.VerifyWalletOwnershipSettings
	mockWalletOwnershipChallenge    *external_interfaces_mocks.MockWalletOwnershipChallengeInterface
	mockSlackUserSynchronizerCached *external_interfaces_mocks.MockSlackUserSynchronizerCachedInterface
}

func WhenVerifyingWalletOwnershipBeforeEach(t *testing.T) *WhenVerifyingWalletOwnershipTestingSuite {
	mockController := gomock.NewController(t)

	mockChannelMetrics := channel_metrics_mocks.NewMockChannelMetricsInterface(mockController)

	// Spans are not asserted here.
	mockChannelTracer := channel_traces_mocks.NewMockChannelTracerInterface(mockController)
	mockSpan := channel_traces_mocks.NewMockSpan(mockController)
	mockSpan.EXPECT().End().AnyTimes()
	mockSpan.EXPECT().Fail(gomock.Any()).AnyTimes()
	mockChannelTracer.EXPECT().
		StartCommandHandling(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ string) (context.Context, traces_interfaces.Span) {
			return ctx, mockSpan
		}).
		AnyTimes()

	verifyWalletOwnershipSettings := &settings.VerifyWalletOwnershipSettings{
		OrchestratorFrontBaseUrl: "https://example.com/verify-wallet",
	}

	mockWalletOwnershipChallenge := external_interfaces_mocks.NewMockWalletOwnershipChallengeInterface(mockController)
	mockSlackUserSynchronizerCached := external_interfaces_mocks.NewMockSlackUserSynchronizerCachedInterface(
		mockController,
	)

	sut := use_cases.NewVerifyWalletOwnership(
		mockChannelMetrics,
		mockChannelTracer,
		zap.NewNop(),
		verifyWalletOwnershipSettings,
		mockWalletOwnershipChallenge,
		mockSlackUserSynchronizerCached,
	)

	return &WhenVerifyingWalletOwnershipTestingSuite{
		sut:                sut,
		mockChannelMetrics: mockChannelMetrics,

		mockWalletOwnershipChallenge:    mockWalletOwnershipChallenge,
		verifyWalletOwnershipSettings:   verifyWalletOwnershipSettings,
		mockSlackUserSynchronizerCached: mockSlackUserSynchronizerCached,
	}
}

func generateValidVerifyWalletOwnershipRequest() *requests.VerifyWalletOwnershipRequest {
	return &requests.VerifyWalletOwnershipRequest{
		UserId: "test-user-id",
	}
}

func TestWhenVerifyingWalletOwnership(t *testing.T) {
	t.Parallel()

	t.Run("Given the request is invalid", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error and record a rejected outcome", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingWalletOwnershipBeforeEach(t)

			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"wallet.verify",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeRejected,
					gomock.Any(),
				).
				Times(1)

			_, err := suite.sut.Verify(context.Background(), &requests.VerifyWalletOwnershipRequest{})

			var validationError *common_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "userId", validationError.Field)
		})
	})

	t.Run("Given error occurs while syncing slack user", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenVerifyingWalletOwnershipTestingSuite, request *requests.VerifyWalletOwnershipRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"wallet.verify",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeFailed,
					gomock.Any(),
				).
				Times(1)

			suite.mockSlackUserSynchronizerCached.
				EXPECT().
				Sync(gomock.Any(), request.UserId).
				Return(nil, assert.AnError)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingWalletOwnershipBeforeEach(t)
			request := generateValidVerifyWalletOwnershipRequest()

			initSuite(suite, request)

			_, err := suite.sut.Verify(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given error occurs while issuing challenge", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenVerifyingWalletOwnershipTestingSuite, request *requests.VerifyWalletOwnershipRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"wallet.verify",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeFailed,
					gomock.Any(),
				).
				Times(1)

			slackUser := model_builders.NewSlackUserBuilder().
				WithId(request.UserId).
				Build()
			suite.mockSlackUserSynchronizerCached.
				EXPECT().
				Sync(gomock.Any(), request.UserId).
				Return(slackUser, nil)

			suite.mockWalletOwnershipChallenge.
				EXPECT().
				IssueChallenge(gomock.Any(), slackUser.Id).
				Return(nil, assert.AnError)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingWalletOwnershipBeforeEach(t)
			request := generateValidVerifyWalletOwnershipRequest()

			initSuite(suite, request)

			_, err := suite.sut.Verify(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given challenge is successfully issued", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenVerifyingWalletOwnershipTestingSuite, request *requests.VerifyWalletOwnershipRequest, challenge uuid.UUID) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"wallet.verify",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeHandled,
					gomock.Any(),
				).
				Times(1)

			slackUser := model_builders.NewSlackUserBuilder().
				WithId(request.UserId).
				Build()
			suite.mockSlackUserSynchronizerCached.
				EXPECT().
				Sync(gomock.Any(), request.UserId).
				Return(slackUser, nil)

			suite.mockWalletOwnershipChallenge.
				EXPECT().
				IssueChallenge(gomock.Any(), request.UserId).
				Return(&challenge, nil)
		}

		t.Run("Should return a valid verification URL", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingWalletOwnershipBeforeEach(t)
			request := generateValidVerifyWalletOwnershipRequest()

			challenge := uuid.New()

			initSuite(suite, request, challenge)

			response, err := suite.sut.Verify(context.Background(), request)

			assert.NoError(t, err)
			expectedUrl := suite.verifyWalletOwnershipSettings.OrchestratorFrontBaseUrl +
				use_cases.VERIFY_WALLET_FRONT_PAGE_PATH +
				"?challenge=" + challenge.String() +
				"&platform=slack"

			assert.Contains(t, *response, expectedUrl)
		})
	})
}
