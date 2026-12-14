package ingest

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aallbrig/developer_town_interview/api/internal/replicas"
	"github.com/aallbrig/developer_town_interview/api/internal/sqlstore"
)

// ReplicaSource yields Starship replicas; it may return some replicas and an error together.
type ReplicaSource interface {
	FetchReplicas(ctx context.Context, sources map[string]replicas.Source) ([]replicas.Replica, error)
}

// ReplicaStore is where replicas are kept.
type ReplicaStore interface {
	SaveReplicas(ctx context.Context, replicas []sqlstore.ReplicaRecord) error
}

// Replicas fetches each listed Starship's replica and saves those it gets; like pictures, a
// replica it cannot get is logged and skipped, keeping any earlier copy.
func Replicas(
	ctx context.Context, store ReplicaStore, source ReplicaSource, sources map[string]replicas.Source,
	log *slog.Logger,
) (int, error) {
	fetched, err := source.FetchReplicas(ctx, sources)
	if err != nil {
		log.WarnContext(ctx, "some replicas could not be fetched",
			slog.Int("fetched", len(fetched)), slog.Int("wanted", len(sources)), slog.Any("err", err))
	}
	records := make([]sqlstore.ReplicaRecord, 0, len(fetched))
	for _, r := range fetched {
		records = append(records, sqlstore.ReplicaRecord{
			StarshipID: r.StarshipID, Title: r.Title, Creator: r.Creator, License: r.License,
			SourceURL: r.SourceURL, Data: r.Data,
		})
	}
	err = store.SaveReplicas(ctx, records)
	if err != nil {
		return 0, fmt.Errorf("save replicas: %w", err)
	}

	return len(records), nil
}
