# Starship Catalog

Sign in, browse every Starship from the [Star Wars API](https://swapi.tech) in a table, search it
by name or model, narrow it by Type, Size, Faction and Manufacturer, sort it by any measure, and
open any ship to see its picture, specs and size against the fleet.

## Run it

You need Docker (with Compose) and [Task](https://taskfile.dev). `task doctor` checks for you,
on Linux, macOS or Windows, and `task install` installs what it can.

```sh
task up        # or: scripts/secrets.sh && docker compose up --build
```

Open <http://localhost:8080> and sign in as **luke@rebellion.example** / **usetheforce**.
`task up` also allows this machine's LAN addresses, so a phone on the same network works too.

## Stack

| Part | Choice |
|------|--------|
| API | Go, `net/http`, server generated from an OpenAPI 3.0 contract (oapi-codegen) |
| Data | One-shot ingest of swapi.tech into SQLite (pure Go driver) |
| Web | React + TypeScript (Vite), Redux Toolkit + RTK Query hooks generated from the same contract, Bootstrap, Motion, three.js (lazy, flagged) |
| Auth | Dex (identity provider) + oauth2-proxy, enforced by nginx; the API verifies the ID token itself |
| Run | Docker Compose: gateway, web, api, ingest, dex, oauth2-proxy |

```mermaid
flowchart LR
  B[Browser] --> G[gateway<br/>nginx :8080]
  G -- auth_request --> P[oauth2-proxy]
  P <--> D[Dex]
  G -- / --> W[web<br/>nginx + React]
  G -- /api + ID token --> A[api<br/>Go]
  A -- read-only --> S[(SQLite)]
  I[ingest<br/>runs once] -- raw, then mapped --> S
  I -- plain HTTP --> SW[swapi.tech]
  I -- pictures --> WK[Wookieepedia]
```

## Highlights

- **Our own domain, not SWAPI's.** Ingest lands SWAPI's payloads untouched, then maps them:
  numbers stored as text become numbers, `"unknown"` and `"n/a"` become no value, `"30-165"`
  becomes a range. SWAPI's shapes stop at one adapter (a lightweight hexagonal core).
- **A Manufacturer is one company.** SWAPI credits several companies in one string
  (`"Kuat Drive Yards, Fondor Shipyards"`, `"…Corps/Nubia Star Drives, Incorporated"`, even a
  `Cyngus` typo). The parser turns 27 credits into 26 Manufacturers, and every real credit is
  pinned in a test. See [ADR 0001](docs/adr/0001-manufacturer-is-one-company.md).
- **One contract, both sides.** `contract/openapi.yaml` is linted with Redocly (which checks
  it against the OpenAPI 3.0 structure), generates the Go server and the typed React hooks, and a gate fails if
  generated code drifts. The API also validates requests against it.
- **Facets that count.** Every listing comes back with each Facet's options counted against the
  other choices, so a reader sees "Incom Corporation (0)" before picking it; options that would
  empty the list are disabled. SWAPI's 23 classes become five Types and lengths five Sizes, so
  each option narrows to a handful of ships rather than one. Everything lives in the URL.
- **Factions from Wookieepedia.** SWAPI's Manufacturers mostly built one ship each, so they
  make a weak filter. Ingest also lands each ship's Wookieepedia article untouched and maps its
  infobox affiliations onto ten major Factions (Empire, Rebel Alliance, Republic, Separatists,
  ...), skipping stolen or captured craft. Every ship gets at least one; the mapping is pinned
  by a test over all 36 published affiliation lists.
- **Real pictures, credited.** SWAPI has no images, so ingest pulls each ship's lead picture
  from Wookieepedia through a hand-checked ship-to-article map (search picked novels and
  disambiguation pages) and stores it in SQLite. Every picture links back to its article.
  Pictures are fetched at runtime and never committed; this is a non-commercial fan project.
  See [ADR 0006](docs/adr/0006-pictures-from-wookieepedia-at-ingest.md).
- **3D replicas behind a feature flag.** The footer link (or `?flags=ship-replicas`) turns on
  interactive three.js replicas: freely licensed models (CC-BY 3.0, credited) for the X-wing
  and Star Destroyer, fetched at ingest like pictures, and hand-built ones for the TIE Advanced
  x1 and Death Star, modelled on their reference pictures. Flags live in the browser only.
- **Offline-safe demo.** If swapi.tech is unreachable, ingest falls back to a bundled snapshot.
  `task ingest:remap` re-applies the mapping to landed data without fetching.
- **Strict gates on every commit.** gitleaks; golangci-lint with every linter on; TypeScript
  strict plus `noUncheckedIndexedAccess`/`exactOptionalPropertyTypes` and typescript-eslint
  `strictTypeChecked`; shellcheck `enable=all`; govulncheck and npm audit; unit, component and
  Playwright tests (desktop and phone). `task ci` runs them all.

Decisions and their reasons are in [docs/adr](docs/adr); domain terms in
[GLOSSARY.md](GLOSSARY.md).

## Security

- **One door.** Only the gateway listens on the host. Every page and API call needs a session
  (oauth2-proxy, `auth_request`), and the API still verifies the forwarded ID token's signature,
  issuer, audience and expiry itself. Sign-in returns only to paths on this site.
- **No committed secrets.** `task up` writes this machine's own OAuth client secret and session
  cookie key to `.env` (gitignored, mode 600); gitleaks guards every commit.
- **Locked-down responses.** Pages get a strict Content-Security-Policy (this origin's scripts
  only); API responses are sandboxed with `default-src 'none'`, and pictures are kept only in
  raster formats, so nothing the catalog stores can run as a page.
- **Accepted for a local demo.** Plain HTTP (the cookie is not `Secure`), and a published demo
  password. A real deployment would add TLS, `OAUTH2_PROXY_COOKIE_SECURE=true` and real users.

## Develop

```sh
task setup     # dependencies and git hooks
task dev       # tmuxinator: API and Vite with live reload (:5173, no sign-in), watchers, gates
task ci        # every gate, no services needed (also the pre-push hook)
task e2e       # Playwright against the running stack (task up first)
task screenshots  # retake the screenshots below from the running stack
```

## A look around

Screenshots from the running app, for a feel of it without running it. Wookieepedia's pictures
are blocked in these (each ship shows its initial instead), since the repo never redistributes
them; the running app shows them.

**Sign in first.** Every page and API call sits behind Dex and oauth2-proxy; the demo account is
on the sign-in page.

![The Dex sign-in page with the demo account shown above the form](docs/screenshots/sign-in.png)

**Every Starship in one table.** All 36, with Model, Class, Manufacturer, Crew, Passengers, Cost,
Length and Hyperdrive rating. Click Name or any number's header to sort by it; the counter says
what is shown and in what order.

![The catalog: search, sort, four facet selects and the full table of 36 Starships](docs/screenshots/catalog.png)

**Search, four facets and a sort, all in the URL.** Type, Size, Faction and Manufacturer combine,
and each option counts the ships it would leave given the other choices, so "Capital ship (4)"
and "Galactic Empire (4)" say what a pick will do before you make it. Options that would empty
the list are disabled. Any view is a link you can share, and Back works.

![Capital ships of the Galactic Empire, largest first: Death Star, Executor, Star Destroyer, Republic attack cruiser](docs/screenshots/filtered.png)

**A page per ship.** Its picture (credited to its Wookieepedia article), its size against the
whole fleet on a log scale ("about one X-wing long"), its specs, and chips that jump back to the
list filtered by its Manufacturer or a Faction. With the 3D replicas flag on, ships that have one
can be turned and zoomed; this X-wing is a CC-BY model, credited under it.

![The X-wing's page: an interactive 3D replica, the to-scale strip, Faction chips and specs](docs/screenshots/ship.png)

**Built for phones too.** On a narrow screen the table folds each row into a card (name, class,
Manufacturer, the numbers and Factions), the facets tuck behind a Filters button, and ship pages
stack. Playwright runs every journey on a desktop and a phone.

<p>
  <img src="docs/screenshots/phone-catalog.png" width="300" alt="The catalog on a phone, largest first, each Starship a card">
  &nbsp;
  <img src="docs/screenshots/phone-ship.png" width="300" alt="The TIE Advanced x1's page on a phone, with its hand-built 3D replica">
</p>
