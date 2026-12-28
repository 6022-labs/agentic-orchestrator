package responses_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingListAgentsResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a nil source", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, responses.ListAgentsResponseFromDirectory(nil))
		})
	})

	t.Run("Given a page without a list", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep the list null", func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, responses.ListAgentsResponseFromDirectory(&interfaces.DirectoryAgentPage{}).Agents)
		})
	})

	t.Run("Given a fully populated source", func(t *testing.T) {
		t.Parallel()

		source := &interfaces.DirectoryAgentPage{
			Page:            2,
			ElementsPerPage: 10,
			TotalElements:   11,
			Agents:          []*interfaces.DirectoryAgent{{Name: "Ada"}},
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &responses.ListAgentsResponse{
				PaginateResponse: responses.PaginateResponse{Page: 2, ElementsPerPage: 10, TotalElements: 11},
				Agents:           []*responses.AgentResponse{{Name: "Ada"}},
			}, responses.ListAgentsResponseFromDirectory(source))
		})
	})
}
