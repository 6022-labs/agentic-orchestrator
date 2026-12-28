package requests_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingVerifyWalletOwnershipRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given an empty user ID", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.VerifyWalletOwnershipRequest{UserId: ""}

			var validationError *common_errors.ValidationError
			assert.ErrorAs(t, request.Validate(), &validationError)
			assert.Equal(t, "userId", validationError.Field)
		})
	})

	t.Run("Given a blank user ID", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.VerifyWalletOwnershipRequest{UserId: "   "}

			var validationError *common_errors.ValidationError
			assert.ErrorAs(t, request.Validate(), &validationError)
			assert.Equal(t, "userId", validationError.Field)
		})
	})

	t.Run("Given a user ID", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it", func(t *testing.T) {
			t.Parallel()

			request := &requests.VerifyWalletOwnershipRequest{UserId: "U123456"}

			assert.NoError(t, request.Validate())
		})
	})
}
