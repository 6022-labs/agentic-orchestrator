package helpers

import (
	"encoding/json"
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
)

// ToValidationError reads a runtime 400, either a ValidationError {field,message} or a BadRequestError {code,message}.
func ToValidationError(responseBody []byte) error {
	var body struct {
		Field   string `json:"field"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if json.Unmarshal(responseBody, &body) != nil || body.Message == "" {
		return errors.NewValidationError("request", string(responseBody))
	}
	if body.Field == "" || body.Code != "" {
		return errors.NewValidationError("request", body.Message)
	}
	return errors.NewValidationError(body.Field, body.Message)
}

// UnexpectedStatusError is the hidden cause of a runtime answer the gateway cannot use.
func UnexpectedStatusError(statusCode int, responseBody []byte) error {
	return fmt.Errorf("unexpected status code: %d, response: %s", statusCode, string(responseBody))
}
