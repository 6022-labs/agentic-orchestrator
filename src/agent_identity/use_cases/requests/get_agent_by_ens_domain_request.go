package requests

import "strings"

type GetAgentByEnsDomainRequest struct {
	EnsDomain string
}

// Sanitize lowercases the domain so it matches the stored rows: a remote agent may write it in any case.
func (r *GetAgentByEnsDomainRequest) Sanitize() {
	r.EnsDomain = strings.ToLower(strings.TrimSpace(r.EnsDomain))
}
