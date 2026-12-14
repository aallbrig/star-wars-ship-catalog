package wookieepedia

import (
	"regexp"
	"strings"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
)

// factionOf maps the groups Wookieepedia lists under a Starship's "affiliation" onto the ten
// major Factions we filter by. Groups not listed (a security firm, one pirate crew) are dropped.
var factionOf = byGroup(map[core.Faction][]string{
	{ID: "galactic-republic", Name: "Galactic Republic"}: {
		"Galactic Republic", "Galactic Republic Navy", "Grand Army of the Republic",
		"Republic Diplomatic Fleet", "Judicial Department",
	},
	{ID: "jedi-order", Name: "Jedi Order"}: {"Jedi Order"},
	{ID: "separatists", Name: "Separatists"}: {
		"Confederacy of Independent Systems", "Confederacy of Independent Systems Navy",
		"Trade Federation", "Trade Federation fleet", "Trade Federation Home Defense Legions",
		"InterGalactic Banking Clan", "Separatist holdouts",
	},
	{ID: "galactic-empire", Name: "Galactic Empire"}: {
		"Galactic Empire", "Imperial Navy", "Imperial Starfighter Corps", "Imperial Senate",
		"Imperial Remnant", "Imperial holdouts", "Jakku Imperial remnant", "Thrawn's forces",
		"Darth Vader's secret forces", "Death Star's fleet",
	},
	{ID: "rebel-alliance", Name: "Rebel Alliance"}: {
		"Alliance to Restore the Republic", "Rebel Alliance Navy", "Phoenix Cell",
		"Batonn insurgents", "Tatooine rebel cell", "Partisans", "Berch Teller's rebel cell",
	},
	{ID: "new-republic", Name: "New Republic"}: {
		"New Republic", "New Republic Defense Fleet", "New Republic Starfighter Corps",
	},
	{ID: "resistance", Name: "Resistance"}: {"Resistance", "Resistance navy", "Black Squadron"},
	{ID: "sith", Name: "Sith"}:             {"Sith", "Sith Order"},
	{ID: "naboo", Name: "Naboo"}: {
		"Royal House of Naboo", "Naboo Royal Space Fighter Corps", "Padmé Amidala",
	},
	{ID: "criminal-underworld", Name: "Criminal underworld"}: {
		"Crimson Dawn", "Hutt Clan", "Jabba Desilijic Tiure's criminal empire", "Ohnaka Gang",
		"Crymorah-backed pirates", "Spice Runners of Kijimi", "Krayt's Claw",
	},
})

func byGroup(groups map[core.Faction][]string) map[string]core.Faction {
	of := map[string]core.Faction{}
	for faction, names := range groups {
		for _, name := range names {
			of[name] = faction
		}
	}

	return of
}

var (
	affiliationField = regexp.MustCompile(`(?ms)^\|\s*affiliation\s*=(.*?)(?:^\||^\}\})`)
	refs             = regexp.MustCompile(`(?s)<ref[^>]*/>|<ref[^>]*>.*?</ref>`)
	templates        = regexp.MustCompile(`\{\{[^{}]*\}\}`)
	links            = regexp.MustCompile(`\[\[([^|\]]*)(?:\|([^\]]*))?\]\]`)
	notOwned         = regexp.MustCompile(`(?i)\{\{C\|[^}]*(stolen|captured|seized)`)
)

// Factions reads the Factions that flew a Starship from its article's infobox, in the order the
// article lists them. Entries marked stolen or captured are not the Faction's own and are skipped.
func Factions(wikitext string) []core.Faction {
	field := affiliationField.FindStringSubmatch(wikitext)
	if field == nil {
		return nil
	}
	var factions []core.Faction
	seen := map[core.FactionID]bool{}
	for line := range strings.SplitSeq(field[1], "\n") {
		if notOwned.MatchString(line) {
			continue
		}
		for _, name := range names(line) {
			f, ok := factionOf[name]
			if ok && !seen[f.ID] {
				seen[f.ID] = true
				factions = append(factions, f)
			}
		}
	}

	return factions
}

// names returns the ways an affiliation line can name its group: as displayed, and each link's
// target (a link may display "Darth Vader's secret forces" for the article "Aphra's crew").
func names(line string) []string {
	line = refs.ReplaceAllString(line, "")
	line = templates.ReplaceAllString(line, "")
	found := links.FindAllStringSubmatch(line, -1)
	targets := make([]string, 0, len(found))
	for _, m := range found {
		targets = append(targets, strings.TrimSpace(m[1]))
	}
	shown := links.ReplaceAllStringFunc(line, func(link string) string {
		m := links.FindStringSubmatch(link)
		if m[2] != "" {
			return m[2]
		}

		return m[1]
	})
	shown = strings.Trim(strings.ReplaceAll(shown, "'", ""), " *:")

	return append([]string{shown}, targets...)
}
