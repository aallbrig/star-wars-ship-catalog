package ingest

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aallbrig/developer_town_interview/api/internal/replicas"
	"github.com/aallbrig/developer_town_interview/api/internal/sqlstore"
	"github.com/aallbrig/developer_town_interview/api/internal/wookieepedia"
)

// Wiki is Wookieepedia: each Starship's article and the picture it leads with. Fetching pages may
// return some pages and an error together.
type Wiki interface {
	FetchPages(ctx context.Context, pages map[string]string) ([]wookieepedia.Page, error)
	FetchPicture(ctx context.Context, page wookieepedia.Page) (wookieepedia.Picture, error)
}

// ReplicaSource yields Starship replicas; it may return some replicas and an error together.
type ReplicaSource interface {
	FetchReplicas(ctx context.Context, sources map[string]replicas.Source) ([]replicas.Replica, error)
}

// EnrichStore is the catalog store plus where articles land and pictures and replicas are kept.
type EnrichStore interface {
	Store
	LandArticles(ctx context.Context, articles []sqlstore.RawArticle) error
	SavePictures(ctx context.Context, pictures []sqlstore.PictureRecord) error
	SaveReplicas(ctx context.Context, replicas []sqlstore.ReplicaRecord) error
}

// Enrichment is where Enrich reads from: the wiki and which article is each Starship's, and the
// replica source and which model is each Starship's.
type Enrichment struct {
	Wiki          Wiki
	Pages         map[string]string
	Replicas      ReplicaSource
	ReplicaModels map[string]replicas.Source
}

// Enriched counts what Enrich saved.
type Enriched struct {
	Articles, Pictures, Replicas int
}

// Enrich lands each Starship's article untouched and re-maps the catalog (so Starships pick up
// their Factions), then saves the pictures the articles lead with and the replicas. Anything it
// cannot get is logged and skipped, keeping any earlier copy: only the store can fail it.
func Enrich(ctx context.Context, store EnrichStore, from Enrichment, log *slog.Logger) (Enriched, error) {
	pages, err := from.Wiki.FetchPages(ctx, from.Pages)
	warn(ctx, log, "articles", len(pages), len(from.Pages), err)
	articles := make([]sqlstore.RawArticle, 0, len(pages))
	var pictures []sqlstore.PictureRecord
	for _, p := range pages {
		articles = append(articles, sqlstore.RawArticle{StarshipID: p.StarshipID, Title: p.Title, Wikitext: p.Wikitext})
		picture, err := from.Wiki.FetchPicture(ctx, p)
		if err != nil {
			warn(ctx, log, "a picture", 0, 1, err)

			continue
		}
		pictures = append(pictures, sqlstore.PictureRecord(picture))
	}
	fetched, err := from.Replicas.FetchReplicas(ctx, from.ReplicaModels)
	warn(ctx, log, "replicas", len(fetched), len(from.ReplicaModels), err)
	models := make([]sqlstore.ReplicaRecord, 0, len(fetched))
	for _, r := range fetched {
		models = append(models, sqlstore.ReplicaRecord{
			StarshipID: r.StarshipID, Title: r.Title, Creator: r.Creator, License: r.License,
			SourceURL: r.SourceURL, Data: r.Data,
		})
	}

	err = store.LandArticles(ctx, articles)
	if err != nil {
		return Enriched{}, fmt.Errorf("land articles: %w", err)
	}
	_, err = Remap(ctx, store)
	if err != nil {
		return Enriched{}, err
	}
	err = store.SavePictures(ctx, pictures)
	if err != nil {
		return Enriched{}, fmt.Errorf("save pictures: %w", err)
	}
	err = store.SaveReplicas(ctx, models)
	if err != nil {
		return Enriched{}, fmt.Errorf("save replicas: %w", err)
	}

	return Enriched{Articles: len(articles), Pictures: len(pictures), Replicas: len(models)}, nil
}

func warn(ctx context.Context, log *slog.Logger, what string, got, wanted int, err error) {
	if err != nil {
		log.WarnContext(ctx, "could not fetch all "+what+"; keeping earlier copies",
			slog.Int("fetched", got), slog.Int("wanted", wanted), slog.Any("err", err))
	}
}
