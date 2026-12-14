package core

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Facet is one way of narrowing the catalog to Starships sharing an option.
type Facet string

// The Facets a Filter narrows by.
const (
	ByManufacturer Facet = "manufacturer"
	ByFaction      Facet = "faction"
	ByType         Facet = "type"
	BySize         Facet = "size"
)

// Facets lists every Facet, in the order a page offers them.
var Facets = []Facet{ByType, BySize, ByFaction, ByManufacturer}

// Option is one value of a Facet and how many Starships it would leave given the other Facets'
// choices; a count of zero tells the reader the choice would empty the list.
type Option struct {
	ID            string
	Name          string
	StarshipCount int
}

// Filter narrows a listing: by text in a Starship's name or model, and by at most one option per
// Facet (the option's id; "" does not narrow). Everything set combines (and).
type Filter struct {
	Query  string
	Choice map[Facet]string
}

// UnknownOptionError is filtering by an option no Starship has.
type UnknownOptionError struct {
	Facet Facet
	ID    string
}

func (e UnknownOptionError) Error() string {
	return fmt.Sprintf("no starship has %s %q", e.Facet, e.ID)
}

// optionsOf are a Starship's options in facet.
func optionsOf(s Starship, facet Facet) []Option {
	switch facet {
	case ByManufacturer:
		options := make([]Option, 0, len(s.Manufacturers))
		for _, m := range s.Manufacturers {
			options = append(options, Option{ID: string(m.ID), Name: m.Name})
		}

		return options
	case ByFaction:
		options := make([]Option, 0, len(s.Factions))
		for _, f := range s.Factions {
			options = append(options, Option{ID: string(f.ID), Name: f.Name})
		}

		return options
	case ByType:
		t := s.Type()

		return []Option{{ID: string(t.ID), Name: t.Name}}
	case BySize:
		if b, ok := s.Size(); ok {
			return []Option{{ID: string(b.ID), Name: b.Name}}
		}
	}

	return nil
}

func has(s Starship, facet Facet, id string) bool {
	return slices.ContainsFunc(optionsOf(s, facet), func(o Option) bool { return o.ID == id })
}

// matches reports whether s passes the filter, ignoring the choice in skip (query is lowercased).
func (f Filter) matches(s Starship, query string, skip Facet) bool {
	if query != "" && !strings.Contains(strings.ToLower(s.Name), query) &&
		!strings.Contains(strings.ToLower(s.Model), query) {
		return false
	}
	for facet, id := range f.Choice {
		if facet != skip && id != "" && !has(s, facet, id) {
			return false
		}
	}

	return true
}

// countOptions lists every Facet's options, each counted among the Starships the rest of the
// filter leaves, so a reader can see what each choice would do before making it.
func countOptions(all []Starship, filter Filter) (map[Facet][]Option, error) {
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	facets := make(map[Facet][]Option, len(Facets))
	for _, facet := range Facets {
		index := map[string]int{}
		var options []Option
		global := map[string]int{}
		for _, s := range all {
			counted := filter.matches(s, query, facet)
			for _, o := range optionsOf(s, facet) {
				i, seen := index[o.ID]
				if !seen {
					i = len(options)
					index[o.ID] = i
					options = append(options, o)
				}
				global[o.ID]++
				if counted {
					options[i].StarshipCount++
				}
			}
		}
		if id := filter.Choice[facet]; id != "" {
			if _, ok := index[id]; !ok {
				return nil, UnknownOptionError{Facet: facet, ID: id}
			}
		}
		slices.SortStableFunc(options, optionOrder(facet, global))
		facets[facet] = options
	}

	return facets, nil
}

// optionOrder orders Manufacturers by name, Factions by how many Starships each flew, and Types
// and Sizes as declared (smallest ships first).
func optionOrder(facet Facet, global map[string]int) func(a, b Option) int {
	switch facet {
	case ByType:
		return byRank(func(id string) int {
			return slices.IndexFunc(Types, func(t Type) bool { return string(t.ID) == id })
		})
	case BySize:
		return byRank(func(id string) int {
			return slices.IndexFunc(Sizes, func(b Size) bool { return string(b.ID) == id })
		})
	case ByFaction:
		return func(a, b Option) int {
			return cmp.Or(cmp.Compare(global[b.ID], global[a.ID]), cmp.Compare(a.Name, b.Name))
		}
	case ByManufacturer:
	}

	return func(a, b Option) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
	}
}

// byRank orders by rank, with unranked (-1) options such as OtherType last.
func byRank(rank func(id string) int) func(a, b Option) int {
	last := func(r int) int {
		if r < 0 {
			return len(Types) + len(Sizes)
		}

		return r
	}

	return func(a, b Option) int { return cmp.Compare(last(rank(a.ID)), last(rank(b.ID))) }
}
