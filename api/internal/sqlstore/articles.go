package sqlstore

import (
	"context"
	"fmt"
	"time"
)

// RawArticle is one Starship's encyclopedia article exactly as published.
type RawArticle struct {
	StarshipID string
	Title      string
	Wikitext   string
}

// LandArticles stores articles, replacing earlier copies of the same Starships' articles and
// keeping the rest, so a partial fetch never loses what was landed before.
func (s *Store) LandArticles(ctx context.Context, articles []RawArticle) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer rollback(tx)
	now := time.Now().UTC().Format(time.RFC3339)
	for _, a := range articles {
		_, err = tx.ExecContext(ctx, `INSERT INTO raw_articles (starship_id, title, wikitext, fetched_at)
			VALUES (?, ?, ?, ?) ON CONFLICT (starship_id) DO UPDATE SET title = excluded.title,
			wikitext = excluded.wikitext, fetched_at = excluded.fetched_at`,
			a.StarshipID, a.Title, a.Wikitext, now)
		if err != nil {
			return fmt.Errorf("land article of %s: %w", a.StarshipID, err)
		}
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("commit articles: %w", err)
	}

	return nil
}

// RawArticles returns the landed articles by Starship id (empty when none were landed).
func (s *Store) RawArticles(ctx context.Context) (map[string]RawArticle, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT starship_id, title, wikitext FROM raw_articles`)
	if err != nil {
		return nil, fmt.Errorf("query articles: %w", err)
	}
	defer func() { _ = rows.Close() }()
	articles := map[string]RawArticle{}
	for rows.Next() {
		var a RawArticle
		err = rows.Scan(&a.StarshipID, &a.Title, &a.Wikitext)
		if err != nil {
			return nil, fmt.Errorf("scan article: %w", err)
		}
		articles[a.StarshipID] = a
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read articles: %w", err)
	}

	return articles, nil
}
