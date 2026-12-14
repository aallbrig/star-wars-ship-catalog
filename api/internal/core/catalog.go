package core

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ErrUnknownManufacturer is returned when filtering by a Manufacturer no Starship credits.
var ErrUnknownManufacturer = errors.New("unknown manufacturer")

// ErrUnknownFaction is returned when filtering by a Faction no Starship was flown by.
var ErrUnknownFaction = errors.New("unknown faction")

// Filter narrows a listing; a zero field does not narrow. Fields combine (and).
type Filter struct {
	Manufacturer ManufacturerID
	Faction      FactionID
}

// StarshipRepository is where the catalog's Starships are kept (a driven port).
type StarshipRepository interface {
	// Starships returns every Starship in the catalog.
	Starships(ctx context.Context) ([]Starship, error)
}

// ManufacturerSummary is a Manufacturer with the number of Starships credited to it.
type ManufacturerSummary struct {
	Manufacturer

	StarshipCount int
}

// StarshipPage is the result of listing Starships: the matches and the unfiltered total.
type StarshipPage struct {
	Items []Starship
	Total int
}

// Catalog answers questions about the Starships in a repository.
type Catalog struct {
	repo StarshipRepository
}

// NewCatalog returns a Catalog over repo.
func NewCatalog(repo StarshipRepository) Catalog {
	return Catalog{repo: repo}
}

// Starships lists the Starships matching filter, smallest first (by length; unknown lengths
// last). Filtering by a Manufacturer or Faction no Starship has is ErrUnknownManufacturer or
// ErrUnknownFaction, rather than an empty list, so a mistyped link is told apart from no match.
func (c Catalog) Starships(ctx context.Context, filter Filter) (StarshipPage, error) {
	all, err := c.repo.Starships(ctx)
	if err != nil {
		return StarshipPage{}, fmt.Errorf("list starships: %w", err)
	}
	sortBySize(all)
	err = known(all, filter)
	if err != nil {
		return StarshipPage{}, err
	}
	matches := make([]Starship, 0, len(all))
	for _, s := range all {
		if (filter.Manufacturer == "" || s.BuiltBy(filter.Manufacturer)) &&
			(filter.Faction == "" || s.FlownBy(filter.Faction)) {
			matches = append(matches, s)
		}
	}

	return StarshipPage{Items: matches, Total: len(all)}, nil
}

func known(all []Starship, filter Filter) error {
	manufacturerSeen, factionSeen := filter.Manufacturer == "", filter.Faction == ""
	for _, s := range all {
		manufacturerSeen = manufacturerSeen || s.BuiltBy(filter.Manufacturer)
		factionSeen = factionSeen || s.FlownBy(filter.Faction)
	}
	if !manufacturerSeen {
		return fmt.Errorf("%w: %q", ErrUnknownManufacturer, filter.Manufacturer)
	}
	if !factionSeen {
		return fmt.Errorf("%w: %q", ErrUnknownFaction, filter.Faction)
	}

	return nil
}

// FactionSummary is a Faction with the number of Starships it flew.
type FactionSummary struct {
	Faction

	StarshipCount int
}

// Factions lists every Faction that flew at least one Starship, most Starships first.
func (c Catalog) Factions(ctx context.Context) ([]FactionSummary, error) {
	all, err := c.repo.Starships(ctx)
	if err != nil {
		return nil, fmt.Errorf("list starships: %w", err)
	}
	counts := make(map[FactionID]*FactionSummary)
	for _, s := range all {
		for _, f := range s.Factions {
			if summary, ok := counts[f.ID]; ok {
				summary.StarshipCount++

				continue
			}
			counts[f.ID] = &FactionSummary{Faction: f, StarshipCount: 1}
		}
	}
	summaries := make([]FactionSummary, 0, len(counts))
	for _, summary := range counts {
		summaries = append(summaries, *summary)
	}
	slices.SortFunc(summaries, func(a, b FactionSummary) int {
		return cmp.Or(cmp.Compare(b.StarshipCount, a.StarshipCount), cmp.Compare(a.Name, b.Name))
	})

	return summaries, nil
}

// Manufacturers lists every Manufacturer credited on at least one Starship, ordered by name.
func (c Catalog) Manufacturers(ctx context.Context) ([]ManufacturerSummary, error) {
	all, err := c.repo.Starships(ctx)
	if err != nil {
		return nil, fmt.Errorf("list starships: %w", err)
	}
	counts := make(map[ManufacturerID]*ManufacturerSummary)
	for _, s := range all {
		for _, m := range s.Manufacturers {
			if summary, ok := counts[m.ID]; ok {
				summary.StarshipCount++

				continue
			}
			counts[m.ID] = &ManufacturerSummary{Manufacturer: m, StarshipCount: 1}
		}
	}
	summaries := make([]ManufacturerSummary, 0, len(counts))
	for _, summary := range counts {
		summaries = append(summaries, *summary)
	}
	slices.SortFunc(summaries, func(a, b ManufacturerSummary) int {
		return cmp.Or(
			cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
			cmp.Compare(a.ID, b.ID),
		)
	})

	return summaries, nil
}

// sortBySize orders Starships smallest first; those of unknown length go last, then by name.
func sortBySize(starships []Starship) {
	slices.SortFunc(starships, func(a, b Starship) int {
		return cmp.Or(
			compareLength(a.LengthMeters, b.LengthMeters),
			cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
			cmp.Compare(a.ID, b.ID),
		)
	})
}

func compareLength(a, b *float64) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	default:
		return cmp.Compare(*a, *b)
	}
}
