package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
)

var _ core.ReplicaRepository = (*Store)(nil)

// ReplicaRecord is a fetched 3D model (glTF binary) of one Starship.
type ReplicaRecord struct {
	StarshipID string
	Title      string
	Creator    string
	License    string
	SourceURL  string
	Data       []byte
}

// SaveReplicas stores replicas, replacing any earlier replica of the same Starship.
func (s *Store) SaveReplicas(ctx context.Context, replicas []ReplicaRecord) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer rollback(tx)
	now := time.Now().UTC().Format(time.RFC3339)
	for _, r := range replicas {
		_, err = tx.ExecContext(ctx, `INSERT INTO replicas
			(starship_id, title, creator, license, source_url, data, fetched_at) VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (starship_id) DO UPDATE SET title = excluded.title, creator = excluded.creator,
				license = excluded.license, source_url = excluded.source_url, data = excluded.data,
				fetched_at = excluded.fetched_at`,
			r.StarshipID, r.Title, r.Creator, r.License, r.SourceURL, r.Data, now)
		if err != nil {
			return fmt.Errorf("save replica of %s: %w", r.StarshipID, err)
		}
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("commit replicas: %w", err)
	}

	return nil
}

// ReplicaFile returns the glTF binary of the Starship with id, or core.ErrNoReplica.
func (s *Store) ReplicaFile(ctx context.Context, starshipID string) ([]byte, error) {
	var data []byte
	err := s.db.QueryRowContext(ctx, `SELECT data FROM replicas WHERE starship_id = ?`, starshipID).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, core.ErrNoReplica
	}
	if err != nil {
		return nil, fmt.Errorf("read replica of %s: %w", starshipID, err)
	}

	return data, nil
}
