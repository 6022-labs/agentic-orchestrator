package services_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/settings"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/services"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/use_cases_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenRegisteringTheSlackBridgeTestingSuite struct {
	sut *services.BridgeRegistrar

	mockRegisterBridge *use_cases_mocks.MockRegisterBridgeInterface
	bridgeId           uuid.UUID
}

func WhenRegisteringTheSlackBridgeBeforeEach(t *testing.T) *WhenRegisteringTheSlackBridgeTestingSuite {
	mockController := gomock.NewController(t)

	mockRegisterBridge := use_cases_mocks.NewMockRegisterBridgeInterface(mockController)
	bridgeId := uuid.New()

	sut := services.NewBridgeRegistrar(
		zap.NewNop(),
		mockRegisterBridge,
		&settings.SlackSettings{BridgeID: bridgeId},
	)

	return &WhenRegisteringTheSlackBridgeTestingSuite{
		sut: sut,

		mockRegisterBridge: mockRegisterBridge,
		bridgeId:           bridgeId,
	}
}

func TestWhenRegisteringTheSlackBridge(t *testing.T) {
	t.Parallel()

	t.Run("Given the use case fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRegisteringTheSlackBridgeTestingSuite) {
			suite.mockRegisterBridge.EXPECT().
				Register(gomock.Any(), &requests.RegisterBridgeRequest{
					ID:   &suite.bridgeId,
					Kind: enums.BridgeKindSlack,
				}).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringTheSlackBridgeBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Run(context.Background())

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to register the slack bridge")
		})
	})

	t.Run("Given the use case registers the bridge", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRegisteringTheSlackBridgeTestingSuite) {
			suite.mockRegisterBridge.EXPECT().
				Register(gomock.Any(), &requests.RegisterBridgeRequest{
					ID:   &suite.bridgeId,
					Kind: enums.BridgeKindSlack,
				}).
				Return(&responses.BridgeResponse{ID: suite.bridgeId, Kind: enums.BridgeKindSlack}, nil).
				Times(1)
		}

		t.Run("Should register the configured bridge id", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringTheSlackBridgeBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Run(context.Background())

			assert.NoError(t, err)
		})
	})
}
