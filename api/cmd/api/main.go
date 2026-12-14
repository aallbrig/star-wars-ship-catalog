// Command api serves the Starship catalog's JSON API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
	"github.com/aallbrig/developer_town_interview/api/internal/httpapi"
	"github.com/aallbrig/developer_town_interview/api/internal/memstore"
	"github.com/aallbrig/developer_town_interview/api/internal/oidcauth"
	"github.com/aallbrig/developer_town_interview/api/internal/sqlstore"
	"github.com/aallbrig/developer_town_interview/api/internal/swapi"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if len(os.Args) == 2 && os.Args[1] == "probe" {
		os.Exit(probe())
	}
	err := run(log)
	if err != nil {
		log.Error("api stopped", slog.Any("err", err))
		os.Exit(1)
	}
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}

	return fallback
}

func run(log *slog.Logger) error {
	repo, err := openRepository()
	if err != nil {
		return err
	}
	auth, err := authenticator(log)
	if err != nil {
		return err
	}
	handler, err := httpapi.NewHandler(httpapi.NewServer(repo, repo, log), auth, log)
	if err != nil {
		return fmt.Errorf("build handler: %w", err)
	}
	srv := &http.Server{
		Addr:              env("API_ADDR", ":8081"),
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errs := make(chan error, 1)
	go func() { errs <- srv.ListenAndServe() }()
	log.Info("api listening", slog.String("addr", srv.Addr))
	select {
	case err := <-errs:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("listen: %w", err)
		}

		return nil
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	err = srv.Shutdown(shutdownCtx)
	if err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	return nil
}

// probe exits 0 when the local API reports healthy; container images have no curl.
func probe() int {
	addr := env("API_ADDR", ":8081")
	ctx, cancel := context.WithTimeout(context.Background(), readHeaderTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1"+portOf(addr)+"/api/health", http.NoBody)
	if err != nil {
		return 1
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 1
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}

	return 0
}

func portOf(addr string) string {
	if i := strings.LastIndex(addr, ":"); i >= 0 {
		return addr[i:]
	}

	return ":" + addr
}

// catalogStore is what the API reads: Starships and their pictures.
type catalogStore interface {
	core.StarshipRepository
	core.PictureRepository
}

// openRepository opens the ingested catalog read-only (API_DB) or, for development without an
// ingest run, maps a saved SWAPI snapshot into memory (API_SNAPSHOT).
func openRepository() (catalogStore, error) {
	if db := os.Getenv("API_DB"); db != "" {
		store, err := sqlstore.OpenReadOnly(context.Background(), db)
		if err != nil {
			return nil, fmt.Errorf("open catalog: %w", err)
		}

		return store, nil
	}
	path := env("API_SNAPSHOT", "internal/swapi/testdata/starships.json")
	f, err := os.Open(path) //nolint:gosec // operator-supplied path
	if err != nil {
		return nil, fmt.Errorf("open snapshot: %w", err)
	}
	defer func() { _ = f.Close() }()
	records, err := swapi.DecodeSnapshot(f)
	if err != nil {
		return nil, fmt.Errorf("read snapshot: %w", err)
	}
	starships, err := swapi.Map(records)
	if err != nil {
		return nil, fmt.Errorf("map snapshot: %w", err)
	}

	return memstore.New(starships), nil
}

// authenticator picks how requests are authenticated (API_AUTH).
func authenticator(log *slog.Logger) (httpapi.Authenticator, error) {
	switch mode := env("API_AUTH", ""); mode {
	case "oidc":
		issuer, jwks, client := os.Getenv("OIDC_ISSUER"), os.Getenv("OIDC_JWKS_URL"), os.Getenv("OIDC_CLIENT_ID")
		if issuer == "" || jwks == "" || client == "" {
			return nil, fmt.Errorf("%w: OIDC_ISSUER, OIDC_JWKS_URL and OIDC_CLIENT_ID are required", errAuthMode)
		}
		log.Info("authenticating with OIDC ID tokens", slog.String("issuer", issuer))

		return oidcauth.New(context.Background(), issuer, jwks, client), nil
	case "insecure-dev":
		log.Warn("API_AUTH=insecure-dev: every request is the demo user; never use outside development")

		return httpapi.DevAuthenticator{User: httpapi.Principal{
			Email: "luke@rebellion.example", Name: "Luke Skywalker",
		}}, nil
	default:
		return nil, fmt.Errorf("%w: API_AUTH=%q", errAuthMode, mode)
	}
}

var errAuthMode = errors.New("unsupported authentication mode")
