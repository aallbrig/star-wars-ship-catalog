package core

import (
	"cmp"
	"slices"
	"strings"
)

// SortKey is what a listing is ordered by.
type SortKey string

// The SortKeys.
const (
	SortByLength     SortKey = "length"
	SortByName       SortKey = "name"
	SortByCrew       SortKey = "crew"
	SortByPassengers SortKey = "passengers"
	SortByCost       SortKey = "cost"
	SortByHyperdrive SortKey = "hyperdrive"
)

// Order is how a listing is ordered: by a key, ascending unless Descending. The zero Order is
// smallest first. Starships whose key is unknown go last either way; ties fall back to length,
// then name.
type Order struct {
	By         SortKey
	Descending bool
}

func (o Order) sort(starships []Starship) {
	slices.SortFunc(starships, func(a, b Starship) int {
		var primary int
		if o.By == SortByName {
			primary = flip(compareNames(a, b), o.Descending)
		} else {
			primary = compareKnown(o.key(a), o.key(b), o.Descending)
		}

		return cmp.Or(
			primary,
			compareKnown(a.LengthMeters, b.LengthMeters, false),
			compareNames(a, b),
			cmp.Compare(a.ID, b.ID),
		)
	})
}

// key is a's value for the Order's numeric key; nil when unknown. Ranges sort by their maximum.
func (o Order) key(s Starship) *float64 {
	maxOf := func(r *Range) *float64 {
		if r == nil {
			return nil
		}
		v := float64(r.Max)

		return &v
	}
	switch o.By {
	case SortByCrew:
		return maxOf(s.Crew)
	case SortByPassengers:
		return maxOf(s.Passengers)
	case SortByCost:
		if s.CostInCredits == nil {
			return nil
		}
		v := float64(*s.CostInCredits)

		return &v
	case SortByHyperdrive:
		return s.HyperdriveRating
	case SortByLength, SortByName:
	}

	return s.LengthMeters
}

func compareNames(a, b Starship) int {
	return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
}

// compareKnown compares two optional values, unknown (nil) last whichever the direction.
func compareKnown(a, b *float64, descending bool) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	default:
		return flip(cmp.Compare(*a, *b), descending)
	}
}

func flip(c int, descending bool) int {
	if descending {
		return -c
	}

	return c
}
