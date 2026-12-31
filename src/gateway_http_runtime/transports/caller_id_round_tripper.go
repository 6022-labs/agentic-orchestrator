package transports

import (
	"net/http"

	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
)

// CallerIdRoundTripper tells the runtime which caller the gateway authenticated for the request's context.
type CallerIdRoundTripper struct {
	next http.RoundTripper
}

func NewCallerIdRoundTripper(next http.RoundTripper) *CallerIdRoundTripper {
	return &CallerIdRoundTripper{next: next}
}

func (t *CallerIdRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	callerId, ok := helpers.CallerIdFromContext(request.Context())
	if !ok {
		return t.next.RoundTrip(request)
	}

	request = request.Clone(request.Context())
	request.Header.Set(helpers.CallerIdHeader, callerId)
	return t.next.RoundTrip(request)
}
