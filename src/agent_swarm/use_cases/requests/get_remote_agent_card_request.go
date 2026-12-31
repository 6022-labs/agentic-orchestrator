package requests

import (
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
)

type GetRemoteAgentCardRequest struct {
	EnsDomain string `uri:"ensDomain"`
}

func (r *GetRemoteAgentCardRequest) ValidateAndSanitize() error {
	r.EnsDomain = strings.TrimSpace(r.EnsDomain)
	if r.EnsDomain == "" {
		return errors.NewValidationError("ensDomain", "must not be empty")
	}
	return nil
}
