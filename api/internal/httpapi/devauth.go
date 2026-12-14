package httpapi

import "net/http"

// DevAuthenticator treats every request as one fixed user. It exists for local development and
// tests without an identity provider and must never be the production authenticator.
type DevAuthenticator struct {
	User Principal
}

// Authenticate always succeeds as the fixed user.
func (d DevAuthenticator) Authenticate(*http.Request) (Principal, error) {
	return d.User, nil
}
