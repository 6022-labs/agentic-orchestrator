package use_cases_test

import (
	"context"

	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenRegisteringBridgeTestingSuite struct {
	sut *use_cases.RegisterBridge

	mockBridgeRepository *repositories_mocks.MockBridgeRepositoryInterface
}

func WhenRegisteringBridgeBeforeEach(t *testing.T) *WhenRegisteringBridgeTestingSuite {
	mockController := gomock.NewController(t)

	mockBridgeRepository := repositories_mocks.NewMockBridgeRepositoryInterface(mockController)

	sut := use_cases.NewRegisterBridge(mockBridgeRepository)

	return &WhenRegisteringBridgeTestingSuite{
		sut: sut,

		mockBridgeRepository: mockBridgeRepository,
	}
}

func generateValidRegisterBridgeRequest() *requests.RegisterBridgeRequest {
	return &requests.RegisterBridgeRequest{
		Kind: enums.BridgeKindSlack,
	}
}

func TestWhenRegisteringBridge(t *testing.T) {
	t.Parallel()

	t.Run("Given request is invalid", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringBridgeBeforeEach(t)
			request := generateValidRegisterBridgeRequest()
			request.Kind = enums.BridgeKind("unknown")

			_, err := suite.sut.Register(context.Background(), request)

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "kind", validationError.Field)
		})
	})

	t.Run("Given saving the bridge fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRegisteringBridgeTestingSuite) {
			suite.mockBridgeRepository.EXPECT().
				Save(gomock.Any(), gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should propagate the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringBridgeBeforeEach(t)
			request := generateValidRegisterBridgeRequest()
			initSuite(suite)

			_, err := suite.sut.Register(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given request is valid and no id is provided", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRegisteringBridgeTestingSuite, request *requests.RegisterBridgeRequest) {
			suite.mockBridgeRepository.EXPECT().
				Save(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, b *models.Bridge) (*models.Bridge, error) {
					assert.Equal(t, request.Kind, b.Kind)
					return b, nil
				}).
				Times(1)
		}

		t.Run("Should create a new bridge", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringBridgeBeforeEach(t)
			request := generateValidRegisterBridgeRequest()
			initSuite(suite, request)

			bridge, err := suite.sut.Register(context.Background(), request)

			assert.NoError(t, err)
			assert.Equal(t, request.Kind, bridge.Kind)
		})
	})

	t.Run(
		"Given request is valid and id is provided for an already-known bridge with matching fields",
		func(t *testing.T) {
			t.Parallel()

			initSuite := func(suite *WhenRegisteringBridgeTestingSuite, existing *models.Bridge) {
				suite.mockBridgeRepository.EXPECT().GetById(gomock.Any(), existing.ID).Return(existing, nil).Times(1)
				// No Save expectation — idempotent when nothing changed.
			}

			t.Run("Should return the existing bridge", func(t *testing.T) {
				t.Parallel()

				suite := WhenRegisteringBridgeBeforeEach(t)
				request := generateValidRegisterBridgeRequest()
				existing := model_builders.NewBridgeBuilder().
					WithKind(request.Kind).
					Build()
				id := existing.ID
				request.ID = &id
				initSuite(suite, existing)

				bridge, err := suite.sut.Register(context.Background(), request)

				assert.NoError(t, err)
				assert.Equal(t, existing.ID, bridge.ID)
			})
		},
	)

	t.Run(
		"Given request is valid and id is provided for an already-known bridge with a different kind",
		func(t *testing.T) {
			t.Parallel()

			initSuite := func(suite *WhenRegisteringBridgeTestingSuite, existing *models.Bridge, newKind enums.BridgeKind) {
				suite.mockBridgeRepository.EXPECT().GetById(gomock.Any(), existing.ID).Return(existing, nil).Times(1)
				suite.mockBridgeRepository.EXPECT().
					Save(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, b *models.Bridge) (*models.Bridge, error) {
						assert.Equal(t, existing.ID, b.ID)
						assert.Equal(t, newKind, b.Kind)
						return b, nil
					}).
					Times(1)
			}

			t.Run("Should update the kind", func(t *testing.T) {
				t.Parallel()

				suite := WhenRegisteringBridgeBeforeEach(t)
				existing := model_builders.NewBridgeBuilder().
					WithKind(enums.BridgeKind("legacy")).
					Build()
				request := generateValidRegisterBridgeRequest()
				id := existing.ID
				request.ID = &id
				initSuite(suite, existing, request.Kind)

				bridge, err := suite.sut.Register(context.Background(), request)

				assert.NoError(t, err)
				assert.Equal(t, existing.ID, bridge.ID)
				assert.Equal(t, request.Kind, bridge.Kind)
			})
		},
	)

	t.Run("Given request is valid and id is provided for an unknown bridge", func(t *testing.T) {
		t.Parallel()

		newId := uuid.New()

		initSuite := func(suite *WhenRegisteringBridgeTestingSuite) {
			suite.mockBridgeRepository.EXPECT().GetById(gomock.Any(), newId).Return(nil, nil).Times(1)
			suite.mockBridgeRepository.EXPECT().
				Save(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, b *models.Bridge) (*models.Bridge, error) {
					assert.Equal(t, newId, b.ID)
					return b, nil
				}).
				Times(1)
		}

		t.Run("Should create the bridge using the supplied id", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringBridgeBeforeEach(t)
			request := generateValidRegisterBridgeRequest()
			request.ID = &newId
			initSuite(suite)

			bridge, err := suite.sut.Register(context.Background(), request)

			assert.NoError(t, err)
			assert.Equal(t, newId, bridge.ID)
		})
	})
}
