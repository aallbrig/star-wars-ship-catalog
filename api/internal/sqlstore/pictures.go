package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
)

var _ core.PictureRepository = (*Store)(nil)

// PictureRecord is a fetched picture of one Starship.
type PictureRecord struct {
	StarshipID  string
	CreditTitle string
	CreditURL   string
	SourceURL   string
	ContentType string
	Data        []byte
}

// SavePictures stores pictures, replacing any earlier picture of the same Starship and keeping
// the rest, so a partial fetch never loses pictures already held.
func (s *Store) SavePictures(ctx context.Context, pictures []PictureRecord) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer rollback(tx)
	now := time.Now().UTC().Format(time.RFC3339)
	for _, p := range pictures {
		_, err = tx.ExecContext(ctx, `INSERT INTO pictures
			(starship_id, credit_title, credit_url, source_url, content_type, data, fetched_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (starship_id) DO UPDATE SET credit_title = excluded.credit_title,
				credit_url = excluded.credit_url, source_url = excluded.source_url,
				content_type = excluded.content_type, data = excluded.data, fetched_at = excluded.fetched_at`,
			p.StarshipID, p.CreditTitle, p.CreditURL, p.SourceURL, p.ContentType, p.Data, now)
		if err != nil {
			return fmt.Errorf("save picture of %s: %w", p.StarshipID, err)
		}
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("commit pictures: %w", err)
	}

	return nil
}

// PictureFile returns the image of the Starship with id, or core.ErrNoPicture.
func (s *Store) PictureFile(ctx context.Context, starshipID string) (core.PictureFile, error) {
	var f core.PictureFile
	err := s.db.QueryRowContext(ctx,
		`SELECT content_type, data FROM pictures WHERE starship_id = ?`, starshipID,
	).Scan(&f.ContentType, &f.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return core.PictureFile{}, core.ErrNoPicture
	}
	if err != nil {
		return core.PictureFile{}, fmt.Errorf("read picture of %s: %w", starshipID, err)
	}

	return f, nil
}
