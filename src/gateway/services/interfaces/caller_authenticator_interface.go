package interfaces

import "context"

// CallerAuthenticatorInterface proves who sent a request, whatever the credential.
type CallerAuthenticatorInterface interface {
	// Authenticate fails Unauthorized when no resolver proves the caller, and records the auth decision.
	Authenticate(ctx context.Context, credentials *CallerCredentials) (*ResolvedCaller, error)
}
