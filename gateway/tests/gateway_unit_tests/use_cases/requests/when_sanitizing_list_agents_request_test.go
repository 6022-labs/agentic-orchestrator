package requests_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/gateway/src/gateway/use_cases/requests"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestWhenSanitizingListAgentsRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given no sortBy", func(t *testing.T) {
		t.Parallel()

		t.Run("Should default to createdAt", func(t *testing.T) {
			t.Parallel()
			request := &requests.ListAgentsRequest{}

			request.Sanitize()

			assert.Equal(t, requests.ListAgentSortByCreatedAt, *request.SortBy)
		})
	})

	t.Run("Given an unknown sortBy", func(t *testing.T) {
		t.Parallel()

		t.Run("Should default to createdAt", func(t *testing.T) {
			t.Parallel()
			request := &requests.ListAgentsRequest{SortBy: lo.ToPtr(requests.ListAgentSortBy("created_at"))}

			request.Sanitize()

			assert.Equal(t, requests.ListAgentSortByCreatedAt, *request.SortBy)
		})
	})

	t.Run("Given a supported sortBy", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep it", func(t *testing.T) {
			t.Parallel()
			request := &requests.ListAgentsRequest{SortBy: lo.ToPtr(requests.ListAgentSortByCollectionAddress)}

			request.Sanitize()

			assert.Equal(t, requests.ListAgentSortByCollectionAddress, *request.SortBy)
		})
	})
}
