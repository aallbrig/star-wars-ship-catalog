package core

// FactionID is a stable slug identifying one Faction, e.g. "galactic-empire".
type FactionID string

// Faction is a major power that flew a Starship, e.g. the Galactic Empire. A Starship can have
// been flown by several Factions over its service life.
type Faction struct {
	ID   FactionID
	Name string
}
