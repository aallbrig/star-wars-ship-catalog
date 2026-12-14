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
			if r.URL.Query().Get("prop") != "pageimages" {
				http.Error(w, "bad query", http.StatusBadRequest)

				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"query":{
				"redirects":[{"from":"X-wing","to":"T-65 X-wing starfighter"}],
				"pages":{
					"1":{"title":"T-65 X-wing starfighter","thumbnail":{"source":"` + srv.URL + `/img/xwing.png"}},
					"2":{"title":"Millennium Falcon","thumbnail":{"source":"` + srv.URL + `/img/html"}},
					"-1":{"title":"Nowhere","missing":""}}}}`))
		case "/img/xwing.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("\x89PNG fake"))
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

func TestFetchPicturesKeepsWhatItCanGet(t *testing.T) {
	t.Parallel()
	srv := fakeWiki(t)
	c := wookieepedia.NewClient(srv.URL, srv.Client())
	pictures, err := c.FetchPictures(t.Context(), map[string]string{
		"12": "X-wing", "10": "Millennium Falcon", "99": "Nowhere",
	})
	if !errors.Is(err, wookieepedia.ErrResponse) {
		t.Errorf("err = %v, want ErrResponse for the HTML picture and the missing article", err)
	}
	if len(pictures) != 1 {
		t.Fatalf("pictures = %+v, want only the X-wing", pictures)
	}
	p := pictures[0]
	if p.StarshipID != "12" || p.CreditTitle != "T-65 X-wing starfighter" ||
		p.CreditURL != srv.URL+"/wiki/T-65_X-wing_starfighter" || p.ContentType != "image/png" ||
		string(p.Data) != "\x89PNG fake" {
		t.Errorf("picture = %+v", p)
	}
}

func TestFetchPicturesFailsWhenTheWikiIsDown(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)
	_, err := wookieepedia.NewClient(srv.URL, srv.Client()).FetchPictures(t.Context(), wookieepedia.Pages)
	if !errors.Is(err, wookieepedia.ErrResponse) {
		t.Errorf("err = %v, want ErrResponse", err)
	}
}
