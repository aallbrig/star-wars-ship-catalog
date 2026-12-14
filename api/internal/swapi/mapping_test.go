package swapi_test

import (
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
	"github.com/aallbrig/developer_town_interview/api/internal/swapi"
)

func loadSnapshot(t *testing.T) []swapi.Record {
	t.Helper()
	f, err := os.Open("testdata/starships.json")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	records, err := swapi.DecodeSnapshot(f)
	if err != nil {
		t.Fatal(err)
	}

	return records
}

func record(t *testing.T, props map[string]string) swapi.Record {
	t.Helper()
	raw, err := json.Marshal(props)
	if err != nil {
		t.Fatal(err)
	}

	return swapi.Record{UID: "1", Properties: raw}
}

func TestMapEverySnapshotStarship(t *testing.T) {
	t.Parallel()
	records := loadSnapshot(t)
	starships, err := swapi.Map(records)
	if err != nil {
		t.Fatal(err)
	}
	if len(starships) != 36 {
		t.Fatalf("mapped %d starships, want 36", len(starships))
	}
	manufacturers := map[core.ManufacturerID]bool{}
	for _, s := range starships {
		if s.Name == "" || len(s.Manufacturers) == 0 {
			t.Errorf("starship %s mapped without a name or manufacturer: %+v", s.ID, s)
		}
		for _, m := range s.Manufacturers {
			manufacturers[m.ID] = true
		}
	}
	if manufacturers["cyngus-spaceworks"] {
		t.Error("the Cyngus misspelling leaked through as its own Manufacturer")
	}
	if len(manufacturers) != 26 {
		t.Errorf("distinct manufacturers = %d, want 26", len(manufacturers))
	}
}

func TestMapValues(t *testing.T) {
	t.Parallel()
	got, err := swapi.Map([]swapi.Record{record(t, map[string]string{
		"name": " CR90 corvette ", "model": "CR90", "starship_class": "star Destroyer",
		"manufacturer": "Corellian Engineering Corporation",
		"crew":         "30-165", "passengers": "843,342", "cost_in_credits": "unknown",
		"length": "1,600", "hyperdrive_rating": "n/a",
	})})
	if err != nil {
		t.Fatal(err)
	}
	s := got[0]
	if s.Name != "CR90 corvette" || s.Class != "Star destroyer" {
		t.Errorf("name/class = %q/%q", s.Name, s.Class)
	}
	if s.Crew == nil || *s.Crew != (core.Range{Min: 30, Max: 165}) {
		t.Errorf("crew = %v, want 30-165", s.Crew)
	}
	if s.Passengers == nil || *s.Passengers != (core.Range{Min: 843342, Max: 843342}) {
		t.Errorf("passengers = %v, want 843342", s.Passengers)
	}
	if s.CostInCredits != nil || s.HyperdriveRating != nil {
		t.Error("unknown and n/a must map to no value")
	}
	if s.LengthMeters == nil || *s.LengthMeters != 1600 {
		t.Errorf("length = %v, want 1600", s.LengthMeters)
	}
}

func TestMapRejectsUnreadableValues(t *testing.T) {
	t.Parallel()
	for field, value := range map[string]string{
		"crew":              "165-30",
		"passengers":        "lots",
		"cost_in_credits":   "-5",
		"length":            "long",
		"hyperdrive_rating": "fast",
	} {
		t.Run(field, func(t *testing.T) {
			t.Parallel()
			_, err := swapi.Map([]swapi.Record{record(t, map[string]string{field: value})})
			if !errors.Is(err, swapi.ErrValue) {
				t.Errorf("%s=%q: err = %v, want ErrValue", field, value, err)
			}
		})
	}
}

func TestMapRejectsMalformedJSON(t *testing.T) {
	t.Parallel()
	_, err := swapi.Map([]swapi.Record{{UID: "1", Properties: json.RawMessage(`[`)}})
	if err == nil {
		t.Error("want an error for malformed properties")
	}
}
