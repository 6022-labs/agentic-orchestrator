package clients_test

import (
	"context"

	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_http_remote_agent/clients"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_http_remote_agent/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_http_remote_agent/settings"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

type WhenCreatingChatCompletionTestingSuite struct {
	sut    *clients.RemoteAgentClient
	server *httptest.Server

	handler http.HandlerFunc
}

func WhenCreatingChatCompletionBeforeEach() *WhenCreatingChatCompletionTestingSuite {
	suite := &WhenCreatingChatCompletionTestingSuite{}

	suite.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if suite.handler == nil {
			http.NotFound(w, r)
			return
		}
		suite.handler(w, r)
	}))

	suite.sut = clients.NewRemoteAgentClient(clients.NewRemoteAgentClientParams{
		Logger:              zap.NewNop(),
		HttpClient:          http.DefaultClient,
		WellKnownHttpClient: http.DefaultClient,
		RemoteAgentSettings: &settings.RemoteAgentSettings{MaxResponseBytes: maxResponseBytes},
	})

	return suite
}

func WhenCreatingChatCompletionAfterEach(suite *WhenCreatingChatCompletionTestingSuite) {
	suite.server.Close()
}

func TestWhenCreatingChatCompletion(t *testing.T) {
	t.Parallel()

	t.Run("Given the node answers the chat completions call", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCreatingChatCompletionTestingSuite) {
			suite.handler = func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"hey"}}]}`))
			}
		}

		t.Run("Should decode the choices", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingChatCompletionBeforeEach()
			defer WhenCreatingChatCompletionAfterEach(suite)
			initSuite(suite)

			response, err := suite.sut.CreateChatCompletion(context.Background(),
				suite.server.URL,
				"agent.eth",
				&models.ExternalChatCompletionRequest{},
				nil,
			)

			assert.NoError(t, err)
			assert.Len(t, response.Choices, 1)
			assert.Equal(t, "hey", response.Choices[0].Message.Content)
		})
	})
}
