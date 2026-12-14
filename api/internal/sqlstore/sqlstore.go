// Package sqlstore keeps the catalog in SQLite: the raw payloads an ingest run landed, and the
// domain Starships and Manufacturers mapped from them. The API opens it read-only.
package sqlstore

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"time"

	_ "modernc.org/sqlite" // registers the pure-Go "sqlite" driver

	"github.com/aallbrig/developer_town_interview/api/internal/core"
)

//go:embed schema.sql
var schema string

// RawRecord is one payload exactly as the source published it.
type RawRecord struct {
	UID     string
	Payload []byte
}

// Store is a SQLite-backed catalog.
type Store struct {
	db *sql.DB
}

var _ core.StarshipRepository = (*Store)(nil)

// ErrEmpty is returned by RawRecords when nothing has been landed yet.
var ErrEmpty = errors.New("no raw records landed")

func dsn(path string, readOnly bool) string {
	q := url.Values{}
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "busy_timeout(5000)")
	if readOnly {
		q.Set("mode", "ro")
	}

	return "file:" + path + "?" + q.Encode()
}

// Open opens (creating if needed) the database at path for writing and applies the schema.
func Open(ctx context.Context, path string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn(path, false))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	db.SetMaxOpenConns(1)
	_, err = db.ExecContext(ctx, schema)
	if err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("apply schema: %w", err)
	}

	return &Store{db: db}, nil
}

// OpenReadOnly opens an existing database at path for reading.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn(path, true))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	err = db.PingContext(ctx)
	if err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("open %s read-only: %w", path, err)
	}

	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error {
	err := s.db.Close()
	if err != nil {
		return fmt.Errorf("close store: %w", err)
	}

	return nil
}

func rollback(tx *sql.Tx) {
	_ = tx.Rollback() // a no-op after Commit
}

// LandRaw replaces the raw payloads with records in a new ingest run and returns the run's id.
func (s *Store) LandRaw(ctx context.Context, source string, records []RawRecord) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin: %w", err)
	}
	defer rollback(tx)
	res, err := tx.ExecContext(ctx,
		`INSERT INTO ingest_runs (source, started_at, records) VALUES (?, ?, ?)`,
		source, time.Now().UTC().Format(time.RFC3339), len(records))
	if err != nil {
		return 0, fmt.Errorf("record run: %w", err)
	}
	runID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("run id: %w", err)
	}
	_, err = tx.ExecContext(ctx, `DELETE FROM raw_starships`)
	if err != nil {
		return 0, fmt.Errorf("clear raw: %w", err)
	}
	for _, r := range records {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO raw_starships (uid, payload, run_id) VALUES (?, ?, ?)`, r.UID, string(r.Payload), runID)
		if err != nil {
			return 0, fmt.Errorf("land %s: %w", r.UID, err)
		}
	}
	err = tx.Commit()
	if err != nil {
		return 0, fmt.Errorf("commit raw: %w", err)
	}

	return runID, nil
}

// RawRecords returns the landed payloads ordered by uid, or ErrEmpty.
func (s *Store) RawRecords(ctx context.Context) ([]RawRecord, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT uid, payload FROM raw_starships ORDER BY uid`)
	if err != nil {
		return nil, fmt.Errorf("query raw: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var records []RawRecord
	for rows.Next() {
		var r RawRecord
		var payload string
		err = rows.Scan(&r.UID, &payload)
		if err != nil {
			return nil, fmt.Errorf("scan raw: %w", err)
		}
		r.Payload = []byte(payload)
		records = append(records, r)
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read raw: %w", err)
	}
	if len(records) == 0 {
		return nil, ErrEmpty
	}

	return records, nil
}

// LatestRunID returns the newest ingest run's id, or ErrEmpty.
func (s *Store) LatestRunID(ctx context.Context) (int64, error) {
	var id sql.NullInt64
	err := s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM ingest_runs`).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("latest run: %w", err)
	}
	if !id.Valid {
		return 0, ErrEmpty
	}

	return id.Int64, nil
}
