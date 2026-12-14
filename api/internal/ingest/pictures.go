package ingest

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aallbrig/developer_town_interview/api/internal/sqlstore"
	"github.com/aallbrig/developer_town_interview/api/internal/wookieepedia"
)

// PictureSource yields Starship pictures; it may return some pictures and an error together.
type PictureSource interface {
	FetchPictures(ctx context.Context, pages map[string]string) ([]wookieepedia.Picture, error)
}

// PictureStore is where pictures are kept.
type PictureStore interface {
	SavePictures(ctx context.Context, pictures []sqlstore.PictureRecord) error
}

// Pictures fetches each Starship's picture and saves those it gets. A picture it cannot get is
// logged and skipped, keeping any earlier copy: pictures never fail an ingest run.
func Pictures(
	ctx context.Context, store PictureStore, source PictureSource, pages map[string]string, log *slog.Logger,
) (int, error) {
	fetched, err := source.FetchPictures(ctx, pages)
	if err != nil {
		log.WarnContext(ctx, "some pictures could not be fetched",
			slog.Int("fetched", len(fetched)), slog.Int("wanted", len(pages)), slog.Any("err", err))
	}
	records := make([]sqlstore.PictureRecord, 0, len(fetched))
	for _, p := range fetched {
		records = append(records, sqlstore.PictureRecord(p))
	}
	err = store.SavePictures(ctx, records)
	if err != nil {
		return 0, fmt.Errorf("save pictures: %w", err)
	}

	return len(records), nil
}
