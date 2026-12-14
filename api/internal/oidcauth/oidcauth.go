// Package oidcauth authenticates API requests by verifying the OIDC ID token the gateway forwards
// as a bearer token. The API checks the signature, issuer, audience and expiry itself rather than
// trusting that a request came through the gateway.
package oidcauth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"

	"github.com/aallbrig/developer_town_interview/api/internal/httpapi"
)

// ErrNoBearer is returned when a request has no bearer token.
var ErrNoBearer = errors.New("no bearer token")

// Authenticator verifies ID tokens from one issuer for one client.
type Authenticator struct {
	verifier *oidc.IDTokenVerifier
}

var _ httpapi.Authenticator = Authenticator{}

// New returns an Authenticator that fetches signing keys from jwksURL and accepts tokens whose
// issuer is issuer and whose audience includes clientID.
func New(ctx context.Context, issuer, jwksURL, clientID string) Authenticator {
	keys := oidc.NewRemoteKeySet(ctx, jwksURL)

	return Authenticator{verifier: oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: clientID})}
}

// NewWithKeySet is New with a caller-supplied key set, for tests.
func NewWithKeySet(issuer string, keys oidc.KeySet, clientID string) Authenticator {
	return Authenticator{verifier: oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: clientID})}
}

type claims struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// Authenticate verifies the request's bearer ID token and returns its user.
func (a Authenticator) Authenticate(r *http.Request) (httpapi.Principal, error) {
	scheme, raw, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "bearer") || raw == "" {
		return httpapi.Principal{}, fmt.Errorf("%w: %w", httpapi.ErrUnauthenticated, ErrNoBearer)
	}
	token, err := a.verifier.Verify(r.Context(), raw)
	if err != nil {
		return httpapi.Principal{}, fmt.Errorf("%w: %w", httpapi.ErrUnauthenticated, err)
	}
	var c claims
	err = token.Claims(&c)
	if err != nil {
		return httpapi.Principal{}, fmt.Errorf("%w: read claims: %w", httpapi.ErrUnauthenticated, err)
	}
	name := c.Name
	if name == "" {
		name = c.Email
	}

	return httpapi.Principal{Email: c.Email, Name: name}, nil
}
