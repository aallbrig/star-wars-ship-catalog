package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"
)

// BasePath is where the API is mounted, matching the contract's server URL.
const BasePath = "/api"

// ErrUnauthenticated is returned by an Authenticator when a request carries no valid user.
var ErrUnauthenticated = errors.New("unauthenticated")

// Principal is the authenticated person making a request.
type Principal struct {
	Email string
	Name  string
}

// Authenticator identifies the user making a request.
type Authenticator interface {
	Authenticate(r *http.Request) (Principal, error)
}

type userKey struct{}

// WithUser returns ctx carrying user.
func WithUser(ctx context.Context, user Principal) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}

// UserFrom returns the user the authentication middleware attached, if any.
func UserFrom(ctx context.Context) (Principal, bool) {
	user, ok := ctx.Value(userKey{}).(Principal)

	return user, ok
}

// NewHandler wires the generated routes behind authentication, request validation against the
// contract, and JSON problem responses for every error, including unknown routes.
func NewHandler(server Server, auth Authenticator, log *slog.Logger) (http.Handler, error) {
	spec, err := GetSwagger()
	if err != nil {
		return nil, fmt.Errorf("load embedded contract: %w", err)
	}
	public := publicPaths(spec.Paths.Map())
	spec.Servers = nil
	validate := nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{
		Options: openapi3filter.Options{
			// Authentication is the middleware below; the validator checks shape only.
			AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
		},
		Prefix:                BasePath,
		DoNotValidateServers:  true,
		SilenceServersWarning: true,
		ErrorHandlerWithOpts: func(
			_ context.Context, err error, w http.ResponseWriter, _ *http.Request,
			opts nethttpmiddleware.ErrorHandlerOpts,
		) {
			// The validator appends the whole schema; the first line says what is wrong.
			detail, _, _ := strings.Cut(err.Error(), "\n")
			writeProblem(w, problem(opts.StatusCode, http.StatusText(opts.StatusCode), detail))
		},
	})
	strict := NewStrictHandlerWithOptions(server, nil, StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			writeProblem(w, problem(http.StatusBadRequest, "Bad Request", err.Error()))
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			log.ErrorContext(r.Context(), "response failed", slog.Any("err", err))
			writeProblem(w, problem(http.StatusInternalServerError, "Internal Server Error", ""))
		},
	})
	routes := HandlerWithOptions(strict, StdHTTPServerOptions{
		BaseURL:    BasePath,
		BaseRouter: http.NewServeMux(),
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			writeProblem(w, problem(http.StatusBadRequest, "Bad Request", err.Error()))
		},
	})

	return logRequests(log, authenticate(auth, public, validate(routes))), nil
}

// publicPaths lists "METHOD /api/path" for operations whose security is explicitly empty.
func publicPaths(paths map[string]*openapi3.PathItem) map[string]struct{} {
	public := make(map[string]struct{})
	for path, item := range paths {
		for method, op := range item.Operations() {
			if op.Security != nil && len(*op.Security) == 0 {
				public[strings.ToUpper(method)+" "+BasePath+path] = struct{}{}
			}
		}
	}

	return public
}

func authenticate(auth Authenticator, public map[string]struct{}, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := public[r.Method+" "+r.URL.Path]; ok {
			next.ServeHTTP(w, r)

			return
		}
		user, err := auth.Authenticate(r)
		if err != nil {
			writeProblem(w, problem(http.StatusUnauthorized, "Unauthorized", "Sign in to continue."))

			return
		}
		next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
	})
}

type statusRecorder struct {
	http.ResponseWriter

	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// apiPolicy forbids anything an API response could do if opened as a page (a picture, say): no
// scripts, no subresources, no framing, sandboxed.
const apiPolicy = "default-src 'none'; frame-ancestors 'none'; sandbox"

func logRequests(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		w.Header().Set("Content-Security-Policy", apiPolicy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.InfoContext(r.Context(), "request",
			slog.String("method", r.Method), slog.String("path", r.URL.Path),
			slog.Int("status", rec.status), slog.Duration("duration", time.Since(start)))
	})
}

func writeProblem(w http.ResponseWriter, p Problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(int(p.Status))
	_ = json.NewEncoder(w).Encode(p) //nolint:errchkjson // the status line is already sent
}
