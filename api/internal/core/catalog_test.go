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

func ship(id, name, class, credit string) core.Starship {
	return core.Starship{
		ID: id, Name: name, Class: class, Model: name + " model", ManufacturerCredit: credit,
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

func costing(s core.Starship, credits int64) core.Starship {
	s.CostInCredits = &credits

	return s
}

var fleet = []core.Starship{
	costing(sized(ship("1", "X-wing", "Starfighter", "Incom Corporation"), 12.5, rebels), 149999),
	costing(sized(
		ship("2", "Executor", "Star dreadnought", "Kuat Drive Yards, Fondor Shipyards"), 19000, empire,
	), 1143350000),
	ship("3", "AT-AT barge", "Hover barge", "Kuat Drive Yards"), // length, cost, faction unknown
	sized(ship("4", "T-70 X-wing", "Assault starfighter", "Incom Corporation, Subpro Corporation"), 12.5, rebels, empire),
}

func list(t *testing.T, filter core.Filter, order core.Order) (core.StarshipPage, error) {
	t.Helper()

	return core.NewCatalog(fakeRepo{starships: fleet}).Starships(t.Context(), filter, order)
}

func listed(t *testing.T, filter core.Filter, order core.Order) []string {
	t.Helper()
	page, err := list(t, filter, order)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(page.Items))
	for _, s := range page.Items {
		out = append(out, s.ID)
	}

	return out
}

func choose(facet core.Facet, id string) core.Filter {
	return core.Filter{Choice: map[core.Facet]string{facet: id}}
}

func TestCatalogFiltersAndOrders(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		filter core.Filter
		order  core.Order
		want   []string
	}{
		// Equal lengths fall back to name; unknown length goes last.
		"everything, smallest first": {core.Filter{}, core.Order{}, []string{"4", "1", "2", "3"}},
		"largest first, unknown still last": {
			core.Filter{}, core.Order{By: core.SortByLength, Descending: true}, []string{"2", "4", "1", "3"},
		},
		"by name descending": {
			core.Filter{}, core.Order{By: core.SortByName, Descending: true}, []string{"1", "4", "2", "3"},
		},
		"by cost, unknown last":      {core.Filter{}, core.Order{By: core.SortByCost}, []string{"1", "2", "4", "3"}},
		"shared manufacturer credit": {choose(core.ByManufacturer, "incom-corporation"), core.Order{}, []string{"4", "1"}},
		"faction":                    {choose(core.ByFaction, "galactic-empire"), core.Order{}, []string{"4", "2"}},
		"type groups classes":        {choose(core.ByType, "starfighter"), core.Order{}, []string{"4", "1"}},
		"unlisted class is other":    {choose(core.ByType, "other"), core.Order{}, []string{"3"}},
		"size band":                  {choose(core.BySize, "over-10km"), core.Order{}, []string{"2"}},
		"query matches model too":    {core.Filter{Query: "  X-WING MOD"}, core.Order{}, []string{"4", "1"}},
		"choices combine": {
			core.Filter{Choice: map[core.Facet]string{
				core.ByManufacturer: "kuat-drive-yards", core.ByFaction: "rebel-alliance",
			}},
			core.Order{},
			[]string{},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := listed(t, c.filter, c.order); !slices.Equal(got, c.want) {
				t.Errorf("ids = %v, want %v", got, c.want)
			}
		})
	}
}

func TestCatalogUnknownOption(t *testing.T) {
	t.Parallel()
	_, err := list(t, choose(core.ByFaction, "hutt-cartel"), core.Order{})
	var unknown core.UnknownOptionError
	if !errors.As(err, &unknown) || unknown.Facet != core.ByFaction || unknown.ID != "hutt-cartel" {
		t.Errorf("err = %v, want an unknown faction", err)
	}
}

func counts(options []core.Option) map[string]int {
	out := make(map[string]int, len(options))
	for _, o := range options {
		out[o.ID] = o.StarshipCount
	}

	return out
}

func optionIDs(options []core.Option) []string {
	out := make([]string, 0, len(options))
	for _, o := range options {
		out = append(out, o.ID)
	}

	return out
}

func TestCatalogCountsEachFacetAgainstTheOthers(t *testing.T) {
	t.Parallel()
	page, err := list(t, core.Filter{Choice: map[core.Facet]string{core.ByType: "starfighter"}}, core.Order{})
	if err != nil {
		t.Fatal(err)
	}
	// Type ignores its own choice, so every Type is counted over the whole fleet.
	if got := counts(page.Facets[core.ByType]); got["starfighter"] != 2 || got["capital-ship"] != 1 || got["other"] != 1 {
		t.Errorf("types = %v", got)
	}
	if want := []string{"starfighter", "capital-ship", "other"}; !slices.Equal(optionIDs(page.Facets[core.ByType]), want) {
		t.Errorf("type order = %v, want declared order, other last", optionIDs(page.Facets[core.ByType]))
	}
	// The other Facets count only starfighters; options the choice rules out stay, at zero.
	if got := counts(page.Facets[core.ByManufacturer]); got["incom-corporation"] != 2 || got["kuat-drive-yards"] != 0 {
		t.Errorf("manufacturers = %v", got)
	}
	want := []string{"fondor-shipyards", "incom-corporation", "kuat-drive-yards", "subpro-corporation"}
	if got := optionIDs(page.Facets[core.ByManufacturer]); !slices.Equal(got, want) {
		t.Errorf("manufacturer order = %v, want by name", got)
	}
	// Factions: most Starships first (over the whole fleet), ties by name.
	if got := optionIDs(page.Facets[core.ByFaction]); !slices.Equal(got, []string{"galactic-empire", "rebel-alliance"}) {
		t.Errorf("faction order = %v", got)
	}
	if got := counts(page.Facets[core.BySize]); got["under-20m"] != 2 || got["over-10km"] != 0 {
		t.Errorf("sizes = %v", got)
	}
}

var errBoom = errors.New("boom")

func TestCatalogRepositoryFailureIsWrapped(t *testing.T) {
	t.Parallel()
	_, err := core.NewCatalog(fakeRepo{err: errBoom}).Starships(t.Context(), core.Filter{}, core.Order{})
	if !errors.Is(err, errBoom) {
		t.Errorf("Starships err = %v, want boom", err)
	}
}

func TestSizeBandsCoverEveryLength(t *testing.T) {
	t.Parallel()
	for length, want := range map[float64]core.SizeID{
		0: "under-20m", 19.99: "under-20m", 20: "20m-100m", 999: "100m-1km", 1000: "1km-10km", 120000: "over-10km",
	} {
		s := core.Starship{LengthMeters: &length}
		if got, ok := s.Size(); !ok || got.ID != want {
			t.Errorf("Size(%v) = %v, want %s", length, got.ID, want)
		}
	}
	if _, ok := (core.Starship{}).Size(); ok {
		t.Error("unknown length has a size")
	}
}
