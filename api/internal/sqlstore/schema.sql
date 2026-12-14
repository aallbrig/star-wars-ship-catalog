-- Raw payloads exactly as the source published them, then our domain, mapped from them.
CREATE TABLE IF NOT EXISTS ingest_runs (
  id            INTEGER PRIMARY KEY,
  source        TEXT    NOT NULL,
  started_at    TEXT    NOT NULL,
  finished_at   TEXT,
  records       INTEGER NOT NULL DEFAULT 0,
  starships     INTEGER NOT NULL DEFAULT 0,
  manufacturers INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS raw_starships (
  uid     TEXT    PRIMARY KEY,
  payload TEXT    NOT NULL CHECK (json_valid(payload)),
  run_id  INTEGER NOT NULL REFERENCES ingest_runs (id)
);

CREATE TABLE IF NOT EXISTS manufacturers (
  id   TEXT PRIMARY KEY,
  name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS starships (
  id                  TEXT PRIMARY KEY,
  name                TEXT NOT NULL,
  model               TEXT NOT NULL,
  class               TEXT NOT NULL,
  manufacturer_credit TEXT NOT NULL,
  crew_min            INTEGER,
  crew_max            INTEGER,
  passengers_min      INTEGER,
  passengers_max      INTEGER,
  cost_in_credits     INTEGER,
  length_meters       REAL,
  hyperdrive_rating   REAL,
  CHECK ((crew_min IS NULL) = (crew_max IS NULL)),
  CHECK ((passengers_min IS NULL) = (passengers_max IS NULL))
);

CREATE TABLE IF NOT EXISTS starship_manufacturers (
  starship_id     TEXT    NOT NULL REFERENCES starships (id) ON DELETE CASCADE,
  manufacturer_id TEXT    NOT NULL REFERENCES manufacturers (id),
  position        INTEGER NOT NULL,
  PRIMARY KEY (starship_id, manufacturer_id)
);

-- Pictures outlive a re-map: keyed by Starship id, replaced only when a fetch succeeds.
CREATE TABLE IF NOT EXISTS pictures (
  starship_id  TEXT PRIMARY KEY,
  credit_title TEXT NOT NULL,
  credit_url   TEXT NOT NULL,
  source_url   TEXT NOT NULL,
  content_type TEXT NOT NULL CHECK (content_type LIKE 'image/%'),
  data         BLOB NOT NULL,
  fetched_at   TEXT NOT NULL
);

-- Replicas (3D models), like pictures: keyed by Starship id, replaced only on a good fetch.
CREATE TABLE IF NOT EXISTS replicas (
  starship_id TEXT PRIMARY KEY,
  title       TEXT NOT NULL,
  creator     TEXT NOT NULL,
  license     TEXT NOT NULL,
  source_url  TEXT NOT NULL,
  data        BLOB NOT NULL CHECK (substr(data, 1, 4) = CAST('glTF' AS BLOB)),
  fetched_at  TEXT NOT NULL
);

-- Wookieepedia articles exactly as published, mapped (with SWAPI's payloads) into Factions.
CREATE TABLE IF NOT EXISTS raw_articles (
  starship_id TEXT PRIMARY KEY,
  title       TEXT NOT NULL,
  wikitext    TEXT NOT NULL,
  fetched_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS factions (
  id   TEXT PRIMARY KEY,
  name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS starship_factions (
  starship_id TEXT    NOT NULL REFERENCES starships (id) ON DELETE CASCADE,
  faction_id  TEXT    NOT NULL REFERENCES factions (id),
  position    INTEGER NOT NULL,
  PRIMARY KEY (starship_id, faction_id)
);
