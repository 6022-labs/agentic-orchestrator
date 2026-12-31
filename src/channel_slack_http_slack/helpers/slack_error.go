package helpers

import "fmt"

// SlackError carries Slack's own answer, the only place that says why a call was refused.
func SlackError(action string, statusCode int, responseBody []byte) error {
	return fmt.Errorf("slack refused to %s: status %d, response: %s", action, statusCode, string(responseBody))
}
