package ingest_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
	"github.com/aallbrig/developer_town_interview/api/internal/ingest"
	"github.com/aallbrig/developer_town_interview/api/internal/wookieepedia"
)

var errWikiFlaky = errors.New("wiki flaky")

type pictureSource struct {
	pictures []wookieepedia.Picture
	err      error
}

func (s pictureSource) FetchPictures(context.Context, map[string]string) ([]wookieepedia.Picture, error) {
	return s.pictures, s.err
}

func xwing(data string) wookieepedia.Picture {
	return wookieepedia.Picture{
		StarshipID: "12", CreditTitle: "T-65 X-wing starfighter", CreditURL: "https://wiki/T-65",
		SourceURL: "https://img/x.png", ContentType: "image/png", Data: []byte(data),
	}
}

func TestPicturesSavesWhatArrivedAndKeepsOlderCopies(t *testing.T) {
	t.Parallel()
	store := openStore(t)
	_, err := ingest.Run(t.Context(), store, slog.New(slog.DiscardHandler), snapshot)
	if err != nil {
		t.Fatal(err)
	}
	quiet := slog.New(slog.DiscardHandler)
	n, err := ingest.Pictures(t.Context(), store, pictureSource{pictures: []wookieepedia.Picture{xwing("v1")}},
		wookieepedia.Pages, quiet)
	if err != nil || n != 1 {
		t.Fatalf("first fetch: n = %d, err = %v", n, err)
	}
	// A later fetch that gets nothing keeps the earlier picture.
	n, err = ingest.Pictures(t.Context(), store, pictureSource{err: errWikiFlaky}, wookieepedia.Pages, quiet)
	if err != nil || n != 0 {
		t.Fatalf("failed fetch: n = %d, err = %v", n, err)
	}
	file, err := store.PictureFile(t.Context(), "12")
	if err != nil || string(file.Data) != "v1" || file.ContentType != "image/png" {
		t.Errorf("picture = %+v, %v", file, err)
	}
	_, err = store.PictureFile(t.Context(), "10")
	if !errors.Is(err, core.ErrNoPicture) {
		t.Errorf("err = %v, want ErrNoPicture", err)
	}
	starships, err := store.Starships(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range starships {
		if (s.Picture != nil) != (s.ID == "12") {
			t.Errorf("starship %s picture = %+v", s.ID, s.Picture)
		}
	}
	// Re-mapping the catalog keeps pictures.
	_, err = ingest.Remap(t.Context(), store)
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.PictureFile(t.Context(), "12")
	if err != nil {
		t.Errorf("after remap: %v", err)
	}
}
