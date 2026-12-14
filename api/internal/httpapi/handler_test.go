package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
	"github.com/aallbrig/developer_town_interview/api/internal/httpapi"
	"github.com/aallbrig/developer_town_interview/api/internal/memstore"
	"github.com/aallbrig/developer_town_interview/api/internal/swapi"
)

var errNoUser = httpapi.ErrUnauthenticated

type rejectAll struct{}

func (rejectAll) Authenticate(*http.Request) (httpapi.Principal, error) {
	return httpapi.Principal{}, errNoUser
}

type failingRepo struct{}

var errStore = errors.New("store down")

func (failingRepo) Starships(context.Context) ([]core.Starship, error) { return nil, errStore }

func (failingRepo) PictureFile(context.Context, string) (core.PictureFile, error) {
	return core.PictureFile{}, errStore
}

func (failingRepo) ReplicaFile(context.Context, string) ([]byte, error) { return nil, errStore }

type catalogStore = httpapi.Store

// withPicture is a catalog holding one picture, of the X-wing.
type withPicture struct {
	memstore.Store
}

func (w withPicture) Starships(ctx context.Context) ([]core.Starship, error) {
	all, err := w.Store.Starships(ctx)
	for i := range all {
		if all[i].ID == "12" {
			all[i].Picture = &core.Picture{CreditTitle: "T-65 X-wing starfighter", CreditURL: "https://wiki/T-65"}
		}
	}

	return all, err
}

func (withPicture) PictureFile(_ context.Context, id string) (core.PictureFile, error) {
	if id != "12" {
		return core.PictureFile{}, core.ErrNoPicture
	}

	return core.PictureFile{ContentType: "image/png", Data: []byte("png")}, nil
}

var luke = httpapi.DevAuthenticator{User: httpapi.Principal{Email: "luke@rebellion.example", Name: "Luke"}}

func snapshotRepo(t *testing.T) memstore.Store {
	t.Helper()
	f, err := os.Open("../swapi/testdata/starships.json")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	records, err := swapi.DecodeSnapshot(f)
	if err != nil {
		t.Fatal(err)
	}
	starships, err := swapi.Map(records)
	if err != nil {
		t.Fatal(err)
	}

	return memstore.New(starships)
}

type response struct {
	status      int
	contentType string
	header      http.Header
}

func serve(
	t *testing.T, repo catalogStore, auth httpapi.Authenticator, target string,
) (response, []byte) {
	t.Helper()
	log := slog.New(slog.DiscardHandler)
	handler, err := httpapi.NewHandler(httpapi.NewServer(repo, log), auth, log)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, http.NoBody))
	body, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatal(err)
	}

	return response{status: rec.Code, contentType: rec.Header().Get("Content-Type"), header: rec.Header()}, body
}

func decode[T any](t *testing.T, body []byte) T {
	t.Helper()
	var v T
	err := json.Unmarshal(body, &v)
	if err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}

	return v
}

func expect(t *testing.T, resp response, status int, contentType string) {
	t.Helper()
	if resp.status != status {
		t.Errorf("status = %d, want %d", resp.status, status)
	}
	if resp.contentType != contentType {
		t.Errorf("content type = %q, want %q", resp.contentType, contentType)
	}
}

func TestListStarshipsAll(t *testing.T) {
	t.Parallel()
	resp, body := serve(t, snapshotRepo(t), luke, "/api/starships")
	expect(t, resp, http.StatusOK, "application/json")
	list := decode[httpapi.StarshipList](t, body)
	if len(list.Items) != 36 || list.Total != 36 {
		t.Errorf("items/total = %d/%d, want 36/36", len(list.Items), list.Total)
	}
}

func TestListStarshipsFiltered(t *testing.T) {
	t.Parallel()
	resp, body := serve(t, snapshotRepo(t), luke, "/api/starships?manufacturer=kuat-drive-yards")
	expect(t, resp, http.StatusOK, "application/json")
	list := decode[httpapi.StarshipList](t, body)
	if list.Total != 36 || len(list.Items) == 0 || len(list.Items) >= 36 {
		t.Fatalf("items/total = %d/%d, want a strict subset of 36", len(list.Items), list.Total)
	}
	for _, s := range list.Items {
		if !strings.Contains(s.ManufacturerCredit, "Kuat Drive Yards") {
			t.Errorf("%s (%s) is not built by Kuat Drive Yards", s.Name, s.ManufacturerCredit)
		}
	}
}

func TestListStarshipsRejectsBadInput(t *testing.T) {
	t.Parallel()
	for name, target := range map[string]string{
		"pattern": "/api/starships?manufacturer=Not_A_Slug",
		"unknown": "/api/starships?manufacturer=acme",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			resp, body := serve(t, snapshotRepo(t), luke, target)
			expect(t, resp, http.StatusBadRequest, "application/problem+json")
			if p := decode[httpapi.Problem](t, body); p.Status != http.StatusBadRequest || p.Detail == nil {
				t.Errorf("problem = %+v", p)
			}
		})
	}
}

func TestProtectedRoutesRequireAUser(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"/api/starships", "/api/me", "/api/nope"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			resp, _ := serve(t, snapshotRepo(t), rejectAll{}, target)
			expect(t, resp, http.StatusUnauthorized, "application/problem+json")
		})
	}
}

func TestResponsesCannotRunAsPages(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"/api/starships/12/picture", "/api/starships", "/api/nope"} {
		resp, _ := serve(t, withPicture{snapshotRepo(t)}, luke, target)
		if csp := resp.header.Get("Content-Security-Policy"); !strings.Contains(csp, "sandbox") ||
			!strings.Contains(csp, "default-src 'none'") || resp.header.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: CSP %q, nosniff %q", target, csp, resp.header.Get("X-Content-Type-Options"))
		}
	}
}

func TestHealthIsPublic(t *testing.T) {
	t.Parallel()
	resp, body := serve(t, snapshotRepo(t), rejectAll{}, "/api/health")
	expect(t, resp, http.StatusOK, "application/json")
	if h := decode[httpapi.Health](t, body); h.Starships != 36 {
		t.Errorf("health = %+v", h)
	}
}

func TestCurrentUser(t *testing.T) {
	t.Parallel()
	resp, body := serve(t, snapshotRepo(t), luke, "/api/me")
	expect(t, resp, http.StatusOK, "application/json")
	if u := decode[httpapi.User](t, body); u.Email != "luke@rebellion.example" || u.Name != "Luke" {
		t.Errorf("user = %+v", u)
	}
}

func TestUnknownRouteIsJSON404(t *testing.T) {
	t.Parallel()
	resp, _ := serve(t, snapshotRepo(t), luke, "/api/nope")
	expect(t, resp, http.StatusNotFound, "application/problem+json")
}

func TestStoreFailures(t *testing.T) {
	t.Parallel()
	cases := map[string]int{
		"/api/starships": http.StatusInternalServerError,
		"/api/health":    http.StatusServiceUnavailable,
	}
	for target, status := range cases {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			resp, _ := serve(t, failingRepo{}, luke, target)
			expect(t, resp, status, "application/problem+json")
		})
	}
}

func TestStarshipPicture(t *testing.T) {
	t.Parallel()
	repo := withPicture{snapshotRepo(t)}
	resp, body := serve(t, repo, luke, "/api/starships/12/picture")
	expect(t, resp, http.StatusOK, "image/png")
	if string(body) != "png" {
		t.Errorf("body = %q", body)
	}
	_, body = serve(t, repo, luke, "/api/starships?manufacturer=incom-corporation")
	list := decode[httpapi.StarshipList](t, body)
	for _, s := range list.Items {
		want := s.Id == "12"
		if (s.Picture != nil) != want {
			t.Errorf("starship %s picture = %+v", s.Id, s.Picture)
		}
		if want && s.Picture.Url != "/api/starships/12/picture" {
			t.Errorf("picture url = %q", s.Picture.Url)
		}
	}
}

func TestStarshipPictureErrors(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		repo   catalogStore
		target string
		status int
	}{
		"no picture": {withPicture{snapshotRepo(t)}, "/api/starships/10/picture", http.StatusNotFound},
		"bad id":     {withPicture{snapshotRepo(t)}, "/api/starships/x-wing/picture", http.StatusBadRequest},
		"store down": {failingRepo{}, "/api/starships/12/picture", http.StatusInternalServerError},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			resp, _ := serve(t, c.repo, luke, c.target)
			expect(t, resp, c.status, "application/problem+json")
		})
	}
}

func TestStarshipReplica(t *testing.T) {
	t.Parallel()
	resp, _ := serve(t, snapshotRepo(t), luke, "/api/starships/12/replica")
	expect(t, resp, http.StatusNotFound, "application/problem+json")
	resp, _ = serve(t, failingRepo{}, luke, "/api/starships/12/replica")
	expect(t, resp, http.StatusInternalServerError, "application/problem+json")
	resp, body := serve(t, withReplica{snapshotRepo(t)}, luke, "/api/starships/12/replica")
	expect(t, resp, http.StatusOK, "model/gltf-binary")
	if string(body) != "glTF" {
		t.Errorf("body = %q", body)
	}
}

type withReplica struct {
	memstore.Store
}

func (withReplica) ReplicaFile(context.Context, string) ([]byte, error) { return []byte("glTF"), nil }

func TestListStarshipsFacets(t *testing.T) {
	t.Parallel()
	_, body := serve(t, snapshotRepo(t), luke, "/api/starships?type=starfighter")
	list := decode[httpapi.StarshipList](t, body)
	if len(list.Items) != 11 || len(list.Facets.Manufacturer) != 26 || len(list.Facets.Faction) != 0 {
		t.Errorf("items = %d, manufacturers = %d, factions = %+v",
			len(list.Items), len(list.Facets.Manufacturer), list.Facets.Faction)
	}
	for _, o := range list.Facets.Size {
		if o.Id == "over-10km" && o.StarshipCount != 0 {
			t.Errorf("a starfighter over 10 km: %+v", o)
		}
	}
	for _, target := range []string{
		"/api/starships?faction=galactic-empire", // a snapshot without articles has no factions
		"/api/starships?faction=Not_A_Slug",
		"/api/starships?type=walker",
		"/api/starships?sort=mass",
	} {
		resp, _ := serve(t, snapshotRepo(t), luke, target)
		expect(t, resp, http.StatusBadRequest, "application/problem+json")
	}
}

func TestListStarshipsSearchAndSort(t *testing.T) {
	t.Parallel()
	_, body := serve(t, snapshotRepo(t), luke, "/api/starships?q=x-wing&sort=name&order=desc")
	list := decode[httpapi.StarshipList](t, body)
	if len(list.Items) != 1 || list.Items[0].Name != "X-wing" {
		t.Errorf("items = %+v", list.Items)
	}
}

func TestListStarshipsSmallestFirst(t *testing.T) {
	t.Parallel()
	_, body := serve(t, snapshotRepo(t), luke, "/api/starships")
	list := decode[httpapi.StarshipList](t, body)
	last := -1.0
	for _, s := range list.Items {
		if s.LengthMeters == nil {
			continue
		}
		if *s.LengthMeters < last {
			t.Fatalf("%s (%v m) listed after a %v m ship", s.Name, *s.LengthMeters, last)
		}
		last = *s.LengthMeters
	}
}
