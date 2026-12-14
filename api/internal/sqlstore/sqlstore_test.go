package sqlstore_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
	"github.com/aallbrig/developer_town_interview/api/internal/sqlstore"
)

func openTemp(t *testing.T) (*sqlstore.Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "catalog.db")
	store, err := sqlstore.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	return store, path
}

var fleet = []core.Starship{
	{
		ID: "15", Name: "Executor", Model: "Executor-class", Class: "Star dreadnought",
		ManufacturerCredit: "Kuat Drive Yards, Fondor Shipyards",
		Manufacturers:      core.ParseManufacturerCredit("Kuat Drive Yards, Fondor Shipyards"),
		Crew:               &core.Range{Min: 279144, Max: 279144},
		Factions:           []core.Faction{{ID: "galactic-empire", Name: "Galactic Empire"}},
		Passengers:         &core.Range{Min: 38000, Max: 38000},
		CostInCredits:      new(int64(1143350000)), LengthMeters: new(19000.0), HyperdriveRating: new(2.0),
	},
	{
		ID: "2", Name: "CR90 corvette", Model: "CR90", Class: "Corvette",
		ManufacturerCredit: "Corellian Engineering Corporation",
		Manufacturers:      core.ParseManufacturerCredit("Corellian Engineering Corporation"),
		Crew:               &core.Range{Min: 30, Max: 165},
	},
}

func TestLandRawThenReadBack(t *testing.T) {
	t.Parallel()
	store, _ := openTemp(t)
	_, err := store.RawRecords(t.Context())
	if !errors.Is(err, sqlstore.ErrEmpty) {
		t.Fatalf("empty store: err = %v, want ErrEmpty", err)
	}
	raw := []sqlstore.RawRecord{{UID: "2", Payload: []byte(`{"name":"CR90"}`)}}
	runID, err := store.LandRaw(t.Context(), "test", raw)
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.RawRecords(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || string(got[0].Payload) != `{"name":"CR90"}` {
		t.Errorf("raw = %+v", got)
	}
	latest, err := store.LatestRunID(t.Context())
	if err != nil || latest != runID {
		t.Errorf("latest = %d, %v; want %d", latest, err, runID)
	}
}

func TestLandRawRejectsInvalidJSON(t *testing.T) {
	t.Parallel()
	store, _ := openTemp(t)
	_, err := store.LandRaw(t.Context(), "test", []sqlstore.RawRecord{{UID: "1", Payload: []byte(`{`)}})
	if err == nil {
		t.Error("want the json_valid check to reject a truncated payload")
	}
}

func TestCatalogRoundTripsThroughReadOnly(t *testing.T) {
	t.Parallel()
	store, path := openTemp(t)
	runID, err := store.LandRaw(t.Context(), "test", nil)
	if err != nil {
		t.Fatal(err)
	}
	err = store.ReplaceCatalog(t.Context(), runID, fleet)
	if err != nil {
		t.Fatal(err)
	}
	ro, err := sqlstore.OpenReadOnly(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ro.Close() })
	got, err := ro.Starships(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := []core.Starship{fleet[0], fleet[1]} // ordered by id: "15" < "2"
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip:\n got %+v\nwant %+v", got, want)
	}
	_, err = ro.LandRaw(t.Context(), "test", nil)
	if err == nil {
		t.Error("a read-only store must refuse writes")
	}
}

func TestReplaceCatalogReplaces(t *testing.T) {
	t.Parallel()
	store, _ := openTemp(t)
	runID, err := store.LandRaw(t.Context(), "test", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, catalog := range [][]core.Starship{fleet, fleet[1:]} {
		err = store.ReplaceCatalog(t.Context(), runID, catalog)
		if err != nil {
			t.Fatal(err)
		}
	}
	got, err := store.Starships(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "2" {
		t.Errorf("after replace: %+v", got)
	}
}

func TestOpenReadOnlyMissingFile(t *testing.T) {
	t.Parallel()
	_, err := sqlstore.OpenReadOnly(t.Context(), filepath.Join(t.TempDir(), "missing.db"))
	if err == nil {
		t.Error("want an error opening a missing database read-only")
	}
}
