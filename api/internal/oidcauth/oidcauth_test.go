package oidcauth_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"

	"github.com/aallbrig/developer_town_interview/api/internal/httpapi"
	"github.com/aallbrig/developer_town_interview/api/internal/oidcauth"
)

const (
	issuer = "http://localhost:8080/dex"
	client = "starship-catalog"
)

type tokenClaims struct {
	Issuer   string `json:"iss"`
	Audience string `json:"aud"`
	Subject  string `json:"sub"`
	Expiry   int64  `json:"exp"`
	IssuedAt int64  `json:"iat"`
	Email    string `json:"email"`
	Name     string `json:"name"`
}

func validClaims() tokenClaims {
	now := time.Now()

	return tokenClaims{
		Issuer: issuer, Audience: client, Subject: "luke",
		Expiry: now.Add(time.Hour).Unix(), IssuedAt: now.Unix(),
		Email: "luke@rebellion.example", Name: "Luke Skywalker",
	}
}

func sign(t *testing.T, key *rsa.PrivateKey, c tokenClaims) string {
	t.Helper()
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := signer.Sign(payload)
	if err != nil {
		t.Fatal(err)
	}
	token, err := signed.CompactSerialize()
	if err != nil {
		t.Fatal(err)
	}

	return token
}

func newKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	return key
}

func authenticate(t *testing.T, trusted *rsa.PrivateKey, header string) (httpapi.Principal, error) {
	t.Helper()
	keys := &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{trusted.Public()}}
	auth := oidcauth.NewWithKeySet(issuer, keys, client)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/me", http.NoBody)
	if header != "" {
		req.Header.Set("Authorization", header)
	}

	return auth.Authenticate(req)
}

func TestAuthenticateValidToken(t *testing.T) {
	t.Parallel()
	key := newKey(t)
	user, err := authenticate(t, key, "Bearer "+sign(t, key, validClaims()))
	if err != nil {
		t.Fatal(err)
	}
	if user.Email != "luke@rebellion.example" || user.Name != "Luke Skywalker" {
		t.Errorf("user = %+v", user)
	}
}

func TestAuthenticateFallsBackToEmailForName(t *testing.T) {
	t.Parallel()
	key := newKey(t)
	c := validClaims()
	c.Name = ""
	user, err := authenticate(t, key, "Bearer "+sign(t, key, c))
	if err != nil {
		t.Fatal(err)
	}
	if user.Name != c.Email {
		t.Errorf("name = %q, want the email", user.Name)
	}
}

func TestAuthenticateRejects(t *testing.T) {
	t.Parallel()
	trusted := newKey(t)
	stranger := newKey(t)
	expired := validClaims()
	expired.Expiry = time.Now().Add(-time.Minute).Unix()
	otherIssuer := validClaims()
	otherIssuer.Issuer = "http://evil.example/dex"
	otherAudience := validClaims()
	otherAudience.Audience = "someone-else"
	cases := map[string]string{
		"no header":      "",
		"not bearer":     "Basic bHVrZTp1c2V0aGVmb3JjZQ==",
		"empty bearer":   "Bearer ",
		"garbage":        "Bearer not-a-jwt",
		"untrusted key":  "Bearer " + sign(t, stranger, validClaims()),
		"expired":        "Bearer " + sign(t, trusted, expired),
		"other issuer":   "Bearer " + sign(t, trusted, otherIssuer),
		"other audience": "Bearer " + sign(t, trusted, otherAudience),
	}
	for name, header := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := authenticate(t, trusted, header)
			if !errors.Is(err, httpapi.ErrUnauthenticated) {
				t.Errorf("err = %v, want ErrUnauthenticated", err)
			}
		})
	}
}
