package services_test

import (
	"context"

	stderrors "errors"
	"io"
	"net/http"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/gateway/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/gateway/src/gateway_http_agent_swarm_conversation_broker/clients"
	"github.com/6022-labs/agentic-orchestrator/gateway/src/gateway_http_agent_swarm_conversation_broker/services"
	"github.com/6022-labs/agentic-orchestrator/gateway/tests/common_tests"
	clients_mocks "github.com/6022-labs/agentic-orchestrator/gateway/tests/gateway_http_agent_swarm_conversation_broker_mocks/clients_mocks"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenSavingAgentPromptTemplateTestingSuite struct {
	sut *services.ConversationBrokerRequester

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenSavingAgentPromptTemplateBeforeEach(t *testing.T) *WhenSavingAgentPromptTemplateTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenSavingAgentPromptTemplateTestingSuite{
		sut:        services.NewConversationBrokerRequester(mockClient),
		mockClient: mockClient,
	}
}

func TestWhenSavingAgentPromptTemplate(t *testing.T) {
	t.Parallel()

	t.Run("Given the broker saves the template", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentPromptTemplateTestingSuite) *string {
			var sentBody string

			suite.mockClient.EXPECT().
				PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyWithBodyWithResponse(
					gomock.Any(),
					"0xabc",
					"7",
					"clone-system",
					"application/json",
					gomock.Any(),
				).
				DoAndReturn(
					func(_ any, _, _, _, _ string, body io.Reader, _ ...clients.RequestEditorFn) (*clients.PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyResponse, error) {
						raw, _ := io.ReadAll(body)
						sentBody = string(raw)
						return &clients.PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyResponse{
							HTTPResponse: &http.Response{StatusCode: http.StatusOK},
							JSON200: &clients.ResponsesAgentPromptTemplateResponse{
								CollectionAddress: lo.ToPtr("0xabc"),
								CollectionTokenId: lo.ToPtr(7),
								Key:               lo.ToPtr(clients.EnumsAgentPromptTemplateKey("clone-system")),
								Content:           lo.ToPtr("You are {{name}}"),
							},
						}, nil
					}).
				Times(1)

			return &sentBody
		}

		t.Run("Should post the content and return the mapped template", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentPromptTemplateBeforeEach(t)
			sentBody := initSuite(suite)

			result, err := suite.sut.SaveAgentPromptTemplate(
				context.Background(),
				"0xabc",
				7,
				"clone-system",
				"You are {{name}}",
			)

			assert.NoError(t, err)
			assert.JSONEq(t, `{"content":"You are {{name}}"}`, *sentBody)
			if assert.NotNil(t, result) {
				assert.Equal(t, "clone-system", result.Key)
				assert.Equal(t, "You are {{name}}", result.Content)
			}
		})
	})

	t.Run("Given the broker rejects the key for the agent role", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentPromptTemplateTestingSuite) {
			suite.mockClient.EXPECT().
				PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyWithBodyWithResponse(
					gomock.Any(),
					"0xabc",
					"7",
					"clone-system",
					"application/json",
					gomock.Any(),
				).
				Return(&clients.PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusBadRequest},
					Body: []byte(
						`{"field":"key","message":"must be one of: expert-system, expert-default for agent role \"human\""}`,
					),
				}, nil).
				Times(1)
		}

		t.Run("Should return the broker validation error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentPromptTemplateBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.SaveAgentPromptTemplate(
				context.Background(),
				"0xabc",
				7,
				"clone-system",
				"You are {{name}}",
			)

			assert.Nil(t, result)
			validationErr := &errors.ValidationError{}
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "key", validationErr.Field)
			}
		})
	})

	t.Run("Given the broker cannot decode the request", func(t *testing.T) {
		t.Parallel()

		collectionAddress := common_tests.RandomEthAddress().Hex()

		initSuite := func(suite *WhenSavingAgentPromptTemplateTestingSuite) {
			suite.mockClient.EXPECT().
				PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyWithBodyWithResponse(
					gomock.Any(),
					collectionAddress,
					"7",
					"clone-system",
					"application/json",
					gomock.Any(),
				).
				Return(&clients.PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusBadRequest},
					Body:         []byte(`{"code":"invalid_body","message":"unexpected end of JSON input"}`),
				}, nil).
				Times(1)
		}

		t.Run("Should return a validation error on the request field", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentPromptTemplateBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.SaveAgentPromptTemplate(
				context.Background(),
				collectionAddress,
				7,
				"clone-system",
				"You are {{name}}",
			)

			assert.Nil(t, result)
			validationErr := &errors.ValidationError{}
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "request", validationErr.Field)
				assert.Equal(t, "unexpected end of JSON input", validationErr.Message)
			}
		})
	})

	t.Run("Given the broker does not know the agent", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentPromptTemplateTestingSuite) {
			suite.mockClient.EXPECT().
				PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyWithBodyWithResponse(
					gomock.Any(),
					"0xabc",
					"7",
					"clone-system",
					"application/json",
					gomock.Any(),
				).
				Return(&clients.PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusNotFound},
					Body:         []byte(`{"code":"agent_not_found","message":"agent not found: 0xabc/7"}`),
				}, nil).
				Times(1)
		}

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentPromptTemplateBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.SaveAgentPromptTemplate(
				context.Background(),
				"0xabc",
				7,
				"clone-system",
				"You are {{name}}",
			)

			assert.Nil(t, result)
			assert.IsType(t, &errors.NotFoundError{}, err)
		})
	})

	t.Run("Given the broker returns an unexpected status", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentPromptTemplateTestingSuite) {
			suite.mockClient.EXPECT().
				PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyWithBodyWithResponse(
					gomock.Any(),
					"0xabc",
					"7",
					"clone-system",
					"application/json",
					gomock.Any(),
				).
				Return(&clients.PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusInternalServerError},
					Body:         []byte("boom"),
				}, nil).
				Times(1)
		}

		t.Run("Should return a conversation_broker_unavailable error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentPromptTemplateBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.SaveAgentPromptTemplate(
				context.Background(),
				"0xabc",
				7,
				"clone-system",
				"You are {{name}}",
			)

			var unavailableErr *errors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableErr) {
				assert.Equal(t, "conversation_broker_unavailable", unavailableErr.Code)
			}
			assert.Nil(t, result)
		})
	})

	t.Run("Given the transport fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentPromptTemplateTestingSuite) {
			suite.mockClient.EXPECT().
				PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyWithBodyWithResponse(
					gomock.Any(),
					"0xabc",
					"7",
					"clone-system",
					"application/json",
					gomock.Any(),
				).
				Return(nil, stderrors.New("broker down")).
				Times(1)
		}

		t.Run("Should return a conversation_broker_unavailable error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentPromptTemplateBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.SaveAgentPromptTemplate(
				context.Background(),
				"0xabc",
				7,
				"clone-system",
				"You are {{name}}",
			)

			var unavailableErr *errors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableErr) {
				assert.Equal(t, "conversation_broker_unavailable", unavailableErr.Code)
			}
			assert.Nil(t, result)
		})
	})
}
