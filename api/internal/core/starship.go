// Package core is the domain: Starships, the Manufacturers credited with building them, and the
// catalog use cases. It imports nothing outside the standard library and knows nothing of SWAPI,
// SQL or HTTP; adapters translate to and from these types.
package core

// Range is a count that may be a single number (Min == Max) or a span, such as a crew of 30–165.
type Range struct {
	Min int64
	Max int64
}

// Starship is a vessel in the catalog.
type Starship struct {
	// ID is the source's identifier for the Starship.
	ID    string
	Name  string
	Model string
	Class string
	// Manufacturers are the companies credited with building the Starship, in credit order.
	Manufacturers []Manufacturer
	// ManufacturerCredit is the credit line exactly as published.
	ManufacturerCredit string
	// Crew, Passengers, CostInCredits, LengthMeters and HyperdriveRating are nil when unknown.
	Crew             *Range
	Passengers       *Range
	CostInCredits    *int64
	LengthMeters     *float64
	HyperdriveRating *float64
	// Factions are the major powers that flew the Starship, in the order they took it up.
	Factions []Faction
	// Picture is nil when no picture of the Starship is known.
	Picture *Picture
	// Replica is nil when no 3D model of the Starship is known.
	Replica *Replica
}

// BuiltBy reports whether id is one of the Starship's Manufacturers.
func (s Starship) BuiltBy(id ManufacturerID) bool {
	for _, m := range s.Manufacturers {
		if m.ID == id {
			return true
		}
	}

	return false
}
