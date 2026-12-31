package requests_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestWhenSanitizingListConversationsRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given no pagination", func(t *testing.T) {
		t.Parallel()

		t.Run("Should default to page 1 with 10 elements", func(t *testing.T) {
			t.Parallel()

			request := &requests.ListConversationsRequest{}

			request.Sanitize()

			assert.Equal(t, uint(1), *request.Page)
			assert.Equal(t, uint(10), *request.ElementsPerPage)
		})
	})

	t.Run("Given a zero page", func(t *testing.T) {
		t.Parallel()

		t.Run("Should default to page 1", func(t *testing.T) {
			t.Parallel()

			request := &requests.ListConversationsRequest{Page: lo.ToPtr(uint(0))}

			request.Sanitize()

			assert.Equal(t, uint(1), *request.Page)
		})
	})

	t.Run("Given a zero elements per page", func(t *testing.T) {
		t.Parallel()

		t.Run("Should default to 10 elements", func(t *testing.T) {
			t.Parallel()

			request := &requests.ListConversationsRequest{ElementsPerPage: lo.ToPtr(uint(0))}

			request.Sanitize()

			assert.Equal(t, uint(10), *request.ElementsPerPage)
		})
	})

	t.Run("Given elements per page above 100", func(t *testing.T) {
		t.Parallel()

		t.Run("Should cap it at 100", func(t *testing.T) {
			t.Parallel()

			request := &requests.ListConversationsRequest{ElementsPerPage: lo.ToPtr(uint(101))}

			request.Sanitize()

			assert.Equal(t, uint(100), *request.ElementsPerPage)
		})
	})

	t.Run("Given elements per page of 100", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep it", func(t *testing.T) {
			t.Parallel()

			request := &requests.ListConversationsRequest{ElementsPerPage: lo.ToPtr(uint(100))}

			request.Sanitize()

			assert.Equal(t, uint(100), *request.ElementsPerPage)
		})
	})

	t.Run("Given a page and elements per page within bounds", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep them", func(t *testing.T) {
			t.Parallel()

			request := &requests.ListConversationsRequest{Page: lo.ToPtr(uint(3)), ElementsPerPage: lo.ToPtr(uint(25))}

			request.Sanitize()

			assert.Equal(t, uint(3), *request.Page)
			assert.Equal(t, uint(25), *request.ElementsPerPage)
		})
	})
}
