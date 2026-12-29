package clients

import (
	"context"

	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	cb_errors "github.com/6022-labs/agentic-orchestrator/agent-swarm/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/agent-swarm/src/conversation_broker_http_remote_agent/models"
	"github.com/6022-labs/agentic-orchestrator/agent-swarm/src/conversation_broker_http_remote_agent/settings"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

const (
	WELL_KNOWN_6022_PATH  = "/.well-known/6022"
	PaymentRequiredHeader = "PAYMENT-REQUIRED"
	wellKnown6022Protocol = "6022"
)

// RemoteAgentClientInterface is pure transport
type RemoteAgentClientInterface interface {
	// GetWellKnownCard also returns the body verbatim — signature verification runs over those bytes.
	GetWellKnownCard(ctx context.Context, agentUrl string) (*models.ExternalWellKnownAgent6022, []byte, error)
	CreateResponse(
		ctx context.Context,
		endpointUrl, ensDomain string,
		request *models.ExternalCreateResponseRequest,
		headers *models.ExternalRequestHeaders,
	) (*models.ExternalResponse, error)
	CreateChatCompletion(
		ctx context.Context,
		endpointUrl, ensDomain string,
		request *models.ExternalChatCompletionRequest,
		headers *models.ExternalRequestHeaders,
	) (*models.ExternalChatCompletionResponse, error)
}

type RemoteAgentClient struct {
	logger              *zap.Logger
	httpClient          *http.Client
	wellKnownHttpClient *http.Client
	remoteAgentSettings *settings.RemoteAgentSettings
}

type NewRemoteAgentClientParams struct {
	dig.In

	Logger              *zap.Logger
	HttpClient          *http.Client `name:"agent-node-http-client"`
	WellKnownHttpClient *http.Client `name:"agent-node-well-known-http-client"`
	RemoteAgentSettings *settings.RemoteAgentSettings
}

func NewRemoteAgentClient(params NewRemoteAgentClientParams) *RemoteAgentClient {
	return &RemoteAgentClient{
		logger:              params.Logger,
		httpClient:          params.HttpClient,
		wellKnownHttpClient: params.WellKnownHttpClient,
		remoteAgentSettings: params.RemoteAgentSettings,
	}
}

func (client *RemoteAgentClient) GetWellKnownCard(
	ctx context.Context,
	agentUrl string,
) (*models.ExternalWellKnownAgent6022, []byte, error) {
	url := strings.TrimRight(agentUrl, "/") + WELL_KNOWN_6022_PATH

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to build request: %w", err)
	}

	httpResponse, err := client.wellKnownHttpClient.Do(httpRequest)
	if err != nil {
		return nil, nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer httpResponse.Body.Close()

	body, err := io.ReadAll(client.cappedBody(httpResponse))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read 6022 card: %w", client.nameOversize(err))
	}

	if httpResponse.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("unexpected status code: %d, response: %s", httpResponse.StatusCode, string(body))
	}

	var card models.ExternalWellKnownAgent6022
	if err := json.Unmarshal(body, &card); err != nil {
		return nil, nil, fmt.Errorf("failed to decode 6022 card: %w", err)
	}

	if card.Protocol != wellKnown6022Protocol {
		return nil, nil, fmt.Errorf("unexpected protocol %q in 6022 card", card.Protocol)
	}

	return &card, body, nil
}

func (client *RemoteAgentClient) CreateResponse(
	ctx context.Context,
	endpointUrl, ensDomain string,
	request *models.ExternalCreateResponseRequest,
	headers *models.ExternalRequestHeaders,
) (*models.ExternalResponse, error) {
	var response models.ExternalResponse
	if err := client.post(ctx, endpointUrl, ensDomain, headers, request, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *RemoteAgentClient) CreateChatCompletion(
	ctx context.Context,
	endpointUrl, ensDomain string,
	request *models.ExternalChatCompletionRequest,
	headers *models.ExternalRequestHeaders,
) (*models.ExternalChatCompletionResponse, error) {
	var response models.ExternalChatCompletionResponse
	if err := client.post(ctx, endpointUrl, ensDomain, headers, request, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

// setRequestHeaders maps every non-empty `header`-tagged field to its HTTP header.
func (client *RemoteAgentClient) setRequestHeaders(httpRequest *http.Request, headers *models.ExternalRequestHeaders) {
	if headers == nil {
		return
	}

	value := reflect.ValueOf(*headers)
	for i := range value.NumField() {
		headerName := value.Type().Field(i).Tag.Get("header")
		if headerName == "" {
			continue
		}
		if headerValue, ok := value.Field(i).Interface().(string); ok && headerValue != "" {
			httpRequest.Header.Set(headerName, headerValue)
		}
	}
}

func (client *RemoteAgentClient) post(
	ctx context.Context,
	url, ensDomain string,
	headers *models.ExternalRequestHeaders,
	requestBody, responseBody any,
) error {
	payload, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create HTTP request: %w", err)
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	client.setRequestHeaders(httpRequest, headers)

	httpResponse, err := client.httpClient.Do(httpRequest)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer httpResponse.Body.Close()

	if httpResponse.StatusCode == http.StatusPaymentRequired {
		return cb_errors.NewPaymentRequiredError(ensDomain, httpResponse.Header.Get(PaymentRequiredHeader))
	}

	responseReader := client.cappedBody(httpResponse)
	if httpResponse.StatusCode != http.StatusOK {
		// An unreadable error body must not hide the status.
		body, _ := io.ReadAll(responseReader)

		switch httpResponse.StatusCode {
		case http.StatusTooManyRequests,
			http.StatusBadGateway,
			http.StatusServiceUnavailable,
			http.StatusGatewayTimeout:
			return cb_errors.NewRemoteAgentUnavailableError(
				ensDomain,
				httpResponse.StatusCode,
				client.retryAfter(httpResponse.Header),
				string(body),
			)
		}

		return fmt.Errorf("unexpected status code: %d, response: %s", httpResponse.StatusCode, string(body))
	}

	if err := json.NewDecoder(responseReader).Decode(responseBody); err != nil {
		return fmt.Errorf("failed to decode response: %w", client.nameOversize(err))
	}

	return nil
}

func (client *RemoteAgentClient) cappedBody(httpResponse *http.Response) io.Reader {
	return http.MaxBytesReader(nil, httpResponse.Body, client.remoteAgentSettings.MaxResponseBytes)
}

// nameOversize replaces the standard error, which blames the request body.
func (client *RemoteAgentClient) nameOversize(err error) error {
	var oversize *http.MaxBytesError
	if errors.As(err, &oversize) {
		return fmt.Errorf("response exceeds the %d byte limit", oversize.Limit)
	}
	return err
}

// retryAfter reads both forms, seconds and HTTP date; 0 when absent, invalid or past.
func (client *RemoteAgentClient) retryAfter(header http.Header) time.Duration {
	value := header.Get("Retry-After")

	// Out of range still parses to the highest value, so a huge delay never passes for an absent one.
	seconds, err := strconv.ParseUint(value, 10, 16)
	if err == nil || errors.Is(err, strconv.ErrRange) {
		return time.Duration(seconds) * time.Second
	}

	date, err := http.ParseTime(value)
	if err != nil {
		return 0
	}
	return max(time.Until(date), 0)
}
