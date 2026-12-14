// Command ingest lands SWAPI's Starships in the catalog database and maps them into the domain.
//
//	ingest         fetch swapi.tech (falling back to INGEST_SNAPSHOT), land raw, map, then fetch
//	               articles (for Factions) and pictures from Wookieepedia, and replicas (best effort;
//	               INGEST_ENRICH=off skips all three)
//	ingest remap   map the already-landed payloads again, without fetching
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/aallbrig/developer_town_interview/api/internal/ingest"
	"github.com/aallbrig/developer_town_interview/api/internal/replicas"
	"github.com/aallbrig/developer_town_interview/api/internal/sqlstore"
	"github.com/aallbrig/developer_town_interview/api/internal/swapi"
	"github.com/aallbrig/developer_town_interview/api/internal/wookieepedia"
)

const (
	fetchTimeout  = 30 * time.Second
	enrichTimeout = 2 * time.Minute
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	err := run(context.Background(), log, os.Args[1:])
	if err != nil {
		log.Error("ingest failed", slog.Any("err", err))
		os.Exit(1)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}

func run(ctx context.Context, log *slog.Logger, args []string) error {
	path := env("INGEST_DB", "catalog.db")
	store, err := sqlstore.Open(ctx, path)
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	defer func() { _ = store.Close() }()

	var res ingest.Result
	switch {
	case len(args) == 1 && args[0] == "remap":
		res, err = ingest.Remap(ctx, store)
	case len(args) == 0:
		sources := []ingest.NamedSource{{
			Name:   "swapi.tech",
			Source: swapi.NewClient(env("SWAPI_BASE_URL", swapi.DefaultBaseURL), &http.Client{Timeout: fetchTimeout}),
		}}
		if snapshot := os.Getenv("INGEST_SNAPSHOT"); snapshot != "" {
			sources = append(sources, ingest.NamedSource{Name: "snapshot", Source: swapi.SnapshotFile{Path: snapshot}})
		}
		res, err = ingest.Run(ctx, store, log, sources...)
		if err == nil && os.Getenv("INGEST_ENRICH") != "off" {
			err = enrich(ctx, store, log)
		}
	default:
		return fmt.Errorf("%w: %v (usage: ingest [remap])", errUsage, args)
	}
	if err != nil {
		return fmt.Errorf("ingest: %w", err)
	}
	log.Info("catalog ready",
		slog.String("db", path), slog.String("source", res.Source), slog.Int64("run", res.RunID),
		slog.Int("records", res.Records), slog.Int("starships", res.Starships),
		slog.Int("manufacturers", res.Manufacturers))

	return nil
}

func enrich(ctx context.Context, store *sqlstore.Store, log *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, enrichTimeout)
	defer cancel()
	web := &http.Client{Timeout: fetchTimeout}
	got, err := ingest.Enrich(ctx, store, ingest.Enrichment{
		Wiki:          wookieepedia.NewClient(env("WOOKIEEPEDIA_BASE_URL", wookieepedia.DefaultBaseURL), web),
		Pages:         wookieepedia.Pages,
		Replicas:      replicas.NewClient(web),
		ReplicaModels: replicas.Sources,
	}, log)
	if err != nil {
		return fmt.Errorf("enrich: %w", err)
	}
	log.Info("enriched from Wookieepedia and replica sources",
		slog.Int("articles", got.Articles), slog.Int("pictures", got.Pictures), slog.Int("replicas", got.Replicas))

	return nil
}

var errUsage = errors.New("unexpected arguments")
