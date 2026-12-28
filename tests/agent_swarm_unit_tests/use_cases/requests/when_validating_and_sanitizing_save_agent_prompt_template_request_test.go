package requests_test

import (
	"strings"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/stretchr/testify/assert"
)

const saveAgentPromptTemplateAddress = "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed"

func TestWhenValidatingAndSanitizingSaveAgentPromptTemplateRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given a collection address without the 0x prefix", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.SaveAgentPromptTemplateRequest{
				GetAgentPromptTemplateRequest: requests.GetAgentPromptTemplateRequest{
					CollectionAddress: strings.TrimPrefix(saveAgentPromptTemplateAddress, "0x"),
					CollectionTokenId: 1,
					Key:               enums.AgentPromptTemplateKeyCloneSystem,
				},
				Content: "You are a clone.",
			}

			err := request.ValidateAndSanitize()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "collectionAddress", validationError.Field)
		})
	})

	t.Run("Given a collection address that is not hex", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.SaveAgentPromptTemplateRequest{
				GetAgentPromptTemplateRequest: requests.GetAgentPromptTemplateRequest{
					CollectionAddress: "0xZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZ",
					CollectionTokenId: 1,
					Key:               enums.AgentPromptTemplateKeyCloneSystem,
				},
				Content: "You are a clone.",
			}

			err := request.ValidateAndSanitize()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "collectionAddress", validationError.Field)
		})
	})

	t.Run("Given a too short collection address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.SaveAgentPromptTemplateRequest{
				GetAgentPromptTemplateRequest: requests.GetAgentPromptTemplateRequest{
					CollectionAddress: "0x1234",
					CollectionTokenId: 1,
					Key:               enums.AgentPromptTemplateKeyCloneSystem,
				},
				Content: "You are a clone.",
			}

			err := request.ValidateAndSanitize()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "collectionAddress", validationError.Field)
		})
	})

	t.Run("Given an empty collection address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.SaveAgentPromptTemplateRequest{
				GetAgentPromptTemplateRequest: requests.GetAgentPromptTemplateRequest{
					CollectionAddress: "",
					CollectionTokenId: 1,
					Key:               enums.AgentPromptTemplateKeyCloneSystem,
				},
				Content: "You are a clone.",
			}

			err := request.ValidateAndSanitize()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "collectionAddress", validationError.Field)
		})
	})

	t.Run("Given an unknown key", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.SaveAgentPromptTemplateRequest{
				GetAgentPromptTemplateRequest: requests.GetAgentPromptTemplateRequest{
					CollectionAddress: strings.ToLower(saveAgentPromptTemplateAddress),
					CollectionTokenId: 1,
					Key:               enums.AgentPromptTemplateKey("unknown-key"),
				},
				Content: "You are a clone.",
			}

			err := request.ValidateAndSanitize()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "key", validationError.Field)
		})
	})

	t.Run("Given an empty key", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.SaveAgentPromptTemplateRequest{
				GetAgentPromptTemplateRequest: requests.GetAgentPromptTemplateRequest{
					CollectionAddress: strings.ToLower(saveAgentPromptTemplateAddress),
					CollectionTokenId: 1,
					Key:               "",
				},
				Content: "You are a clone.",
			}

			err := request.ValidateAndSanitize()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "key", validationError.Field)
		})
	})

	t.Run("Given an empty content", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.SaveAgentPromptTemplateRequest{
				GetAgentPromptTemplateRequest: requests.GetAgentPromptTemplateRequest{
					CollectionAddress: strings.ToLower(saveAgentPromptTemplateAddress),
					CollectionTokenId: 1,
					Key:               enums.AgentPromptTemplateKeyCloneSystem,
				},
				Content: "",
			}

			err := request.ValidateAndSanitize()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "content", validationError.Field)
		})
	})

	t.Run("Given a whitespace-only content", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.SaveAgentPromptTemplateRequest{
				GetAgentPromptTemplateRequest: requests.GetAgentPromptTemplateRequest{
					CollectionAddress: strings.ToLower(saveAgentPromptTemplateAddress),
					CollectionTokenId: 1,
					Key:               enums.AgentPromptTemplateKeyCloneSystem,
				},
				Content: " \n\t ",
			}

			err := request.ValidateAndSanitize()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "content", validationError.Field)
		})
	})

	t.Run("Given a checksummed collection address surrounded by whitespace", func(t *testing.T) {
		t.Parallel()

		t.Run("Should trim and lowercase it in place", func(t *testing.T) {
			t.Parallel()

			request := &requests.SaveAgentPromptTemplateRequest{
				GetAgentPromptTemplateRequest: requests.GetAgentPromptTemplateRequest{
					CollectionAddress: "  " + saveAgentPromptTemplateAddress + "\t",
					CollectionTokenId: 1,
					Key:               enums.AgentPromptTemplateKeyCloneSystem,
				},
				Content: "You are a clone.",
			}

			assert.NoError(t, request.ValidateAndSanitize())
			assert.Equal(t, strings.ToLower(saveAgentPromptTemplateAddress), request.CollectionAddress)
		})
	})

	t.Run("Given a content surrounded by whitespace", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep it untouched", func(t *testing.T) {
			t.Parallel()

			request := &requests.SaveAgentPromptTemplateRequest{
				GetAgentPromptTemplateRequest: requests.GetAgentPromptTemplateRequest{
					CollectionAddress: strings.ToLower(saveAgentPromptTemplateAddress),
					CollectionTokenId: 1,
					Key:               enums.AgentPromptTemplateKeyCloneSystem,
				},
				Content: " You are a clone.\n",
			}

			assert.NoError(t, request.ValidateAndSanitize())
			assert.Equal(t, " You are a clone.\n", request.Content)
		})
	})

	t.Run("Given a valid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it", func(t *testing.T) {
			t.Parallel()

			request := &requests.SaveAgentPromptTemplateRequest{
				GetAgentPromptTemplateRequest: requests.GetAgentPromptTemplateRequest{
					CollectionAddress: strings.ToLower(saveAgentPromptTemplateAddress),
					CollectionTokenId: 1,
					Key:               enums.AgentPromptTemplateKeyCloneSystem,
				},
				Content: "You are a clone.",
			}

			assert.NoError(t, request.ValidateAndSanitize())
		})
	})
}
