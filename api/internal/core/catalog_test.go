package core_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
)

type fakeRepo struct {
	starships []core.Starship
	err       error
}

func (f fakeRepo) Starships(context.Context) ([]core.Starship, error) {
	return slices.Clone(f.starships), f.err
}

func ship(id, name, credit string) core.Starship {
	return core.Starship{
		ID: id, Name: name, ManufacturerCredit: credit,
		Manufacturers: core.ParseManufacturerCredit(credit),
	}
}

var (
	empire = core.Faction{ID: "galactic-empire", Name: "Galactic Empire"}
	rebels = core.Faction{ID: "rebel-alliance", Name: "Rebel Alliance"}
)

func sized(s core.Starship, length float64, factions ...core.Faction) core.Starship {
	s.LengthMeters = &length
	s.Factions = factions

	return s
}

var fleet = []core.Starship{
	sized(ship("1", "X-wing", "Incom Corporation"), 12.5, rebels),
	sized(ship("2", "Executor", "Kuat Drive Yards, Fondor Shipyards"), 19000, empire),
	ship("3", "AT-AT barge", "Kuat Drive Yards"), // length unknown, no faction
	sized(ship("4", "T-70 X-wing", "Incom Corporation, Subpro Corporation"), 12.5, rebels, empire),
}

func list(t *testing.T, filter core.Filter) (core.StarshipPage, error) {
	t.Helper()

	return core.NewCatalog(fakeRepo{starships: fleet}).Starships(t.Context(), filter)
}

func ids(page core.StarshipPage) []string {
	out := make([]string, 0, len(page.Items))
	for _, s := range page.Items {
		out = append(out, s.ID)
	}

	return out
}

func TestCatalogStarshipsUnfilteredListsAllSmallestFirst(t *testing.T) {
	t.Parallel()
	page, err := list(t, core.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	// Equal lengths fall back to name; unknown length goes last.
	if want := []string{"4", "1", "2", "3"}; !slices.Equal(ids(page), want) {
		t.Errorf("ids = %v, want %v", ids(page), want)
	}
	if page.Total != 4 {
		t.Errorf("total = %d, want 4", page.Total)
	}
}

func TestCatalogStarshipsFilterIncludesSharedCredits(t *testing.T) {
	t.Parallel()
	page, err := list(t, core.Filter{Manufacturer: "incom-corporation"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"4", "1"}; !slices.Equal(ids(page), want) {
		t.Errorf("ids = %v, want %v", ids(page), want)
	}
	if page.Total != 4 {
		t.Errorf("total = %d, want the unfiltered 4", page.Total)
	}
}

func TestCatalogStarshipsUnknownManufacturer(t *testing.T) {
	t.Parallel()
	_, err := list(t, core.Filter{Manufacturer: "acme"})
	if !errors.Is(err, core.ErrUnknownManufacturer) {
		t.Errorf("err = %v, want ErrUnknownManufacturer", err)
	}
}

func TestCatalogStarshipsByFaction(t *testing.T) {
	t.Parallel()
	page, err := list(t, core.Filter{Faction: "galactic-empire"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"4", "2"}; !slices.Equal(ids(page), want) {
		t.Errorf("ids = %v, want %v", ids(page), want)
	}
	_, err = list(t, core.Filter{Faction: "hutt-cartel"})
	if !errors.Is(err, core.ErrUnknownFaction) {
		t.Errorf("err = %v, want ErrUnknownFaction", err)
	}
}

func TestCatalogStarshipsFiltersCombine(t *testing.T) {
	t.Parallel()
	page, err := list(t, core.Filter{Manufacturer: "kuat-drive-yards", Faction: "rebel-alliance"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 0 || page.Total != 4 {
		t.Errorf("page = %+v, want no matches of 4", page)
	}
}

func TestCatalogFactionsMostStarshipsFirst(t *testing.T) {
	t.Parallel()
	got, err := core.NewCatalog(fakeRepo{starships: fleet}).Factions(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "galactic-empire" || got[0].StarshipCount != 2 ||
		got[1].ID != "rebel-alliance" || got[1].StarshipCount != 2 {
		// Tied at 2: ordered by name.
		t.Errorf("factions = %+v", got)
	}
}

var errBoom = errors.New("boom")

func TestCatalogRepositoryFailureIsWrapped(t *testing.T) {
	t.Parallel()
	boom := errBoom
	catalog := core.NewCatalog(fakeRepo{err: boom})
	_, err := catalog.Starships(t.Context(), core.Filter{})
	if !errors.Is(err, boom) {
		t.Errorf("Starships err = %v, want boom", err)
	}
	_, err = catalog.Manufacturers(t.Context())
	if !errors.Is(err, boom) {
		t.Errorf("Manufacturers err = %v, want boom", err)
	}
	_, err = catalog.Factions(t.Context())
	if !errors.Is(err, boom) {
		t.Errorf("Factions err = %v, want boom", err)
	}
}

func TestCatalogManufacturersCountsAndOrders(t *testing.T) {
	t.Parallel()
	got, err := core.NewCatalog(fakeRepo{starships: fleet}).Manufacturers(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		id    core.ManufacturerID
		count int
	}
	rows := make([]row, 0, len(got))
	for _, m := range got {
		rows = append(rows, row{m.ID, m.StarshipCount})
	}
	want := []row{
		{"fondor-shipyards", 1},
		{"incom-corporation", 2},
		{"kuat-drive-yards", 2},
		{"subpro-corporation", 1},
	}
	if !slices.Equal(rows, want) {
		t.Errorf("manufacturers = %v, want %v", rows, want)
	}
}

func TestStarshipBuiltBy(t *testing.T) {
	t.Parallel()
	s := ship("2", "Executor", "Kuat Drive Yards, Fondor Shipyards")
	if !s.BuiltBy("fondor-shipyards") || s.BuiltBy("incom-corporation") {
		t.Error("BuiltBy disagrees with the credit")
	}
}
