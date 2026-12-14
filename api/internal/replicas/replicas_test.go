package replicas_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/replicas"
)

func TestSourcesAreCredited(t *testing.T) {
	t.Parallel()
	for id, s := range replicas.Sources {
		if !strings.HasPrefix(s.GLB, "https://") || !strings.HasPrefix(s.SourceURL, "https://") ||
			s.Title == "" || s.Creator == "" || s.License == "" {
			t.Errorf("starship %s: incomplete source %+v", id, s)
		}
	}
}

func TestFetchReplicasKeepsOnlyGLTF(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/xwing.glb":
			_, _ = w.Write([]byte("glTF\x02\x00\x00\x00rest"))
		case "/html.glb":
			_, _ = w.Write([]byte("<html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	sources := map[string]replicas.Source{
		"12": {GLB: srv.URL + "/xwing.glb", Title: "X", Creator: "C", License: "CC-BY 3.0", SourceURL: "https://p"},
		"3":  {GLB: srv.URL + "/html.glb"},
		"9":  {GLB: srv.URL + "/missing.glb"},
	}
	got, err := replicas.NewClient(srv.Client()).FetchReplicas(t.Context(), sources)
	if !errors.Is(err, replicas.ErrResponse) {
		t.Errorf("err = %v, want ErrResponse for the HTML and the missing file", err)
	}
	if len(got) != 1 || got[0].StarshipID != "12" || got[0].Creator != "C" ||
		!strings.HasPrefix(string(got[0].Data), "glTF") {
		t.Errorf("replicas = %+v", got)
	}
}
