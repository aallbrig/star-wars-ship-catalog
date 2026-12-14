package core

import (
	"strings"
	"unicode"
)

// ManufacturerID is a stable slug identifying one Manufacturer, e.g. "kuat-drive-yards".
type ManufacturerID string

// Manufacturer is one company credited with building Starships.
type Manufacturer struct {
	ID   ManufacturerID
	Name string
}

// corporateSuffixes are legal-form words that follow a company name after a comma. They belong
// to the company before them, never name a company of their own, and are dropped from the
// Manufacturer's name so "Hoersch-Kessel Drive, Inc" and "Hoersch-Kessel Drive, Inc." are one.
var corporateSuffixes = map[string]struct{}{
	"inc":          {},
	"incorporated": {},
	"ltd":          {},
	"llc":          {},
	"corp":         {},
}

// aliases maps a misspelled or variant name (lower case) to the Manufacturer's canonical name.
var aliases = map[string]string{
	"cyngus spaceworks": "Cygnus Spaceworks",
}

// ParseManufacturerCredit splits a Manufacturer credit into the Manufacturers it names, in credit
// order and without duplicates. Companies are separated by commas or slashes; a corporate suffix
// after a comma is not a company; known misspellings are corrected.
func ParseManufacturerCredit(credit string) []Manufacturer {
	parts := strings.FieldsFunc(credit, func(r rune) bool { return r == ',' || r == '/' })
	manufacturers := make([]Manufacturer, 0, len(parts))
	seen := make(map[ManufacturerID]struct{}, len(parts))
	for _, part := range parts {
		name := cleanName(part)
		if name == "" || isCorporateSuffix(name) {
			continue
		}
		if canonical, ok := aliases[strings.ToLower(name)]; ok {
			name = canonical
		}
		id := Slug(name)
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		manufacturers = append(manufacturers, Manufacturer{ID: id, Name: name})
	}

	return manufacturers
}

func cleanName(part string) string {
	return strings.TrimSpace(strings.TrimRight(strings.TrimSpace(part), "."))
}

func isCorporateSuffix(name string) bool {
	_, ok := corporateSuffixes[strings.ToLower(name)]

	return ok
}

// Slug turns a name into a ManufacturerID: lower case letters and digits joined by single hyphens.
func Slug(name string) ManufacturerID {
	var b strings.Builder
	pendingHyphen := false
	for _, r := range strings.ToLower(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if pendingHyphen && b.Len() > 0 {
				b.WriteByte('-')
			}
			pendingHyphen = false
			b.WriteRune(r)

			continue
		}
		pendingHyphen = true
	}

	return ManufacturerID(b.String())
}
