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

// Starships lists Starships ordered by name. With a zero manufacturer it lists all of them;
// otherwise only those the Manufacturer is credited on, or ErrUnknownManufacturer.
func (c Catalog) Starships(ctx context.Context, manufacturer ManufacturerID) (StarshipPage, error) {
	all, err := c.repo.Starships(ctx)
	if err != nil {
		return StarshipPage{}, fmt.Errorf("list starships: %w", err)
	}
	sortByName(all)
	if manufacturer == "" {
		return StarshipPage{Items: all, Total: len(all)}, nil
	}
	matches := make([]Starship, 0, len(all))
	for _, s := range all {
		if s.BuiltBy(manufacturer) {
			matches = append(matches, s)
		}
	}
	if len(matches) == 0 {
		return StarshipPage{}, fmt.Errorf("%w: %q", ErrUnknownManufacturer, manufacturer)
	}

	return StarshipPage{Items: matches, Total: len(all)}, nil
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

func sortByName(starships []Starship) {
	slices.SortFunc(starships, func(a, b Starship) int {
		return cmp.Or(
			cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
			cmp.Compare(a.ID, b.ID),
		)
	})
}
