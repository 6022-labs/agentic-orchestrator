package use_cases_test

// unitOfWorkCtxKey marks the scope's context, so a write outside it fails its expectation.
type unitOfWorkCtxKey struct{}
