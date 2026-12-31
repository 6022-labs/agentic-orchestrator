package requests_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/requests"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestWhenSanitizingListAgentsRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given no pagination", func(t *testing.T) {
		t.Parallel()

		t.Run("Should default to page 1 with 10 elements", func(t *testing.T) {
			t.Parallel()

			request := &requests.ListAgentsRequest{}

			request.Sanitize()

			assert.Equal(t, uint(1), *request.Page)
			assert.Equal(t, uint(10), *request.ElementsPerPage)
		})
	})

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

	t.Run("Given no sortDirection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should default to asc", func(t *testing.T) {
			t.Parallel()

			request := &requests.ListAgentsRequest{}

			request.Sanitize()

			assert.Equal(t, requests.SortDirectionAsc, *request.SortDirection)
		})
	})

	t.Run("Given an unknown sortDirection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should default to asc", func(t *testing.T) {
			t.Parallel()

			request := &requests.ListAgentsRequest{
				PaginateRequest: requests.PaginateRequest{SortDirection: lo.ToPtr(requests.SortDirection("up"))},
			}

			request.Sanitize()

			assert.Equal(t, requests.SortDirectionAsc, *request.SortDirection)
		})
	})

	t.Run("Given a supported sortDirection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep it", func(t *testing.T) {
			t.Parallel()

			request := &requests.ListAgentsRequest{
				PaginateRequest: requests.PaginateRequest{SortDirection: lo.ToPtr(requests.SortDirectionDesc)},
			}

			request.Sanitize()

			assert.Equal(t, requests.SortDirectionDesc, *request.SortDirection)
		})
	})
}
