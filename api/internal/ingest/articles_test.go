package ingest_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/ingest"
	"github.com/aallbrig/developer_town_interview/api/internal/wookieepedia"
)

type articleSource struct {
	articles []wookieepedia.Article
	err      error
}

func (s articleSource) FetchArticles(context.Context, map[string]string) ([]wookieepedia.Article, error) {
	return s.articles, s.err
}

const executorArticle = "{{Starship class\n|affiliation=*[[Galactic Empire]]\n}}"

func TestArticlesGiveStarshipsFactionsThatSurviveAFailedFetch(t *testing.T) {
	t.Parallel()
	store := openStore(t)
	quiet := slog.New(slog.DiscardHandler)
	_, err := ingest.Run(t.Context(), store, quiet, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	source := articleSource{articles: []wookieepedia.Article{
		{StarshipID: "15", Title: "Executor", Wikitext: executorArticle},
	}}
	_, err = ingest.Articles(t.Context(), store, source, nil, quiet)
	if err != nil {
		t.Fatal(err)
	}
	// A later fetch that gets nothing keeps the landed article, so the Factions stay.
	_, err = ingest.Articles(t.Context(), store, articleSource{err: errWikiFlaky}, nil, quiet)
	if err != nil {
		t.Fatal(err)
	}
	starships, err := store.Starships(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range starships {
		want := 0
		if s.ID == "15" {
			want = 1
		}
		if len(s.Factions) != want {
			t.Errorf("starship %s factions = %+v", s.ID, s.Factions)
		}
	}
}
