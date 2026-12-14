// Package ingest moves Starships from sources into the catalog store: it lands each source's raw
// payloads (SWAPI's records, each Starship's Wookieepedia article) untouched, then maps them into
// the domain. Mapping reads only landed payloads, so it can be re-run (Remap) after a mapping rule
// changes without fetching again.
package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
	"github.com/aallbrig/developer_town_interview/api/internal/sqlstore"
	"github.com/aallbrig/developer_town_interview/api/internal/swapi"
	"github.com/aallbrig/developer_town_interview/api/internal/wookieepedia"
)

// Source yields raw SWAPI Starship records.
type Source interface {
	FetchRecords(ctx context.Context) ([]swapi.Record, error)
}

// Store is where raw payloads land and the mapped catalog is kept.
type Store interface {
	LandRaw(ctx context.Context, source string, records []sqlstore.RawRecord) (int64, error)
	RawRecords(ctx context.Context) ([]sqlstore.RawRecord, error)
	LatestRunID(ctx context.Context) (int64, error)
	ReplaceCatalog(ctx context.Context, runID int64, starships []core.Starship) error
	RawArticles(ctx context.Context) (map[string]sqlstore.RawArticle, error)
}

// NamedSource is a Source with a name recorded on the ingest run.
type NamedSource struct {
	Source

	Name string
}

// Result summarises an ingest run.
type Result struct {
	RunID         int64
	Source        string
	Records       int
	Starships     int
	Manufacturers int
}

// ErrNoSource is returned when every source failed.
var ErrNoSource = errors.New("no source answered")

// Run fetches from the first source that answers, lands its payloads and maps them.
func Run(ctx context.Context, store Store, log *slog.Logger, sources ...NamedSource) (Result, error) {
	var errs []error
	for _, src := range sources {
		records, err := src.FetchRecords(ctx)
		if err != nil {
			log.WarnContext(ctx, "source failed, trying the next", slog.String("source", src.Name), slog.Any("err", err))
			errs = append(errs, fmt.Errorf("%s: %w", src.Name, err))

			continue
		}
		raw := make([]sqlstore.RawRecord, 0, len(records))
		for _, r := range records {
			raw = append(raw, sqlstore.RawRecord{UID: r.UID, Payload: r.Properties})
		}
		runID, err := store.LandRaw(ctx, src.Name, raw)
		if err != nil {
			return Result{}, fmt.Errorf("land raw: %w", err)
		}
		log.InfoContext(ctx, "landed raw payloads", slog.String("source", src.Name), slog.Int("records", len(raw)))
		res, err := mapLanded(ctx, store, runID)
		if err != nil {
			return Result{}, err
		}
		res.Source = src.Name

		return res, nil
	}

	return Result{}, fmt.Errorf("%w: %w", ErrNoSource, errors.Join(errs...))
}

// Remap maps the already-landed payloads again, without fetching.
func Remap(ctx context.Context, store Store) (Result, error) {
	runID, err := store.LatestRunID(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("find landed run: %w", err)
	}
	res, err := mapLanded(ctx, store, runID)
	if err != nil {
		return Result{}, err
	}
	res.Source = "landed"

	return res, nil
}

func mapLanded(ctx context.Context, store Store, runID int64) (Result, error) {
	raw, err := store.RawRecords(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("read landed payloads: %w", err)
	}
	records := make([]swapi.Record, 0, len(raw))
	for _, r := range raw {
		records = append(records, swapi.Record{UID: r.UID, Properties: r.Payload})
	}
	starships, err := swapi.Map(records)
	if err != nil {
		return Result{}, fmt.Errorf("map: %w", err)
	}
	articles, err := store.RawArticles(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("read landed articles: %w", err)
	}
	for i := range starships {
		if a, ok := articles[starships[i].ID]; ok {
			starships[i].Factions = wookieepedia.Factions(a.Wikitext)
		}
	}
	err = store.ReplaceCatalog(ctx, runID, starships)
	if err != nil {
		return Result{}, fmt.Errorf("replace catalog: %w", err)
	}
	manufacturers := map[core.ManufacturerID]struct{}{}
	for _, s := range starships {
		for _, m := range s.Manufacturers {
			manufacturers[m.ID] = struct{}{}
		}
	}

	return Result{
		RunID: runID, Records: len(raw), Starships: len(starships), Manufacturers: len(manufacturers),
	}, nil
}
