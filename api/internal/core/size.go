package core

import "math"

// SizeID is a stable slug identifying one Size, e.g. "under-20m".
type SizeID string

// Size is a band of Starship lengths.
type Size struct {
	ID   SizeID
	Name string
	// below is the band's exclusive upper bound in meters.
	below float64
}

// Sizes are the bands, smallest first; together they cover every known length.
var Sizes = []Size{
	{"under-20m", "Under 20 m", 20},
	{"20m-100m", "20–100 m", 100},
	{"100m-1km", "100 m–1 km", 1_000},
	{"1km-10km", "1–10 km", 10_000},
	{"over-10km", "Over 10 km", math.Inf(1)},
}

// Size is the band the Starship's length falls in; false when its length is unknown.
func (s Starship) Size() (Size, bool) {
	if s.LengthMeters == nil {
		return Size{}, false
	}
	for _, b := range Sizes {
		if *s.LengthMeters < b.below {
			return b, true
		}
	}

	return Size{}, false
}
