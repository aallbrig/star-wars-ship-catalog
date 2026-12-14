package wookieepedia_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
	"github.com/aallbrig/developer_town_interview/api/internal/wookieepedia"
)

// affiliations holds each Starship's infobox "affiliation" field as Wookieepedia published it
// (CC BY-SA), keyed by SWAPI uid.
func affiliations(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile("testdata/affiliations.json")
	if err != nil {
		t.Fatal(err)
	}
	var byUID map[string]string
	err = json.Unmarshal(raw, &byUID)
	if err != nil {
		t.Fatal(err)
	}

	return byUID
}

func ids(factions []core.Faction) []core.FactionID {
	out := make([]core.FactionID, 0, len(factions))
	for _, f := range factions {
		out = append(out, f.ID)
	}

	return out
}

func TestEveryStarshipHasAFaction(t *testing.T) {
	t.Parallel()
	for uid, wikitext := range affiliations(t) {
		if len(wookieepedia.Factions(wikitext)) == 0 {
			t.Errorf("starship %s has no faction", uid)
		}
	}
}

func TestFactionsOfKnownStarships(t *testing.T) {
	t.Parallel()
	byUID := affiliations(t)
	cases := map[string][]core.FactionID{
		// Stolen by the Rebels: not theirs.
		"13": {"galactic-empire", "sith"},
		"12": {"rebel-alliance", "jedi-order", "new-republic", "resistance"},
		"15": {"galactic-empire"},
		"74": {"separatists"},
		"10": {"criminal-underworld", "rebel-alliance", "new-republic", "resistance"},
	}
	for uid, want := range cases {
		if got := ids(wookieepedia.Factions(byUID[uid])); !slices.Equal(got, want) {
			t.Errorf("starship %s factions = %v, want %v", uid, got, want)
		}
	}
}

func TestFactionsWithoutAnInfobox(t *testing.T) {
	t.Parallel()
	if got := wookieepedia.Factions("Just prose."); got != nil {
		t.Errorf("factions = %v, want none", got)
	}
}
