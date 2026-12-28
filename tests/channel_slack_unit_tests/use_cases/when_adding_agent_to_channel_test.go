package use_cases_test

import (
	"context"
	"strings"
	"testing"

	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	traces_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/traces/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	channel_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/services_mocks/interfaces_mocks"
	channel_traces_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/traces_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	runtime_common_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenAddingAgentToChannelTestingSuite struct {
	sut *use_cases.AddAgentToChannel

	mockChannelMetrics *channel_metrics_mocks.MockChannelMetricsInterface

	mockSlackAgentSynchronizer      *interfaces_mocks.MockSlackAgentSynchronizerInterface
	mockSlackChannelSynchronizer    *interfaces_mocks.MockSlackChannelSynchronizerInterface
	mockSlackChannelRepository      *repositories_mocks.MockSlackChannelRepositoryInterface
	mockSlackConversationRepository *repositories_mocks.MockSlackConversationRepositoryInterface
	mockBrokerRequester             *interfaces_mocks.MockConversationBrokerInterface

	mockUnitOfWorkFactory *runtime_common_mocks.MockUnitOfWorkFactoryInterface
	mockUnitOfWork        *runtime_common_mocks.MockUnitOfWorkInterface
	unitOfWorkCtx         context.Context
}

func WhenAddingAgentToChannelBeforeEach(t *testing.T) *WhenAddingAgentToChannelTestingSuite {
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

	mockSlackAgentSynchronizer := interfaces_mocks.NewMockSlackAgentSynchronizerInterface(mockController)
	mockSlackChannelSynchronizer := interfaces_mocks.NewMockSlackChannelSynchronizerInterface(mockController)
	mockSlackChannelRepository := repositories_mocks.NewMockSlackChannelRepositoryInterface(mockController)
	mockSlackConversationRepository := repositories_mocks.NewMockSlackConversationRepositoryInterface(mockController)
	mockBrokerRequester := interfaces_mocks.NewMockConversationBrokerInterface(mockController)

	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)
	mockUnitOfWork := runtime_common_mocks.NewMockUnitOfWorkInterface(mockController)
	unitOfWorkCtx := context.WithValue(context.Background(), unitOfWorkCtxKey{}, true)
	mockUnitOfWork.EXPECT().Context().Return(unitOfWorkCtx).AnyTimes()

	sut := use_cases.NewAddAgentToChannel(
		mockChannelMetrics,
		mockChannelTracer,
		mockSlackAgentSynchronizer,
		mockSlackChannelRepository,
		mockSlackChannelSynchronizer,
		mockSlackConversationRepository,
		mockBrokerRequester,
		mockUnitOfWorkFactory,
	)

	return &WhenAddingAgentToChannelTestingSuite{
		sut:                sut,
		mockChannelMetrics: mockChannelMetrics,

		mockSlackAgentSynchronizer:      mockSlackAgentSynchronizer,
		mockSlackChannelRepository:      mockSlackChannelRepository,
		mockSlackChannelSynchronizer:    mockSlackChannelSynchronizer,
		mockSlackConversationRepository: mockSlackConversationRepository,
		mockBrokerRequester:             mockBrokerRequester,

		mockUnitOfWorkFactory: mockUnitOfWorkFactory,
		mockUnitOfWork:        mockUnitOfWork,
		unitOfWorkCtx:         unitOfWorkCtx,
	}
}

func TestWhenAddingAgentToChannel(t *testing.T) {
	t.Parallel()

	t.Run("Given the request is invalid", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error and record a rejected outcome", func(t *testing.T) {
			t.Parallel()

			suite := WhenAddingAgentToChannelBeforeEach(t)

			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"agent.add",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeRejected,
					gomock.Any(),
				).
				Times(1)

			err := suite.sut.Add(context.Background(), &requests.AddAgentToChannelRequest{
				ChannelID:             "chan",
				AgentCommandArguments: requests.AgentCommandArguments{},
			})

			var validationError *common_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "collectionAddress", validationError.Field)
		})
	})

	t.Run("Given error occurs while getting the channel from the database", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAddingAgentToChannelTestingSuite, request *requests.AddAgentToChannelRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"agent.add",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeFailed,
					gomock.Any(),
				).
				Times(1)

			suite.mockSlackChannelRepository.
				EXPECT().
				GetById(gomock.Any(), request.ChannelID).
				Return(nil, assert.AnError)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenAddingAgentToChannelBeforeEach(t)

			request := &requests.AddAgentToChannelRequest{
				ChannelID: "chan",
				AgentCommandArguments: requests.AgentCommandArguments{
					CollectionAddress: strings.ToLower(common_tests.RandomEthAddress().Hex()),
					CollectionTokenId: 123,
				},
			}

			initSuite(suite, request)

			err := suite.sut.Add(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given the channel already contains the agent", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAddingAgentToChannelTestingSuite, request *requests.AddAgentToChannelRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"agent.add",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeHandled,
					gomock.Any(),
				).
				Times(1)

			slackChannel := model_builders.NewSlackChannelBuilder().
				WithAgents([]models.SlackAgent{
					*model_builders.NewSlackAgentBuilder().
						WithCollectionAddress(request.CollectionAddress).
						WithCollectionTokenId(request.CollectionTokenId).
						Build(),
				}).
				Build()
			suite.mockSlackChannelRepository.
				EXPECT().
				GetById(gomock.Any(), request.ChannelID).
				Return(slackChannel, nil)
		}

		t.Run("Should not attempt to add the agent again and return no error", func(t *testing.T) {
			t.Parallel()

			suite := WhenAddingAgentToChannelBeforeEach(t)

			request := &requests.AddAgentToChannelRequest{
				ChannelID: "chan",
				AgentCommandArguments: requests.AgentCommandArguments{
					CollectionAddress: strings.ToLower(common_tests.RandomEthAddress().Hex()),
					CollectionTokenId: 123,
				},
			}

			initSuite(suite, request)

			err := suite.sut.Add(context.Background(), request)

			assert.NoError(t, err)
		})
	})

	t.Run("Given an error occurs while syncing the channel", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAddingAgentToChannelTestingSuite, request *requests.AddAgentToChannelRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"agent.add",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeFailed,
					gomock.Any(),
				).
				Times(1)

			slackChannel := model_builders.NewSlackChannelBuilder().
				Build()
			suite.mockSlackChannelRepository.
				EXPECT().
				GetById(gomock.Any(), request.ChannelID).
				Return(slackChannel, nil)

			suite.mockSlackChannelSynchronizer.
				EXPECT().
				Sync(gomock.Any(), request.ChannelID).
				Return(nil, assert.AnError)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenAddingAgentToChannelBeforeEach(t)

			request := &requests.AddAgentToChannelRequest{
				ChannelID: "chan",
				AgentCommandArguments: requests.AgentCommandArguments{
					CollectionAddress: strings.ToLower(common_tests.RandomEthAddress().Hex()),
					CollectionTokenId: 123,
				},
			}

			initSuite(suite, request)

			err := suite.sut.Add(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given error occurs while syncing agent", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAddingAgentToChannelTestingSuite, request *requests.AddAgentToChannelRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"agent.add",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeFailed,
					gomock.Any(),
				).
				Times(1)

			slackChannel := model_builders.NewSlackChannelBuilder().
				Build()
			suite.mockSlackChannelRepository.
				EXPECT().
				GetById(gomock.Any(), request.ChannelID).
				Return(slackChannel, nil)

			suite.mockSlackChannelSynchronizer.
				EXPECT().
				Sync(gomock.Any(), request.ChannelID).
				Return(slackChannel, nil)

			suite.mockSlackAgentSynchronizer.
				EXPECT().
				Sync(gomock.Any(), request.CollectionAddress, request.CollectionTokenId).
				Return(nil, assert.AnError)
		}

		t.Run("Should return sync agent error", func(t *testing.T) {
			t.Parallel()

			suite := WhenAddingAgentToChannelBeforeEach(t)

			request := &requests.AddAgentToChannelRequest{
				ChannelID: "chan",
				AgentCommandArguments: requests.AgentCommandArguments{
					CollectionAddress: strings.ToLower(common_tests.RandomEthAddress().Hex()),
					CollectionTokenId: 123,
				},
			}

			initSuite(suite, request)

			err := suite.sut.Add(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given the unit of work fails to start", func(t *testing.T) {
		t.Parallel()

		brokerAgentId := uuid.New()

		initSuite := func(suite *WhenAddingAgentToChannelTestingSuite, request *requests.AddAgentToChannelRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"agent.add",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeFailed,
					gomock.Any(),
				).
				Times(1)

			slackChannel := model_builders.NewSlackChannelBuilder().Build()
			suite.mockSlackChannelRepository.EXPECT().GetById(gomock.Any(), request.ChannelID).Return(slackChannel, nil)
			suite.mockSlackChannelSynchronizer.EXPECT().Sync(gomock.Any(), request.ChannelID).Return(slackChannel, nil)

			slackAgent := model_builders.NewSlackAgentBuilder().Build()
			slackAgent.BrokerParticipantId = &brokerAgentId
			suite.mockSlackAgentSynchronizer.EXPECT().
				Sync(gomock.Any(), request.CollectionAddress, request.CollectionTokenId).
				Return(slackAgent, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(nil, assert.AnError).Times(1)
		}

		t.Run("Should return the error without adding the agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenAddingAgentToChannelBeforeEach(t)

			request := &requests.AddAgentToChannelRequest{
				ChannelID: "chan",
				AgentCommandArguments: requests.AgentCommandArguments{
					CollectionAddress: strings.ToLower(common_tests.RandomEthAddress().Hex()),
					CollectionTokenId: 123,
				},
			}

			initSuite(suite, request)

			err := suite.sut.Add(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to start the unit of work")
		})
	})

	t.Run("Given error occurs while adding agent to channel in database", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAddingAgentToChannelTestingSuite, request *requests.AddAgentToChannelRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"agent.add",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeFailed,
					gomock.Any(),
				).
				Times(1)

			slackChannel := model_builders.NewSlackChannelBuilder().
				Build()
			suite.mockSlackChannelRepository.
				EXPECT().
				GetById(gomock.Any(), request.ChannelID).
				Return(slackChannel, nil)

			suite.mockSlackChannelSynchronizer.
				EXPECT().
				Sync(gomock.Any(), request.ChannelID).
				Return(slackChannel, nil)

			brokerParticipantId := uuid.New()
			slackAgent := model_builders.NewSlackAgentBuilder().Build()
			slackAgent.BrokerParticipantId = &brokerParticipantId
			suite.mockSlackAgentSynchronizer.
				EXPECT().
				Sync(gomock.Any(), request.CollectionAddress, request.CollectionTokenId).
				Return(slackAgent, nil)

			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackChannelRepository.
				EXPECT().
				AddAgent(suite.unitOfWorkCtx, slackChannel, slackAgent).
				Return(nil, assert.AnError)
		}

		t.Run("Should return save error", func(t *testing.T) {
			t.Parallel()

			suite := WhenAddingAgentToChannelBeforeEach(t)

			request := &requests.AddAgentToChannelRequest{
				ChannelID: "chan",
				AgentCommandArguments: requests.AgentCommandArguments{
					CollectionAddress: strings.ToLower(common_tests.RandomEthAddress().Hex()),
					CollectionTokenId: 123,
				},
			}

			initSuite(suite, request)

			err := suite.sut.Add(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given an error occurs while listing the channel conversations", func(t *testing.T) {
		t.Parallel()

		brokerAgentId := uuid.New()

		initSuite := func(suite *WhenAddingAgentToChannelTestingSuite, request *requests.AddAgentToChannelRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"agent.add",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeFailed,
					gomock.Any(),
				).
				Times(1)

			slackChannel := model_builders.NewSlackChannelBuilder().Build()
			suite.mockSlackChannelRepository.EXPECT().GetById(gomock.Any(), request.ChannelID).Return(slackChannel, nil)
			suite.mockSlackChannelSynchronizer.EXPECT().Sync(gomock.Any(), request.ChannelID).Return(slackChannel, nil)

			slackAgent := model_builders.NewSlackAgentBuilder().Build()
			slackAgent.BrokerParticipantId = &brokerAgentId
			suite.mockSlackAgentSynchronizer.EXPECT().
				Sync(gomock.Any(), request.CollectionAddress, request.CollectionTokenId).
				Return(slackAgent, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackChannelRepository.EXPECT().
				AddAgent(suite.unitOfWorkCtx, slackChannel, slackAgent).
				Return(slackChannel, nil)
			suite.mockSlackConversationRepository.EXPECT().
				ListByChannelId(suite.unitOfWorkCtx, request.ChannelID).
				Return(nil, assert.AnError)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenAddingAgentToChannelBeforeEach(t)

			request := &requests.AddAgentToChannelRequest{
				ChannelID: "chan",
				AgentCommandArguments: requests.AgentCommandArguments{
					CollectionAddress: strings.ToLower(common_tests.RandomEthAddress().Hex()),
					CollectionTokenId: 123,
				},
			}

			initSuite(suite, request)

			err := suite.sut.Add(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to list slack conversations")
		})
	})

	t.Run("Given an error occurs while attaching the agent to a conversation", func(t *testing.T) {
		t.Parallel()

		brokerAgentId := uuid.New()
		conversationId := uuid.New()

		initSuite := func(suite *WhenAddingAgentToChannelTestingSuite, request *requests.AddAgentToChannelRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"agent.add",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeFailed,
					gomock.Any(),
				).
				Times(1)

			slackChannel := model_builders.NewSlackChannelBuilder().Build()
			suite.mockSlackChannelRepository.EXPECT().GetById(gomock.Any(), request.ChannelID).Return(slackChannel, nil)
			suite.mockSlackChannelSynchronizer.EXPECT().Sync(gomock.Any(), request.ChannelID).Return(slackChannel, nil)

			slackAgent := model_builders.NewSlackAgentBuilder().Build()
			slackAgent.BrokerParticipantId = &brokerAgentId
			suite.mockSlackAgentSynchronizer.EXPECT().
				Sync(gomock.Any(), request.CollectionAddress, request.CollectionTokenId).
				Return(slackAgent, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackChannelRepository.EXPECT().
				AddAgent(suite.unitOfWorkCtx, slackChannel, slackAgent).
				Return(slackChannel, nil)
			suite.mockSlackConversationRepository.EXPECT().
				ListByChannelId(suite.unitOfWorkCtx, request.ChannelID).
				Return([]*models.SlackConversation{{SlackChannelId: request.ChannelID, BrokerConversationID: conversationId}}, nil)
			suite.mockBrokerRequester.EXPECT().
				AttachParticipant(suite.unitOfWorkCtx, conversationId, brokerAgentId).
				Return(assert.AnError)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenAddingAgentToChannelBeforeEach(t)

			request := &requests.AddAgentToChannelRequest{
				ChannelID: "chan",
				AgentCommandArguments: requests.AgentCommandArguments{
					CollectionAddress: strings.ToLower(common_tests.RandomEthAddress().Hex()),
					CollectionTokenId: 123,
				},
			}

			initSuite(suite, request)

			err := suite.sut.Add(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to attach agent to broker conversation")
		})
	})

	t.Run("Given the unit of work fails to commit", func(t *testing.T) {
		t.Parallel()

		brokerAgentId := uuid.New()
		conversationId := uuid.New()

		initSuite := func(suite *WhenAddingAgentToChannelTestingSuite, request *requests.AddAgentToChannelRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"agent.add",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeFailed,
					gomock.Any(),
				).
				Times(1)

			slackChannel := model_builders.NewSlackChannelBuilder().Build()
			suite.mockSlackChannelRepository.EXPECT().GetById(gomock.Any(), request.ChannelID).Return(slackChannel, nil)
			suite.mockSlackChannelSynchronizer.EXPECT().Sync(gomock.Any(), request.ChannelID).Return(slackChannel, nil)

			slackAgent := model_builders.NewSlackAgentBuilder().Build()
			slackAgent.BrokerParticipantId = &brokerAgentId
			suite.mockSlackAgentSynchronizer.EXPECT().
				Sync(gomock.Any(), request.CollectionAddress, request.CollectionTokenId).
				Return(slackAgent, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackChannelRepository.EXPECT().
				AddAgent(suite.unitOfWorkCtx, slackChannel, slackAgent).
				Return(slackChannel, nil)
			suite.mockSlackConversationRepository.EXPECT().
				ListByChannelId(suite.unitOfWorkCtx, request.ChannelID).
				Return([]*models.SlackConversation{{SlackChannelId: request.ChannelID, BrokerConversationID: conversationId}}, nil)
			suite.mockBrokerRequester.EXPECT().
				AttachParticipant(suite.unitOfWorkCtx, conversationId, brokerAgentId).
				Return(nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(assert.AnError).Times(1)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenAddingAgentToChannelBeforeEach(t)

			request := &requests.AddAgentToChannelRequest{
				ChannelID: "chan",
				AgentCommandArguments: requests.AgentCommandArguments{
					CollectionAddress: strings.ToLower(common_tests.RandomEthAddress().Hex()),
					CollectionTokenId: 123,
				},
			}

			initSuite(suite, request)

			err := suite.sut.Add(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to commit the unit of work")
		})
	})

	t.Run("Given the channel is not yet in the database", func(t *testing.T) {
		t.Parallel()

		brokerAgentId := uuid.New()

		initSuite := func(suite *WhenAddingAgentToChannelTestingSuite, request *requests.AddAgentToChannelRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"agent.add",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeHandled,
					gomock.Any(),
				).
				Times(1)

			suite.mockSlackChannelRepository.EXPECT().GetById(gomock.Any(), request.ChannelID).Return(nil, nil)

			slackChannel := model_builders.NewSlackChannelBuilder().Build()
			suite.mockSlackChannelSynchronizer.EXPECT().Sync(gomock.Any(), request.ChannelID).Return(slackChannel, nil)

			slackAgent := model_builders.NewSlackAgentBuilder().
				WithCollectionAddress(request.CollectionAddress).
				WithCollectionTokenId(request.CollectionTokenId).
				Build()
			slackAgent.BrokerParticipantId = &brokerAgentId
			suite.mockSlackAgentSynchronizer.EXPECT().
				Sync(gomock.Any(), request.CollectionAddress, request.CollectionTokenId).
				Return(slackAgent, nil)

			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockSlackChannelRepository.EXPECT().
				AddAgent(suite.unitOfWorkCtx, slackChannel, slackAgent).
				Return(slackChannel, nil)

			suite.mockSlackConversationRepository.EXPECT().
				ListByChannelId(suite.unitOfWorkCtx, request.ChannelID).
				Return([]*models.SlackConversation{}, nil)
		}

		t.Run("Should sync the channel and add the agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenAddingAgentToChannelBeforeEach(t)

			request := &requests.AddAgentToChannelRequest{
				ChannelID: "chan",
				AgentCommandArguments: requests.AgentCommandArguments{
					CollectionAddress: strings.ToLower(common_tests.RandomEthAddress().Hex()),
					CollectionTokenId: 123,
				},
			}

			initSuite(suite, request)

			err := suite.sut.Add(context.Background(), request)

			assert.NoError(t, err)
		})
	})

	t.Run("Given all steps succeed and the channel has existing broker conversations", func(t *testing.T) {
		t.Parallel()

		brokerAgentId := uuid.New()
		convId1 := uuid.New()
		convId2 := uuid.New()

		initSuite := func(suite *WhenAddingAgentToChannelTestingSuite, request *requests.AddAgentToChannelRequest) {
			suite.mockChannelMetrics.EXPECT().
				RecordCommand(
					gomock.Any(),
					"agent.add",
					metrics_interfaces.CommandTriggerUser,
					metrics_interfaces.ChannelOutcomeHandled,
					gomock.Any(),
				).
				Times(1)

			slackChannel := model_builders.NewSlackChannelBuilder().Build()
			suite.mockSlackChannelRepository.EXPECT().GetById(gomock.Any(), request.ChannelID).Return(slackChannel, nil)
			suite.mockSlackChannelSynchronizer.EXPECT().Sync(gomock.Any(), request.ChannelID).Return(slackChannel, nil)

			slackAgent := model_builders.NewSlackAgentBuilder().
				WithCollectionAddress(request.CollectionAddress).
				WithCollectionTokenId(request.CollectionTokenId).
				Build()
			slackAgent.BrokerParticipantId = &brokerAgentId
			suite.mockSlackAgentSynchronizer.EXPECT().
				Sync(gomock.Any(), request.CollectionAddress, request.CollectionTokenId).
				Return(slackAgent, nil)

			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockSlackChannelRepository.EXPECT().
				AddAgent(suite.unitOfWorkCtx, slackChannel, slackAgent).
				Return(slackChannel, nil)

			suite.mockSlackConversationRepository.EXPECT().
				ListByChannelId(suite.unitOfWorkCtx, request.ChannelID).
				Return([]*models.SlackConversation{
					{SlackChannelId: request.ChannelID, SlackThreadTs: "1.0", BrokerConversationID: convId1},
					{SlackChannelId: request.ChannelID, SlackThreadTs: "2.0", BrokerConversationID: convId2},
				}, nil)

			suite.mockBrokerRequester.EXPECT().
				AttachParticipant(suite.unitOfWorkCtx, convId1, brokerAgentId).
				Return(nil)
			suite.mockBrokerRequester.EXPECT().
				AttachParticipant(suite.unitOfWorkCtx, convId2, brokerAgentId).
				Return(nil)
		}

		t.Run("Should attach the agent to every existing broker conversation in the channel", func(t *testing.T) {
			t.Parallel()

			suite := WhenAddingAgentToChannelBeforeEach(t)

			request := &requests.AddAgentToChannelRequest{
				ChannelID: "chan",
				AgentCommandArguments: requests.AgentCommandArguments{
					CollectionAddress: strings.ToLower(common_tests.RandomEthAddress().Hex()),
					CollectionTokenId: 123,
				},
			}

			initSuite(suite, request)

			err := suite.sut.Add(context.Background(), request)

			assert.NoError(t, err)
		})
	})
}
