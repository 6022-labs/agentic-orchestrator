package services_test

import (
	"context"

	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenResolvingParticipantRoleTestingSuite struct {
	sut *services.ParticipantRoleResolver

	mockAgentDirectory *interfaces_mocks.MockAgentDirectoryInterface
}

func WhenResolvingParticipantRoleBeforeEach(t *testing.T) *WhenResolvingParticipantRoleTestingSuite {
	mockController := gomock.NewController(t)

	mockAgentDirectory := interfaces_mocks.NewMockAgentDirectoryInterface(mockController)

	return &WhenResolvingParticipantRoleTestingSuite{
		sut: services.NewParticipantRoleResolver(mockAgentDirectory),

		mockAgentDirectory: mockAgentDirectory,
	}
}

func TestWhenResolvingParticipantRole(t *testing.T) {
	t.Parallel()

	t.Run("Given no participant", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no role", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingParticipantRoleBeforeEach(t)

			role, err := suite.sut.Resolve(context.Background(), nil)

			assert.NoError(t, err)
			assert.Nil(t, role)
		})
	})

	t.Run("Given participant is not an agent", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no role", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingParticipantRoleBeforeEach(t)

			role, err := suite.sut.Resolve(context.Background(), model_builders.NewUserParticipantBuilder().Build())

			assert.NoError(t, err)
			assert.Nil(t, role)
		})
	})

	t.Run("Given resolving the registry agent fails", func(t *testing.T) {
		t.Parallel()

		participant := model_builders.NewAgentParticipantBuilder().Build()

		initSuite := func(suite *WhenResolvingParticipantRoleTestingSuite) {
			suite.mockAgentDirectory.EXPECT().
				GetAgent(gomock.Any(), *participant.CollectionAddress, *participant.CollectionTokenId).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should return the error wrapped with the participant", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingParticipantRoleBeforeEach(t)
			initSuite(suite)

			role, err := suite.sut.Resolve(context.Background(), participant)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to resolve role for participant "+participant.ID.String())
			assert.Nil(t, role)
		})
	})

	t.Run("Given agent is unknown to the registry", func(t *testing.T) {
		t.Parallel()

		participant := model_builders.NewAgentParticipantBuilder().Build()

		initSuite := func(suite *WhenResolvingParticipantRoleTestingSuite) {
			suite.mockAgentDirectory.EXPECT().
				GetAgent(gomock.Any(), *participant.CollectionAddress, *participant.CollectionTokenId).
				Return(nil, nil).
				Times(1)
		}

		t.Run("Should return the expert role", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingParticipantRoleBeforeEach(t)
			initSuite(suite)

			role, err := suite.sut.Resolve(context.Background(), participant)

			assert.NoError(t, err)
			assert.Equal(t, enums.ParticipantRoleExpert, *role)
		})
	})

	t.Run("Given agent has a role attribute", func(t *testing.T) {
		t.Parallel()

		participant := model_builders.NewAgentParticipantBuilder().Build()

		initSuite := func(suite *WhenResolvingParticipantRoleTestingSuite) {
			suite.mockAgentDirectory.EXPECT().
				GetAgent(gomock.Any(), *participant.CollectionAddress, *participant.CollectionTokenId).
				Return(model_builders.NewRegistryAgentBuilder().WithRole("facilitator").Build(), nil).
				Times(1)
		}

		t.Run("Should return that role", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingParticipantRoleBeforeEach(t)
			initSuite(suite)

			role, err := suite.sut.Resolve(context.Background(), participant)

			assert.NoError(t, err)
			assert.Equal(t, enums.ParticipantRoleFacilitator, *role)
		})
	})
}
