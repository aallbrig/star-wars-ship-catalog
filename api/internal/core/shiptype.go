package core

import (
	"slices"
	"strings"
)

// TypeID is a stable slug identifying one Type, e.g. "starfighter".
type TypeID string

// Type is a broad kind of Starship, grouping the source's many fine-grained classes ("Assault
// starfighter", "Light freighter") so that filtering by it narrows to more than one ship.
type Type struct {
	ID   TypeID
	Name string
	// classes are the source's classes of this Type, lowercase.
	classes []string
}

// Types are the Types in order of the ships' usual size; OtherType holds any unlisted class.
var (
	Types = []Type{
		{"starfighter", "Starfighter", []string{"starfighter", "assault starfighter"}},
		{"transport", "Transport", []string{
			"transport", "armed government transport", "space transport", "medium transport",
			"light freighter", "freighter", "landing craft", "patrol craft",
		}},
		{"yacht", "Yacht", []string{"yacht", "diplomatic barge"}},
		{"cruiser", "Cruiser", []string{"cruiser", "space cruiser", "corvette", "escort ship", "assault ship"}},
		{"capital-ship", "Capital ship", []string{
			"star cruiser", "star destroyer", "capital ship", "droid control ship", "star dreadnought",
			"deep space mobile battlestation",
		}},
	}
	OtherType = Type{ID: "other", Name: "Other"}
)

// Type is the Starship's Type, from its class.
func (s Starship) Type() Type {
	class := strings.ToLower(strings.TrimSpace(s.Class))
	for _, t := range Types {
		if slices.Contains(t.classes, class) {
			return t
		}
	}

	return OtherType
}
