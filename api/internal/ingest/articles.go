package ingest

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aallbrig/developer_town_interview/api/internal/sqlstore"
	"github.com/aallbrig/developer_town_interview/api/internal/wookieepedia"
)

// ArticleSource yields Starships' articles; it may return some articles and an error together.
type ArticleSource interface {
	FetchArticles(ctx context.Context, pages map[string]string) ([]wookieepedia.Article, error)
}

// ArticleStore is where articles land.
type ArticleStore interface {
	Store
	LandArticles(ctx context.Context, articles []sqlstore.RawArticle) error
}

// Articles lands each Starship's Wookieepedia article untouched, then re-maps the catalog so the
// Starships pick up their Factions. An article it cannot get is logged and the earlier copy kept;
// with none at all, the catalog keeps whatever Factions it had.
func Articles(
	ctx context.Context, store ArticleStore, source ArticleSource, pages map[string]string, log *slog.Logger,
) (Result, error) {
	fetched, err := source.FetchArticles(ctx, pages)
	if err != nil {
		log.WarnContext(ctx, "some articles could not be fetched",
			slog.Int("fetched", len(fetched)), slog.Int("wanted", len(pages)), slog.Any("err", err))
	}
	raw := make([]sqlstore.RawArticle, 0, len(fetched))
	for _, a := range fetched {
		raw = append(raw, sqlstore.RawArticle(a))
	}
	err = store.LandArticles(ctx, raw)
	if err != nil {
		return Result{}, fmt.Errorf("land articles: %w", err)
	}

	return Remap(ctx, store)
}
