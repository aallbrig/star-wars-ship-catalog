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

var fleet = []core.Starship{
	ship("1", "X-wing", "Incom Corporation"),
	ship("2", "Executor", "Kuat Drive Yards, Fondor Shipyards"),
	ship("3", "AT-AT barge", "Kuat Drive Yards"),
	ship("4", "T-70 X-wing", "Incom Corporation, Subpro Corporation"),
}

func ids(page core.StarshipPage) []string {
	out := make([]string, 0, len(page.Items))
	for _, s := range page.Items {
		out = append(out, s.ID)
	}

	return out
}

func TestCatalogStarshipsUnfilteredListsAllByName(t *testing.T) {
	t.Parallel()
	page, err := core.NewCatalog(fakeRepo{starships: fleet}).Starships(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"3", "2", "4", "1"}; !slices.Equal(ids(page), want) {
		t.Errorf("ids = %v, want %v", ids(page), want)
	}
	if page.Total != 4 {
		t.Errorf("total = %d, want 4", page.Total)
	}
}

func TestCatalogStarshipsFilterIncludesSharedCredits(t *testing.T) {
	t.Parallel()
	page, err := core.NewCatalog(fakeRepo{starships: fleet}).Starships(t.Context(), "incom-corporation")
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
	_, err := core.NewCatalog(fakeRepo{starships: fleet}).Starships(t.Context(), "acme")
	if !errors.Is(err, core.ErrUnknownManufacturer) {
		t.Errorf("err = %v, want ErrUnknownManufacturer", err)
	}
}

var errBoom = errors.New("boom")

func TestCatalogRepositoryFailureIsWrapped(t *testing.T) {
	t.Parallel()
	boom := errBoom
	catalog := core.NewCatalog(fakeRepo{err: boom})
	_, err := catalog.Starships(t.Context(), "")
	if !errors.Is(err, boom) {
		t.Errorf("Starships err = %v, want boom", err)
	}
	_, err = catalog.Manufacturers(t.Context())
	if !errors.Is(err, boom) {
		t.Errorf("Manufacturers err = %v, want boom", err)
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
