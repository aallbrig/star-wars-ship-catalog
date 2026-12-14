package wookieepedia_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/wookieepedia"
)

func TestEveryStarshipHasAnArticle(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../swapi/testdata/starships.json")
	if err != nil {
		t.Fatal(err)
	}
	var snapshot struct {
		Results []struct {
			UID string `json:"uid"`
		} `json:"results"`
	}
	err = json.Unmarshal(raw, &snapshot)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range snapshot.Results {
		if strings.TrimSpace(wookieepedia.Pages[r.UID]) == "" {
			t.Errorf("starship %s has no Wookieepedia article", r.UID)
		}
	}
	if len(wookieepedia.Pages) != len(snapshot.Results) {
		t.Errorf("%d articles for %d starships", len(wookieepedia.Pages), len(snapshot.Results))
	}
}

// fakeWiki answers the pageimages query and serves the pictures it names.
func fakeWiki(t *testing.T) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api.php":
			if r.URL.Query().Get("prop") != "revisions|pageimages" {
				http.Error(w, "bad query", http.StatusBadRequest)

				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"query":{
				"redirects":[{"from":"X-wing","to":"T-65 X-wing starfighter"}],
				"pages":{
					"1":{"title":"T-65 X-wing starfighter","thumbnail":{"source":"` + srv.URL + `/img/xwing.png"},
						"revisions":[{"slots":{"main":{"*":"{{Starship class}}"}}}]},
					"2":{"title":"Millennium Falcon","thumbnail":{"source":"` + srv.URL + `/img/html"},
						"revisions":[{"slots":{"main":{"*":"falcon"}}}]},
					"-1":{"title":"Nowhere","missing":""}}}}`))
		case "/img/xwing.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("\x89PNG fake"))
		case "/img/script.svg":
			w.Header().Set("Content-Type", "image/svg+xml")
			_, _ = w.Write([]byte("<svg onload='alert(1)'/>"))
		case "/img/html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	return srv
}

func TestFetchPagesKeepsWhatItCanGet(t *testing.T) {
	t.Parallel()
	srv := fakeWiki(t)
	c := wookieepedia.NewClient(srv.URL, srv.Client())
	pages, err := c.FetchPages(t.Context(), map[string]string{
		"12": "X-wing", "10": "Millennium Falcon", "99": "Nowhere",
	})
	if !errors.Is(err, wookieepedia.ErrResponse) {
		t.Errorf("err = %v, want ErrResponse for the missing article", err)
	}
	if len(pages) != 2 || pages[0].StarshipID != "10" || pages[1].StarshipID != "12" {
		t.Fatalf("pages = %+v, want the Falcon and the X-wing", pages)
	}
	xwing := pages[1]
	if xwing.Title != "T-65 X-wing starfighter" || xwing.Wikitext != "{{Starship class}}" ||
		xwing.ImageURL != srv.URL+"/img/xwing.png" {
		t.Errorf("x-wing page = %+v", xwing)
	}

	picture, err := c.FetchPicture(t.Context(), xwing)
	if err != nil || picture.StarshipID != "12" || picture.CreditURL != srv.URL+"/wiki/T-65_X-wing_starfighter" ||
		picture.ContentType != "image/png" || string(picture.Data) != "\x89PNG fake" {
		t.Errorf("picture = %+v, %v", picture, err)
	}
	svg := wookieepedia.Page{Title: "SVG", ImageURL: srv.URL + "/img/script.svg"}
	for _, p := range []wookieepedia.Page{pages[0], {Title: "No image"}, svg} {
		_, err = c.FetchPicture(t.Context(), p)
		if !errors.Is(err, wookieepedia.ErrResponse) {
			t.Errorf("%s: err = %v, want ErrResponse (HTML, SVG, or no image)", p.Title, err)
		}
	}
}

func TestFetchPagesFailsWhenTheWikiIsDown(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)
	_, err := wookieepedia.NewClient(srv.URL, srv.Client()).FetchPages(t.Context(), wookieepedia.Pages)
	if !errors.Is(err, wookieepedia.ErrResponse) {
		t.Errorf("err = %v, want ErrResponse", err)
	}
}
