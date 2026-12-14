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
}

func serve(
	t *testing.T, repo core.StarshipRepository, auth httpapi.Authenticator, target string,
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

	return response{status: rec.Code, contentType: rec.Header().Get("Content-Type")}, body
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

func TestListManufacturers(t *testing.T) {
	t.Parallel()
	resp, body := serve(t, snapshotRepo(t), luke, "/api/manufacturers")
	expect(t, resp, http.StatusOK, "application/json")
	if list := decode[httpapi.ManufacturerList](t, body); len(list.Items) != 26 {
		t.Errorf("manufacturers = %d, want 26", len(list.Items))
	}
}

func TestProtectedRoutesRequireAUser(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"/api/starships", "/api/manufacturers", "/api/me", "/api/nope"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			resp, _ := serve(t, snapshotRepo(t), rejectAll{}, target)
			expect(t, resp, http.StatusUnauthorized, "application/problem+json")
		})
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
		"/api/starships":     http.StatusInternalServerError,
		"/api/manufacturers": http.StatusInternalServerError,
		"/api/health":        http.StatusServiceUnavailable,
	}
	for target, status := range cases {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			resp, _ := serve(t, failingRepo{}, luke, target)
			expect(t, resp, status, "application/problem+json")
		})
	}
}
