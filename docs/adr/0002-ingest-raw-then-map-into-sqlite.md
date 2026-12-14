# Ingest SWAPI once into SQLite: land raw, then map

The API serves only from our own store and never calls swapi.tech while handling a request. A
one-shot `ingest` job fetches every Starship, stores each payload exactly as received in a raw
table, then maps the raw rows into our domain tables (Starships, Manufacturers and the link
between them) in a SQLite file the API opens read-only. It runs once per `docker compose up`,
before the API starts, and again only on `task ingest`; there is no scheduler, because SWAPI's
data barely changes.

## Considered Options

- Fetch per request with a cache: least code, but leaves SWAPI's shape and outages in the request
  path and gives the domain nothing to own.
- Postgres: one more container and nothing gained at 36 rows.
- In-memory only: nothing to inspect, and every restart re-fetches.

## Consequences

- Keeping the raw payload lets a parser fix be re-applied without re-fetching, and makes the
  raw-versus-mapped difference demonstrable.
- A committed SWAPI snapshot feeds tests and offline runs.
- SQLite via the pure-Go `modernc.org/sqlite` driver, so no cgo toolchain is needed.
