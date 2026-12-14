package ingest_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
	"github.com/aallbrig/developer_town_interview/api/internal/ingest"
	"github.com/aallbrig/developer_town_interview/api/internal/replicas"
	"github.com/aallbrig/developer_town_interview/api/internal/wookieepedia"
)

var errFlaky = errors.New("flaky")

// fakeWiki serves its pages and a picture for any page with an image, or fails throughout.
type fakeWiki struct {
	pages []wookieepedia.Page
	err   error
}

func (w fakeWiki) FetchPages(context.Context, map[string]string) ([]wookieepedia.Page, error) {
	return w.pages, w.err
}

func (w fakeWiki) FetchPicture(_ context.Context, p wookieepedia.Page) (wookieepedia.Picture, error) {
	if p.ImageURL == "" {
		return wookieepedia.Picture{}, errFlaky
	}

	return wookieepedia.Picture{
		StarshipID: p.StarshipID, CreditTitle: p.Title, CreditURL: "https://wiki/" + p.Title,
		SourceURL: p.ImageURL, ContentType: "image/png", Data: []byte("png"),
	}, nil
}

type fakeReplicas struct {
	replicas []replicas.Replica
	err      error
}

func (r fakeReplicas) FetchReplicas(context.Context, map[string]replicas.Source) ([]replicas.Replica, error) {
	return r.replicas, r.err
}

var xwingReplica = replicas.Replica{
	Source:     replicas.Source{Title: "X", Creator: "Ross B", License: "CC-BY 3.0", SourceURL: "https://p/x"},
	StarshipID: "12", Data: []byte("glTF-xwing"),
}

func TestEnrichAddsFactionsPicturesAndReplicasThatSurviveAFailedFetch(t *testing.T) {
	t.Parallel()
	store := openStore(t)
	quiet := slog.New(slog.DiscardHandler)
	_, err := ingest.Run(t.Context(), store, quiet, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	good := ingest.Enrichment{
		Wiki: fakeWiki{pages: []wookieepedia.Page{
			{StarshipID: "15", Title: "Executor", Wikitext: "{{Starship class\n|affiliation=*[[Galactic Empire]]\n}}"},
			{StarshipID: "12", Title: "T-65 X-wing starfighter", ImageURL: "https://img/x.png"},
		}},
		Replicas: fakeReplicas{replicas: []replicas.Replica{xwingReplica}},
	}
	got, err := ingest.Enrich(t.Context(), store, good, quiet)
	if err != nil || got != (ingest.Enriched{Articles: 2, Pictures: 1, Replicas: 1}) {
		t.Fatalf("enriched = %+v, %v", got, err)
	}
	flaky := ingest.Enrichment{Wiki: fakeWiki{err: errFlaky}, Replicas: fakeReplicas{err: errFlaky}}
	got, err = ingest.Enrich(t.Context(), store, flaky, quiet)
	if err != nil || got != (ingest.Enriched{}) {
		t.Fatalf("flaky enrich = %+v, %v", got, err)
	}
	_, err = ingest.Remap(t.Context(), store)
	if err != nil {
		t.Fatal(err)
	}

	starships, err := store.Starships(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range starships {
		if (len(s.Factions) == 1) != (s.ID == "15") {
			t.Errorf("starship %s factions = %+v", s.ID, s.Factions)
		}
		if (s.Picture != nil) != (s.ID == "12") || (s.Replica != nil) != (s.ID == "12") {
			t.Errorf("starship %s picture = %+v, replica = %+v", s.ID, s.Picture, s.Replica)
		}
	}
	file, err := store.PictureFile(t.Context(), "12")
	if err != nil || string(file.Data) != "png" || file.ContentType != "image/png" {
		t.Errorf("picture = %+v, %v", file, err)
	}
	_, err = store.PictureFile(t.Context(), "10")
	if !errors.Is(err, core.ErrNoPicture) {
		t.Errorf("err = %v, want ErrNoPicture", err)
	}
	data, err := store.ReplicaFile(t.Context(), "12")
	if err != nil || string(data) != "glTF-xwing" {
		t.Errorf("replica = %q, %v", data, err)
	}
}

func TestEnrichFailsWhenTheStoreRejectsAReplica(t *testing.T) {
	t.Parallel()
	store := openStore(t)
	quiet := slog.New(slog.DiscardHandler)
	_, err := ingest.Run(t.Context(), store, quiet, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	bad := replicas.Replica{StarshipID: "12", Data: []byte("<html>")}
	_, err = ingest.Enrich(t.Context(), store, ingest.Enrichment{
		Wiki: fakeWiki{}, Replicas: fakeReplicas{replicas: []replicas.Replica{bad}},
	}, quiet)
	if err == nil {
		t.Error("want the store's glTF check to reject an HTML page")
	}
}
