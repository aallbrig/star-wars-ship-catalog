package core_test

import (
	"slices"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
)

func names(ms []core.Manufacturer) []string {
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		out = append(out, m.Name)
	}

	return out
}

// TestParseManufacturerCreditEveryRealCredit pins the parse of every Manufacturer credit SWAPI
// publishes, so a rule change shows exactly which credits it moves.
func TestParseManufacturerCreditEveryRealCredit(t *testing.T) {
	t.Parallel()
	cases := map[string][]string{
		"Alliance Underground Engineering, Incom Corporation": {"Alliance Underground Engineering", "Incom Corporation"},
		"Botajef Shipyards":                  {"Botajef Shipyards"},
		"Corellian Engineering Corporation":  {"Corellian Engineering Corporation"},
		"Cygnus Spaceworks":                  {"Cygnus Spaceworks"},
		"Feethan Ottraw Scalable Assemblies": {"Feethan Ottraw Scalable Assemblies"},
		"Gallofree Yards, Inc.":              {"Gallofree Yards"},
		"Hoersch-Kessel Drive, Inc, Gwori Revolutionary Industries": {
			"Hoersch-Kessel Drive", "Gwori Revolutionary Industries",
		},
		"Hoersch-Kessel Drive, Inc.":              {"Hoersch-Kessel Drive"},
		"Huppla Pasa Tisc Shipwrights Collective": {"Huppla Pasa Tisc Shipwrights Collective"},
		"Imperial Department of Military Research, Sienar Fleet Systems": {
			"Imperial Department of Military Research", "Sienar Fleet Systems",
		},
		"Incom Corporation":                         {"Incom Corporation"},
		"Incom Corporation, Subpro Corporation":     {"Incom Corporation", "Subpro Corporation"},
		"Koensayr Manufacturing":                    {"Koensayr Manufacturing"},
		"Kuat Drive Yards":                          {"Kuat Drive Yards"},
		"Kuat Drive Yards, Allanteen Six shipyards": {"Kuat Drive Yards", "Allanteen Six shipyards"},
		"Kuat Drive Yards, Fondor Shipyards":        {"Kuat Drive Yards", "Fondor Shipyards"},
		"Kuat Systems Engineering":                  {"Kuat Systems Engineering"},
		"Mon Calamari shipyards":                    {"Mon Calamari shipyards"},
		"Rendili StarDrive, Free Dac Volunteers Engineering corps.": {
			"Rendili StarDrive", "Free Dac Volunteers Engineering corps",
		},
		"Republic Sienar Systems":                     {"Republic Sienar Systems"},
		"Rothana Heavy Engineering":                   {"Rothana Heavy Engineering"},
		"Sienar Fleet Systems":                        {"Sienar Fleet Systems"},
		"Sienar Fleet Systems, Cyngus Spaceworks":     {"Sienar Fleet Systems", "Cygnus Spaceworks"},
		"Slayn & Korpil":                              {"Slayn & Korpil"},
		"Theed Palace Space Vessel Engineering Corps": {"Theed Palace Space Vessel Engineering Corps"},
		"Theed Palace Space Vessel Engineering Corps, Nubia Star Drives": {
			"Theed Palace Space Vessel Engineering Corps", "Nubia Star Drives",
		},
		"Theed Palace Space Vessel Engineering Corps/Nubia Star Drives, Incorporated": {
			"Theed Palace Space Vessel Engineering Corps", "Nubia Star Drives",
		},
	}
	for credit, want := range cases {
		t.Run(credit, func(t *testing.T) {
			t.Parallel()
			got := names(core.ParseManufacturerCredit(credit))
			if !slices.Equal(got, want) {
				t.Errorf("ParseManufacturerCredit(%q) = %q, want %q", credit, got, want)
			}
		})
	}
}

func TestParseManufacturerCreditEdgeCases(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		credit string
		want   []string
	}{
		{"empty", "", []string{}},
		{"only separators", " , / ", []string{}},
		{"suffix alone is not a company", "Inc.", []string{}},
		{"duplicate company once", "Kuat Drive Yards, kuat drive yards", []string{"Kuat Drive Yards"}},
		{"alias and canonical are one", "Cyngus Spaceworks, Cygnus Spaceworks", []string{"Cygnus Spaceworks"}},
		{"surrounding whitespace", "  Incom Corporation  ", []string{"Incom Corporation"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := names(core.ParseManufacturerCredit(tc.credit))
			if !slices.Equal(got, tc.want) {
				t.Errorf("ParseManufacturerCredit(%q) = %q, want %q", tc.credit, got, tc.want)
			}
		})
	}
}

func TestSlug(t *testing.T) {
	t.Parallel()
	cases := map[string]core.ManufacturerID{
		"Kuat Drive Yards":     "kuat-drive-yards",
		"Slayn & Korpil":       "slayn-korpil",
		"Hoersch-Kessel Drive": "hoersch-kessel-drive",
		"  Edge  Case!  ":      "edge-case",
		"":                     "",
	}
	for name, want := range cases {
		if got := core.Slug(name); got != want {
			t.Errorf("Slug(%q) = %q, want %q", name, got, want)
		}
	}
}
