package services_test

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/gateway/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/settings"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/6022-labs/agentic-orchestrator/tests/gateway_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenResolvingCallerBySignatureTestingSuite struct {
	sut *services.SignatureCallerResolver

	mockSignedRequestMessageBuilder *interfaces_mocks.MockSignedRequestMessageBuilderInterface
	mockSignatureVerifier           *interfaces_mocks.MockSignatureVerifierInterface
	mockCacheStorage                *interfaces_mocks.MockCacheStorageInterface
}

func WhenResolvingCallerBySignatureBeforeEach(t *testing.T) *WhenResolvingCallerBySignatureTestingSuite {
	mockController := gomock.NewController(t)

	mockSignedRequestMessageBuilder := interfaces_mocks.NewMockSignedRequestMessageBuilderInterface(mockController)
	mockSignatureVerifier := interfaces_mocks.NewMockSignatureVerifierInterface(mockController)
	mockCacheStorage := interfaces_mocks.NewMockCacheStorageInterface(mockController)

	sut := services.NewSignatureCallerResolver(
		&settings.SiweSettings{SignedRequestMaxAgeSeconds: 60},
		mockSignedRequestMessageBuilder,
		mockSignatureVerifier,
		mockCacheStorage,
	)

	return &WhenResolvingCallerBySignatureTestingSuite{
		sut: sut,

		mockSignedRequestMessageBuilder: mockSignedRequestMessageBuilder,
		mockSignatureVerifier:           mockSignatureVerifier,
		mockCacheStorage:                mockCacheStorage,
	}
}

func generateSignedCredentials(signedAt time.Time) *interfaces.CallerCredentials {
	headers := map[string]string{
		"X-Agentic-Orchestrator-Timestamp": strconv.FormatInt(signedAt.Unix(), 10),
		"X-Agentic-Orchestrator-Nonce":     "0123456789abcdef",
		"X-Agentic-Orchestrator-Signature": "0x" + strings.Repeat("ab", 65),
	}

	return &interfaces.CallerCredentials{
		Method: "GET",
		Path:   "/agents",
		Query:  "page=2",
		Header: func(name string) string { return headers[name] },
	}
}

func TestWhenResolvingCallerBySignature(t *testing.T) {
	t.Parallel()

	signedMessage := "6022 orchestrator signed request ..."

	t.Run("Given the credentials have no signature header", func(t *testing.T) {
		t.Parallel()

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			credentials := &interfaces.CallerCredentials{Header: func(string) string { return "" }}

			caller, err := suite.sut.Resolve(context.Background(), credentials)

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given the credentials are on a channel webhook", func(t *testing.T) {
		t.Parallel()

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			credentials := generateSignedCredentials(time.Now())
			credentials.Channel = enums.BridgePlatformSlack

			caller, err := suite.sut.Resolve(context.Background(), credentials)

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given a timestamp that is not a number", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on timestamp", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			credentials := generateSignedCredentials(time.Now())
			credentials.Header = func(name string) string {
				return map[string]string{
					"X-Agentic-Orchestrator-Timestamp": "yesterday",
					"X-Agentic-Orchestrator-Nonce":     "0123456789abcdef",
					"X-Agentic-Orchestrator-Signature": "0x" + strings.Repeat("ab", 65),
				}[name]
			}

			_, err := suite.sut.Resolve(context.Background(), credentials)

			var validationErr *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "timestamp", validationErr.Field)
		})
	})

	t.Run("Given a non-positive timestamp", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on timestamp", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			credentials := generateSignedCredentials(time.Now())
			credentials.Header = func(name string) string {
				return map[string]string{
					"X-Agentic-Orchestrator-Timestamp": "0",
					"X-Agentic-Orchestrator-Nonce":     "0123456789abcdef",
					"X-Agentic-Orchestrator-Signature": "0x" + strings.Repeat("ab", 65),
				}[name]
			}

			_, err := suite.sut.Resolve(context.Background(), credentials)

			var validationErr *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "timestamp", validationErr.Field)
		})
	})

	t.Run("Given a nonce shorter than 16 characters", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on nonce", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			credentials := generateSignedCredentials(time.Now())
			credentials.Header = func(name string) string {
				return map[string]string{
					"X-Agentic-Orchestrator-Timestamp": strconv.FormatInt(time.Now().Unix(), 10),
					"X-Agentic-Orchestrator-Nonce":     "0123456789abcde",
					"X-Agentic-Orchestrator-Signature": "0x" + strings.Repeat("ab", 65),
				}[name]
			}

			_, err := suite.sut.Resolve(context.Background(), credentials)

			var validationErr *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "nonce", validationErr.Field)
		})
	})

	t.Run("Given a nonce with a separator character", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on nonce", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			credentials := generateSignedCredentials(time.Now())
			credentials.Header = func(name string) string {
				return map[string]string{
					"X-Agentic-Orchestrator-Timestamp": strconv.FormatInt(time.Now().Unix(), 10),
					"X-Agentic-Orchestrator-Nonce":     "0123456789abcdef/x",
					"X-Agentic-Orchestrator-Signature": "0x" + strings.Repeat("ab", 65),
				}[name]
			}

			_, err := suite.sut.Resolve(context.Background(), credentials)

			var validationErr *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "nonce", validationErr.Field)
		})
	})

	t.Run("Given a signature that is not 65 bytes of hex", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on signature", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			credentials := generateSignedCredentials(time.Now())
			credentials.Header = func(name string) string {
				return map[string]string{
					"X-Agentic-Orchestrator-Timestamp": strconv.FormatInt(time.Now().Unix(), 10),
					"X-Agentic-Orchestrator-Nonce":     "0123456789abcdef",
					"X-Agentic-Orchestrator-Signature": "0xabcd",
				}[name]
			}

			_, err := suite.sut.Resolve(context.Background(), credentials)

			var validationErr *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "signature", validationErr.Field)
		})
	})

	t.Run("Given headers with surrounding whitespace", func(t *testing.T) {
		t.Parallel()

		signedAt := time.Now()
		credentials := generateSignedCredentials(signedAt)
		credentials.Header = func(name string) string {
			return map[string]string{
				"X-Agentic-Orchestrator-Timestamp": " " + strconv.FormatInt(signedAt.Unix(), 10) + " ",
				"X-Agentic-Orchestrator-Nonce":     " 0123456789abcdef ",
				"X-Agentic-Orchestrator-Signature": " 0x" + strings.Repeat("ab", 65) + " ",
			}[name]
		}
		initSuite := func(suite *WhenResolvingCallerBySignatureTestingSuite) {
			suite.mockSignedRequestMessageBuilder.EXPECT().
				Build("GET", "/agents", "page=2", signedAt.Unix(), "0123456789abcdef", gomock.Nil()).
				Return(signedMessage).
				Times(1)
			suite.mockSignatureVerifier.EXPECT().
				Recover(signedMessage, "0x"+strings.Repeat("ab", 65)).
				Return(common_tests.RandomEthAddress(), nil).
				Times(1)
			suite.mockCacheStorage.EXPECT().
				StoreIfAbsent(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(true, nil).
				Times(1)
		}

		t.Run("Should trim them before using them", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Resolve(context.Background(), credentials)

			assert.NoError(t, err)
		})
	})

	t.Run("Given a timestamp older than the allowed window", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			credentials := generateSignedCredentials(time.Now().Add(-2 * time.Minute))

			_, err := suite.sut.Resolve(context.Background(), credentials)

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "signed_request_expired", unauthorizedErr.Code)
		})
	})

	t.Run("Given a timestamp further in the future than the allowed window", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			credentials := generateSignedCredentials(time.Now().Add(2 * time.Minute))

			_, err := suite.sut.Resolve(context.Background(), credentials)

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "signed_request_expired", unauthorizedErr.Code)
		})
	})

	t.Run("Given the signature cannot be recovered", func(t *testing.T) {
		t.Parallel()

		credentials := generateSignedCredentials(time.Now())
		initSuite := func(suite *WhenResolvingCallerBySignatureTestingSuite) {
			suite.mockSignedRequestMessageBuilder.EXPECT().
				Build(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(signedMessage).
				Times(1)
			suite.mockSignatureVerifier.EXPECT().
				Recover(signedMessage, credentials.Header("X-Agentic-Orchestrator-Signature")).
				Return(common_tests.RandomEthAddress(), assert.AnError).
				Times(1)
		}

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Resolve(context.Background(), credentials)

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "signature_invalid", unauthorizedErr.Code)
		})
	})

	t.Run("Given the nonce store fails", func(t *testing.T) {
		t.Parallel()

		credentials := generateSignedCredentials(time.Now())
		wallet := common_tests.RandomEthAddress()
		initSuite := func(suite *WhenResolvingCallerBySignatureTestingSuite) {
			suite.mockSignedRequestMessageBuilder.EXPECT().
				Build(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(signedMessage).
				Times(1)
			suite.mockSignatureVerifier.EXPECT().
				Recover(signedMessage, gomock.Any()).
				Return(wallet, nil).
				Times(1)
			suite.mockCacheStorage.EXPECT().
				StoreIfAbsent(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(false, assert.AnError).
				Times(1)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Resolve(context.Background(), credentials)

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given the nonce was already used", func(t *testing.T) {
		t.Parallel()

		credentials := generateSignedCredentials(time.Now())
		wallet := common_tests.RandomEthAddress()
		initSuite := func(suite *WhenResolvingCallerBySignatureTestingSuite) {
			suite.mockSignedRequestMessageBuilder.EXPECT().
				Build(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(signedMessage).
				Times(1)
			suite.mockSignatureVerifier.EXPECT().
				Recover(signedMessage, gomock.Any()).
				Return(wallet, nil).
				Times(1)
			suite.mockCacheStorage.EXPECT().
				StoreIfAbsent(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(false, nil).
				Times(1)
		}

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Resolve(context.Background(), credentials)

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "nonce_already_used", unauthorizedErr.Code)
		})
	})

	t.Run("Given a fresh signed request", func(t *testing.T) {
		t.Parallel()

		signedAt := time.Now()
		credentials := generateSignedCredentials(signedAt)
		credentials.Body = []byte(`{"a":1}`)
		wallet := common_tests.RandomEthAddress()
		initSuite := func(suite *WhenResolvingCallerBySignatureTestingSuite) {
			suite.mockSignatureVerifier.EXPECT().
				Recover(signedMessage, gomock.Any()).
				Return(wallet, nil).
				Times(1)
		}
		expectAnyBuild := func(suite *WhenResolvingCallerBySignatureTestingSuite) {
			suite.mockSignedRequestMessageBuilder.EXPECT().
				Build(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(signedMessage).
				Times(1)
		}
		expectStored := func(suite *WhenResolvingCallerBySignatureTestingSuite) {
			suite.mockCacheStorage.EXPECT().
				StoreIfAbsent(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(true, nil).
				Times(1)
		}

		t.Run("Should build the message from the request", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			initSuite(suite)
			expectStored(suite)
			suite.mockSignedRequestMessageBuilder.EXPECT().
				Build("GET", "/agents", "page=2", signedAt.Unix(), "0123456789abcdef", []byte(`{"a":1}`)).
				Return(signedMessage).
				Times(1)

			_, err := suite.sut.Resolve(context.Background(), credentials)

			assert.NoError(t, err)
		})

		t.Run("Should store the nonce for twice the window", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			initSuite(suite)
			expectAnyBuild(suite)
			suite.mockCacheStorage.EXPECT().
				StoreIfAbsent(
					gomock.Any(),
					"auth/signed-requests/"+strings.ToLower(wallet.Hex())+"/0123456789abcdef",
					gomock.Any(),
					2*time.Minute,
				).
				Return(true, nil).
				Times(1)

			_, err := suite.sut.Resolve(context.Background(), credentials)

			assert.NoError(t, err)
		})

		t.Run("Should return the signer wallet labelled as a signature caller", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySignatureBeforeEach(t)
			initSuite(suite)
			expectAnyBuild(suite)
			expectStored(suite)

			caller, err := suite.sut.Resolve(context.Background(), credentials)

			assert.NoError(t, err)
			if assert.NotNil(t, caller) {
				assert.Equal(t, wallet.Hex(), caller.Id)
				assert.Equal(t, metrics_interfaces.AuthMethodSignature, caller.Method)
			}
		})
	})
}
