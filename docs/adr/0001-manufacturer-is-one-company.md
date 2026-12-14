# A Manufacturer is one company; a Starship can have many

SWAPI publishes each Starship's builders as one free-text Manufacturer credit, often naming
several companies ("Kuat Drive Yards, Fondor Shipyards"). The spec says "choose a Starship
`manufacturer`", which read literally would offer the 27 raw credits and filter by exact match.
We instead parse each credit into individual Manufacturers, list those in the `<select>`, and
show a Starship when any of its Manufacturers is the one selected, because otherwise
"Incom Corporation" and "Incom Corporation, Subpro Corporation" are unrelated choices and picking
Incom hides ships Incom built.

## Consequences

- Parsing a credit is a domain rule with edge cases (corporate suffixes containing commas, slash
  separators, typos, casing) and needs its own unit tests.
- Picking one Manufacturer can return ships also built by others; the table shows the full credit
  so that is visible.
