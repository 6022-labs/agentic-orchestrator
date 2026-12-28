package use_cases_test

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"

	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/tests/gateway_mocks/services_mocks/interfaces_mocks"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenListingConversationsTestingSuite struct {
	sut *use_cases.ListConversations

	conversationBrokerMock *interfaces_mocks.MockConversationBrokerInterface
}

func WhenListingConversationsBeforeEach(t *testing.T) *WhenListingConversationsTestingSuite {
	mockController := gomock.NewController(t)

	conversationBrokerMock := interfaces_mocks.NewMockConversationBrokerInterface(mockController)

	return &WhenListingConversationsTestingSuite{
		sut: use_cases.NewListConversations(conversationBrokerMock),

		conversationBrokerMock: conversationBrokerMock,
	}
}

func TestWhenListingConversations(t *testing.T) {
	t.Parallel()

	t.Run("Given no pagination is provided", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingConversationsTestingSuite) {
			suite.conversationBrokerMock.EXPECT().
				ListConversations(gomock.Any(), lo.ToPtr(uint(1)), lo.ToPtr(uint(10))).
				Return(&interfaces.BrokerConversationPage{}, nil).
				Times(1)
		}

		t.Run("Should ask the broker for page 1 with 10 elements", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingConversationsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.List(context.Background(), &requests.ListConversationsRequest{})

			assert.NoError(t, err)
		})
	})

	t.Run("Given elements per page above the cap", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingConversationsTestingSuite) {
			suite.conversationBrokerMock.EXPECT().
				ListConversations(gomock.Any(), lo.ToPtr(uint(2)), lo.ToPtr(uint(100))).
				Return(&interfaces.BrokerConversationPage{}, nil).
				Times(1)
		}

		t.Run("Should ask the broker for the sanitized page and size", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingConversationsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.List(context.Background(), &requests.ListConversationsRequest{
				PaginateRequest: requests.PaginateRequest{
					Page:            lo.ToPtr(uint(2)),
					ElementsPerPage: lo.ToPtr(uint(500)),
				},
			})

			assert.NoError(t, err)
		})
	})

	t.Run("Given listing conversations fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingConversationsTestingSuite) {
			suite.conversationBrokerMock.EXPECT().
				ListConversations(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingConversationsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.List(context.Background(), &requests.ListConversationsRequest{})

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given conversations are listed", func(t *testing.T) {
		t.Parallel()

		page := &interfaces.BrokerConversationPage{Page: 1, ElementsPerPage: 10, TotalElements: 3}

		initSuite := func(suite *WhenListingConversationsTestingSuite) {
			suite.conversationBrokerMock.EXPECT().
				ListConversations(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(page, nil).
				Times(1)
		}

		t.Run("Should return the broker page", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingConversationsBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.List(context.Background(), &requests.ListConversationsRequest{})

			assert.NoError(t, err)
			assert.Equal(
				t,
				&responses.ListBrokerConversationsResponse{Page: 1, ElementsPerPage: 10, TotalElements: 3},
				resp,
			)
		})
	})
}
