package core

import (
	"context"
	"fmt"
	"strings"
)

// StarshipRepository is where the catalog's Starships are kept (a driven port).
type StarshipRepository interface {
	// Starships returns every Starship in the catalog.
	Starships(ctx context.Context) ([]Starship, error)
}

// StarshipPage is the result of listing Starships: the matches, the unfiltered total and, for
// each Facet, how many Starships each of its options would leave.
type StarshipPage struct {
	Items  []Starship
	Total  int
	Facets map[Facet][]Option
}

// Catalog answers questions about the Starships in a repository.
type Catalog struct {
	repo StarshipRepository
}

// NewCatalog returns a Catalog over repo.
func NewCatalog(repo StarshipRepository) Catalog {
	return Catalog{repo: repo}
}

// Starships lists the Starships matching filter in order. Filtering by an option no Starship has
// is an UnknownOptionError, rather than an empty list, so a mistyped link is told apart from no
// match.
func (c Catalog) Starships(ctx context.Context, filter Filter, order Order) (StarshipPage, error) {
	all, err := c.repo.Starships(ctx)
	if err != nil {
		return StarshipPage{}, fmt.Errorf("list starships: %w", err)
	}
	facets, err := countOptions(all, filter)
	if err != nil {
		return StarshipPage{}, err
	}
	matches := make([]Starship, 0, len(all))
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	for _, s := range all {
		if filter.matches(s, query, "") {
			matches = append(matches, s)
		}
	}
	order.sort(matches)

	return StarshipPage{Items: matches, Total: len(all), Facets: facets}, nil
}
