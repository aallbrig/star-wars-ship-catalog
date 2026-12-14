package ingest_test

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/ingest"
	"github.com/aallbrig/developer_town_interview/api/internal/sqlstore"
	"github.com/aallbrig/developer_town_interview/api/internal/swapi"
)

var errDown = errors.New("swapi down")

type downSource struct{}

func (downSource) FetchRecords(context.Context) ([]swapi.Record, error) { return nil, errDown }

var (
	snapshot = ingest.NamedSource{
		Name: "snapshot", Source: swapi.SnapshotFile{Path: "../swapi/testdata/starships.json"},
	}
	down  = ingest.NamedSource{Name: "swapi.tech", Source: downSource{}}
	quiet = slog.New(slog.DiscardHandler)
)

func openStore(t *testing.T) *sqlstore.Store {
	t.Helper()
	store, err := sqlstore.Open(t.Context(), filepath.Join(t.TempDir(), "catalog.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	return store
}

func TestRunLandsAndMaps(t *testing.T) {
	t.Parallel()
	store := openStore(t)
	res, err := ingest.Run(t.Context(), store, quiet, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if res.Source != "snapshot" || res.Records != 36 || res.Starships != 36 || res.Manufacturers != 26 {
		t.Errorf("result = %+v", res)
	}
	starships, err := store.Starships(t.Context())
	if err != nil || len(starships) != 36 {
		t.Errorf("stored starships = %d, %v", len(starships), err)
	}
}

func TestRunFallsBackWhenTheAPIIsDown(t *testing.T) {
	t.Parallel()
	res, err := ingest.Run(t.Context(), openStore(t), quiet, down, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if res.Source != "snapshot" {
		t.Errorf("source = %q, want the snapshot fallback", res.Source)
	}
}

func TestRunFailsWhenEverySourceFails(t *testing.T) {
	t.Parallel()
	_, err := ingest.Run(t.Context(), openStore(t), quiet, down)
	if !errors.Is(err, ingest.ErrNoSource) || !errors.Is(err, errDown) {
		t.Errorf("err = %v, want ErrNoSource wrapping the source's error", err)
	}
}

func TestRemapUsesLandedPayloadsOnly(t *testing.T) {
	t.Parallel()
	store := openStore(t)
	_, err := ingest.Remap(t.Context(), store)
	if err == nil {
		t.Fatal("remap before any ingest must fail")
	}
	first, err := ingest.Run(t.Context(), store, quiet, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	again, err := ingest.Remap(t.Context(), store)
	if err != nil {
		t.Fatal(err)
	}
	if again.RunID != first.RunID || again.Starships != 36 || again.Source != "landed" {
		t.Errorf("remap = %+v, first = %+v", again, first)
	}
}
