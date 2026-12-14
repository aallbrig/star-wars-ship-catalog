package swapi

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
)

// ErrValue is returned when a SWAPI value cannot be read as the type the domain expects.
var ErrValue = errors.New("unreadable swapi value")

// Map translates SWAPI records into domain Starships.
func Map(records []Record) ([]core.Starship, error) {
	starships := make([]core.Starship, 0, len(records))
	for _, r := range records {
		s, err := mapRecord(r)
		if err != nil {
			return nil, err
		}
		starships = append(starships, s)
	}

	return starships, nil
}

func mapRecord(r Record) (core.Starship, error) {
	p, err := r.decode()
	if err != nil {
		return core.Starship{}, err
	}
	crew, err := parseRange(p.Crew)
	if err != nil {
		return core.Starship{}, fmt.Errorf("starship %s crew: %w", r.UID, err)
	}
	passengers, err := parseRange(p.Passengers)
	if err != nil {
		return core.Starship{}, fmt.Errorf("starship %s passengers: %w", r.UID, err)
	}
	cost, err := parseInt(p.CostInCredits)
	if err != nil {
		return core.Starship{}, fmt.Errorf("starship %s cost: %w", r.UID, err)
	}
	length, err := parseFloat(p.Length)
	if err != nil {
		return core.Starship{}, fmt.Errorf("starship %s length: %w", r.UID, err)
	}
	hyperdrive, err := parseFloat(p.HyperdriveRating)
	if err != nil {
		return core.Starship{}, fmt.Errorf("starship %s hyperdrive: %w", r.UID, err)
	}

	return core.Starship{
		ID:                 r.UID,
		Name:               strings.TrimSpace(p.Name),
		Model:              strings.TrimSpace(p.Model),
		Class:              sentenceCase(p.StarshipClass),
		Manufacturers:      core.ParseManufacturerCredit(p.Manufacturer),
		ManufacturerCredit: strings.TrimSpace(p.Manufacturer),
		Crew:               crew,
		Passengers:         passengers,
		CostInCredits:      cost,
		LengthMeters:       length,
		HyperdriveRating:   hyperdrive,
	}, nil
}

// isUnknown reports whether SWAPI is saying it has no value.
func isUnknown(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "unknown", "n/a", "none":
		return true
	default:
		return false
	}
}

// digits removes thousands separators: SWAPI writes "279,144".
func digits(v string) string {
	return strings.ReplaceAll(strings.TrimSpace(v), ",", "")
}

func parseInt(v string) (*int64, error) {
	if isUnknown(v) {
		return nil, nil //nolint:nilnil // nil, nil means SWAPI has no value: not an error.
	}
	n, err := strconv.ParseInt(digits(v), 10, 64)
	if err != nil || n < 0 {
		return nil, fmt.Errorf("%w: %q is not a count", ErrValue, v)
	}

	return &n, nil
}

func parseFloat(v string) (*float64, error) {
	if isUnknown(v) {
		return nil, nil //nolint:nilnil // nil, nil means SWAPI has no value: not an error.
	}
	f, err := strconv.ParseFloat(digits(v), 64)
	if err != nil || f < 0 {
		return nil, fmt.Errorf("%w: %q is not a measure", ErrValue, v)
	}

	return &f, nil
}

// parseRange reads "7", "47,060" or "30-165".
func parseRange(v string) (*core.Range, error) {
	if isUnknown(v) {
		return nil, nil //nolint:nilnil // nil, nil means SWAPI has no value: not an error.
	}
	low, high, isSpan := strings.Cut(v, "-")
	minimum, err := parseInt(low)
	if err != nil || minimum == nil {
		return nil, fmt.Errorf("%w: %q is not a range", ErrValue, v)
	}
	if !isSpan {
		return &core.Range{Min: *minimum, Max: *minimum}, nil
	}
	maximum, err := parseInt(high)
	if err != nil || maximum == nil || *maximum < *minimum {
		return nil, fmt.Errorf("%w: %q is not a range", ErrValue, v)
	}

	return &core.Range{Min: *minimum, Max: *maximum}, nil
}

// sentenceCase makes SWAPI's mixed casing consistent: "star Destroyer" becomes "Star destroyer".
func sentenceCase(v string) string {
	lower := strings.ToLower(strings.TrimSpace(v))
	first, size := utf8.DecodeRuneInString(lower)
	if size == 0 {
		return ""
	}

	return string(unicode.ToUpper(first)) + lower[size:]
}
