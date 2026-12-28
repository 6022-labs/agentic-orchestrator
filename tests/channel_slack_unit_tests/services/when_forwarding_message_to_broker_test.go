package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/settings"
	channel_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/repositories_mocks"
	broker_requester_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	runtime_common_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenForwardingMessageToBrokerTestingSuite struct {
	sut *services.BrokerMessageForwarder

	bridgeId uuid.UUID

	mockBrokerRequester             *broker_requester_mocks.MockConversationBrokerInterface
	mockSlackConversationRepository *repositories_mocks.MockSlackConversationRepositoryInterface
	mockSlackMessageRepository      *repositories_mocks.MockSlackMessageRepositoryInterface
	mockChannelMetrics              *channel_metrics_mocks.MockChannelMetricsInterface

	mockUnitOfWorkFactory *runtime_common_mocks.MockUnitOfWorkFactoryInterface
	mockUnitOfWork        *runtime_common_mocks.MockUnitOfWorkInterface
	unitOfWorkCtx         context.Context
}

func WhenForwardingMessageToBrokerBeforeEach(t *testing.T) *WhenForwardingMessageToBrokerTestingSuite {
	mockController := gomock.NewController(t)

	mockChannelMetrics := channel_metrics_mocks.NewMockChannelMetricsInterface(mockController)

	bridgeId := uuid.New()
	mockBrokerRequester := broker_requester_mocks.NewMockConversationBrokerInterface(mockController)
	mockSlackConversationRepository := repositories_mocks.NewMockSlackConversationRepositoryInterface(mockController)
	mockSlackMessageRepository := repositories_mocks.NewMockSlackMessageRepositoryInterface(mockController)

	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)
	mockUnitOfWork := runtime_common_mocks.NewMockUnitOfWorkInterface(mockController)
	unitOfWorkCtx := context.WithValue(context.Background(), unitOfWorkCtxKey{}, true)
	mockUnitOfWork.EXPECT().Context().Return(unitOfWorkCtx).AnyTimes()

	sut := services.NewBrokerMessageForwarder(
		zap.NewNop(),
		mockChannelMetrics,
		&settings.SlackSettings{BridgeID: bridgeId},
		mockBrokerRequester,
		mockSlackConversationRepository,
		mockSlackMessageRepository,
		mockUnitOfWorkFactory,
	)

	return &WhenForwardingMessageToBrokerTestingSuite{
		sut:                             sut,
		bridgeId:                        bridgeId,
		mockSlackConversationRepository: mockSlackConversationRepository,
		mockSlackMessageRepository:      mockSlackMessageRepository,
		mockBrokerRequester:             mockBrokerRequester,
		mockChannelMetrics:              mockChannelMetrics,
		mockUnitOfWorkFactory:           mockUnitOfWorkFactory,
		mockUnitOfWork:                  mockUnitOfWork,
		unitOfWorkCtx:                   unitOfWorkCtx,
	}
}

func TestWhenForwardingMessageToBroker(t *testing.T) {
	t.Parallel()

	t.Run("Given the slack message has already been forwarded", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenForwardingMessageToBrokerTestingSuite, channelId, msgTs string) {
			suite.mockSlackMessageRepository.EXPECT().
				GetBySlackIds(gomock.Any(), channelId, msgTs).
				Return(&models.SlackMessage{}, nil)
		}

		t.Run("Should skip without contacting the broker", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingMessageToBrokerBeforeEach(t)
			// A deduplicated redelivery never reaches the broker, so nothing is counted.
			suite.mockChannelMetrics.EXPECT().RecordMessageForwarded(gomock.Any(), gomock.Any()).Times(0)
			channel := model_builders.NewSlackChannelBuilder().Build()
			brokerUserId := uuid.New()
			user := model_builders.NewSlackUserBuilder().Build()
			user.BrokerParticipantId = &brokerUserId

			initSuite(suite, channel.Id, "msg.1")

			err := suite.sut.Forward(context.Background(), channel, "thread.1", "msg.1", "hi", user, nil)
			assert.NoError(t, err)
		})
	})

	t.Run("Given an agent author and the conversation already exists", func(t *testing.T) {
		t.Parallel()

		brokerAgentId := uuid.New()
		brokerConvId := uuid.New()
		brokerMsgId := uuid.New()

		initSuite := func(suite *WhenForwardingMessageToBrokerTestingSuite, channelId, threadTs, msgTs string) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockSlackMessageRepository.EXPECT().GetBySlackIds(gomock.Any(), channelId, msgTs).Return(nil, nil)
			suite.mockSlackConversationRepository.EXPECT().
				GetBySlackIds(gomock.Any(), channelId, threadTs).
				Return(&models.SlackConversation{
					SlackChannelId:       channelId,
					SlackThreadTs:        threadTs,
					BrokerConversationID: brokerConvId,
				}, nil)
			suite.mockBrokerRequester.EXPECT().
				IngestMessage(suite.unitOfWorkCtx, brokerConvId, brokerAgentId, "agent reply").
				Return(brokerMsgId, nil)
			suite.mockSlackMessageRepository.EXPECT().
				Create(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, m *models.SlackMessage) (*models.SlackMessage, error) {
					assert.Equal(t, channelId, m.SlackChannelId)
					assert.Equal(t, msgTs, m.SlackMessageTs)
					assert.Equal(t, brokerMsgId, m.BrokerMessageID)
					return m, nil
				})
		}

		t.Run("Should ingest the message into the existing conversation", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingMessageToBrokerBeforeEach(t)
			suite.mockChannelMetrics.EXPECT().RecordMessageForwarded(gomock.Any(), gomock.Nil())
			channel := model_builders.NewSlackChannelBuilder().Build()
			agent := model_builders.NewSlackAgentBuilder().Build()
			agent.BrokerParticipantId = &brokerAgentId

			initSuite(suite, channel.Id, "thread.1", "msg.1")

			err := suite.sut.Forward(context.Background(), channel, "thread.1", "msg.1", "agent reply", nil, agent)
			assert.NoError(t, err)
		})
	})

	t.Run("Given a slack user author with a cached broker id and no conversation yet", func(t *testing.T) {
		t.Parallel()

		brokerUserId := uuid.New()
		brokerConvId := uuid.New()
		brokerMsgId := uuid.New()

		initSuite := func(suite *WhenForwardingMessageToBrokerTestingSuite, channel *models.SlackChannel, threadTs, msgTs string) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockSlackMessageRepository.EXPECT().GetBySlackIds(gomock.Any(), channel.Id, msgTs).Return(nil, nil)

			// No existing conversation → register with channel agents + author.
			suite.mockSlackConversationRepository.EXPECT().
				GetBySlackIds(gomock.Any(), channel.Id, threadTs).
				Return(nil, nil)
			suite.mockBrokerRequester.EXPECT().
				RegisterConversation(suite.unitOfWorkCtx, gomock.Any(), gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, bridgeId uuid.UUID, description *string, participantIds []uuid.UUID) (uuid.UUID, error) {
					assert.Equal(t, suite.bridgeId, bridgeId)
					assert.Contains(t, participantIds, brokerUserId)
					return brokerConvId, nil
				})
			suite.mockSlackConversationRepository.EXPECT().
				Create(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, c *models.SlackConversation) (*models.SlackConversation, error) {
					assert.Equal(t, brokerConvId, c.BrokerConversationID)
					return c, nil
				})

			suite.mockBrokerRequester.EXPECT().
				IngestMessage(suite.unitOfWorkCtx, brokerConvId, brokerUserId, "hello").
				Return(brokerMsgId, nil)
			suite.mockSlackMessageRepository.EXPECT().Create(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, m *models.SlackMessage) (*models.SlackMessage, error) { return m, nil })
		}

		t.Run("Should register the conversation, ingest, and save the message mapping", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingMessageToBrokerBeforeEach(t)
			suite.mockChannelMetrics.EXPECT().RecordMessageForwarded(gomock.Any(), gomock.Nil())
			channel := model_builders.NewSlackChannelBuilder().Build()
			user := model_builders.NewSlackUserBuilder().Build()
			user.BrokerParticipantId = &brokerUserId

			initSuite(suite, channel, "thread.1", "msg.1")

			err := suite.sut.Forward(context.Background(), channel, "thread.1", "msg.1", "hello", user, nil)
			assert.NoError(t, err)
		})
	})

	t.Run("Given a slack user author without a cached broker id", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenForwardingMessageToBrokerTestingSuite, channelId, msgTs string) {
			suite.mockSlackMessageRepository.EXPECT().GetBySlackIds(gomock.Any(), channelId, msgTs).Return(nil, nil)
		}

		t.Run("Should return an error — SlackUserSynchronizer must populate the id upstream", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingMessageToBrokerBeforeEach(t)
			suite.mockChannelMetrics.EXPECT().RecordMessageForwarded(gomock.Any(), gomock.Not(gomock.Nil()))
			channel := model_builders.NewSlackChannelBuilder().Build()
			user := model_builders.NewSlackUserBuilder().Build()

			initSuite(suite, channel.Id, "msg.1")

			err := suite.sut.Forward(context.Background(), channel, "thread.1", "msg.1", "hello", user, nil)
			assert.ErrorContains(t, err, "SlackUserSynchronizer must run before forwarding")
		})
	})

	t.Run("Given an agent author without a cached broker id", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenForwardingMessageToBrokerTestingSuite, channelId, msgTs string) {
			suite.mockSlackMessageRepository.EXPECT().GetBySlackIds(gomock.Any(), channelId, msgTs).Return(nil, nil)
		}

		t.Run("Should return an error — SlackAgentSynchronizer must populate the id upstream", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingMessageToBrokerBeforeEach(t)
			suite.mockChannelMetrics.EXPECT().RecordMessageForwarded(gomock.Any(), gomock.Not(gomock.Nil()))
			channel := model_builders.NewSlackChannelBuilder().Build()
			agent := model_builders.NewSlackAgentBuilder().Build()

			initSuite(suite, channel.Id, "msg.1")

			err := suite.sut.Forward(context.Background(), channel, "thread.1", "msg.1", "hi", nil, agent)
			assert.ErrorContains(t, err, "SlackAgentSynchronizer must run before forwarding")
		})
	})

	t.Run("Given the unit of work fails to start", func(t *testing.T) {
		t.Parallel()

		brokerUserId := uuid.New()

		initSuite := func(suite *WhenForwardingMessageToBrokerTestingSuite, channelId string) {
			suite.mockSlackMessageRepository.EXPECT().
				GetBySlackIds(gomock.Any(), channelId, "msg.1").
				Return(nil, nil).
				Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(nil, assert.AnError).Times(1)
		}

		t.Run("Should return the error without contacting the broker", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingMessageToBrokerBeforeEach(t)
			suite.mockChannelMetrics.EXPECT().RecordMessageForwarded(gomock.Any(), gomock.Not(gomock.Nil()))
			channel := model_builders.NewSlackChannelBuilder().Build()
			user := model_builders.NewSlackUserBuilder().Build()
			user.BrokerParticipantId = &brokerUserId

			initSuite(suite, channel.Id)

			err := suite.sut.Forward(context.Background(), channel, "thread.1", "msg.1", "hi", user, nil)
			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to start the unit of work")
		})
	})

	t.Run("Given saving the conversation mapping fails", func(t *testing.T) {
		t.Parallel()

		brokerUserId := uuid.New()
		brokerConvId := uuid.New()

		initSuite := func(suite *WhenForwardingMessageToBrokerTestingSuite, channelId string) {
			suite.mockSlackMessageRepository.EXPECT().
				GetBySlackIds(gomock.Any(), channelId, "msg.1").
				Return(nil, nil).
				Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackConversationRepository.EXPECT().
				GetBySlackIds(gomock.Any(), channelId, "thread.1").
				Return(nil, nil).
				Times(1)
			suite.mockBrokerRequester.EXPECT().
				RegisterConversation(suite.unitOfWorkCtx, gomock.Any(), gomock.Any(), gomock.Any()).
				Return(brokerConvId, nil).
				Times(1)
			suite.mockSlackConversationRepository.EXPECT().
				Create(suite.unitOfWorkCtx, gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should roll back the registered conversation", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingMessageToBrokerBeforeEach(t)
			suite.mockChannelMetrics.EXPECT().RecordMessageForwarded(gomock.Any(), gomock.Not(gomock.Nil()))
			channel := model_builders.NewSlackChannelBuilder().Build()
			user := model_builders.NewSlackUserBuilder().Build()
			user.BrokerParticipantId = &brokerUserId

			initSuite(suite, channel.Id)

			err := suite.sut.Forward(context.Background(), channel, "thread.1", "msg.1", "hi", user, nil)
			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to save slack conversation mapping")
		})
	})

	t.Run("Given the broker IngestMessage call fails", func(t *testing.T) {
		t.Parallel()

		brokerUserId := uuid.New()
		brokerConvId := uuid.New()
		ingestError := errors.New("boom")

		initSuite := func(suite *WhenForwardingMessageToBrokerTestingSuite, channelId, threadTs, msgTs string) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackMessageRepository.EXPECT().GetBySlackIds(gomock.Any(), channelId, msgTs).Return(nil, nil)
			suite.mockSlackConversationRepository.EXPECT().
				GetBySlackIds(gomock.Any(), channelId, threadTs).
				Return(&models.SlackConversation{BrokerConversationID: brokerConvId}, nil)
			suite.mockBrokerRequester.EXPECT().
				IngestMessage(suite.unitOfWorkCtx, brokerConvId, brokerUserId, "hi").
				Return(uuid.Nil, ingestError)
		}

		t.Run("Should propagate the error and not save a message mapping", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingMessageToBrokerBeforeEach(t)
			suite.mockChannelMetrics.EXPECT().RecordMessageForwarded(gomock.Any(), gomock.Not(gomock.Nil()))
			channel := model_builders.NewSlackChannelBuilder().Build()
			user := model_builders.NewSlackUserBuilder().Build()
			user.BrokerParticipantId = &brokerUserId

			initSuite(suite, channel.Id, "thread.1", "msg.1")

			err := suite.sut.Forward(context.Background(), channel, "thread.1", "msg.1", "hi", user, nil)
			assert.ErrorIs(t, err, ingestError)
		})
	})

	t.Run("Given saving the message mapping fails", func(t *testing.T) {
		t.Parallel()

		brokerUserId := uuid.New()
		brokerConvId := uuid.New()

		initSuite := func(suite *WhenForwardingMessageToBrokerTestingSuite, channelId string) {
			suite.mockSlackMessageRepository.EXPECT().
				GetBySlackIds(gomock.Any(), channelId, "msg.1").
				Return(nil, nil).
				Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackConversationRepository.EXPECT().
				GetBySlackIds(gomock.Any(), channelId, "thread.1").
				Return(&models.SlackConversation{BrokerConversationID: brokerConvId}, nil).
				Times(1)
			suite.mockBrokerRequester.EXPECT().
				IngestMessage(suite.unitOfWorkCtx, brokerConvId, brokerUserId, "hi").
				Return(uuid.New(), nil).
				Times(1)
			suite.mockSlackMessageRepository.EXPECT().
				Create(suite.unitOfWorkCtx, gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should roll back the ingested message", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingMessageToBrokerBeforeEach(t)
			suite.mockChannelMetrics.EXPECT().RecordMessageForwarded(gomock.Any(), gomock.Not(gomock.Nil()))
			channel := model_builders.NewSlackChannelBuilder().Build()
			user := model_builders.NewSlackUserBuilder().Build()
			user.BrokerParticipantId = &brokerUserId

			initSuite(suite, channel.Id)

			err := suite.sut.Forward(context.Background(), channel, "thread.1", "msg.1", "hi", user, nil)
			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to save slack message mapping")
		})
	})

	t.Run("Given the unit of work fails to commit", func(t *testing.T) {
		t.Parallel()

		brokerUserId := uuid.New()
		brokerConvId := uuid.New()

		initSuite := func(suite *WhenForwardingMessageToBrokerTestingSuite, channelId string) {
			suite.mockSlackMessageRepository.EXPECT().
				GetBySlackIds(gomock.Any(), channelId, "msg.1").
				Return(nil, nil).
				Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackConversationRepository.EXPECT().
				GetBySlackIds(gomock.Any(), channelId, "thread.1").
				Return(&models.SlackConversation{BrokerConversationID: brokerConvId}, nil).
				Times(1)
			suite.mockBrokerRequester.EXPECT().
				IngestMessage(suite.unitOfWorkCtx, brokerConvId, brokerUserId, "hi").
				Return(uuid.New(), nil).
				Times(1)
			suite.mockSlackMessageRepository.EXPECT().
				Create(suite.unitOfWorkCtx, gomock.Any()).
				Return(&models.SlackMessage{}, nil).
				Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(assert.AnError).Times(1)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingMessageToBrokerBeforeEach(t)
			suite.mockChannelMetrics.EXPECT().RecordMessageForwarded(gomock.Any(), gomock.Not(gomock.Nil()))
			channel := model_builders.NewSlackChannelBuilder().Build()
			user := model_builders.NewSlackUserBuilder().Build()
			user.BrokerParticipantId = &brokerUserId

			initSuite(suite, channel.Id)

			err := suite.sut.Forward(context.Background(), channel, "thread.1", "msg.1", "hi", user, nil)
			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to commit the unit of work")
		})
	})
}
