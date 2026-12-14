package swapi_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/swapi"
)

func TestFetchRecordsServesSnapshot(t *testing.T) {
	t.Parallel()
	body, err := os.ReadFile("testdata/starships.json")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/starships" || r.URL.Query().Get("expanded") != "true" {
			http.NotFound(w, r)

			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	records, err := swapi.NewClient(srv.URL+"/api", srv.Client()).FetchRecords(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 36 {
		t.Errorf("records = %d, want 36", len(records))
	}
}

func TestFetchRecordsFollowsPagination(t *testing.T) {
	t.Parallel()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next := "null"
		if r.URL.Query().Get("page") == "1" {
			next = fmt.Sprintf("%q", srv.URL+"/api/starships?expanded=true&page=2&limit=100")
		}
		_, _ = fmt.Fprintf(w, `{"message":"ok","next":%s,"results":[{"uid":%q,"properties":{}}]}`,
			next, r.URL.Query().Get("page"))
	}))
	t.Cleanup(srv.Close)
	records, err := swapi.NewClient(srv.URL+"/api", srv.Client()).FetchRecords(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].UID != "1" || records[1].UID != "2" {
		t.Errorf("records = %+v, want uids 1 and 2", records)
	}
}

func TestFetchRecordsErrors(t *testing.T) {
	t.Parallel()
	cases := map[string]http.HandlerFunc{
		"status": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) },
		"message": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"message":"rate limited","results":[]}`))
		},
	}
	for name, handler := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(handler)
			t.Cleanup(srv.Close)
			_, err := swapi.NewClient(srv.URL, srv.Client()).FetchRecords(t.Context())
			if !errors.Is(err, swapi.ErrResponse) {
				t.Errorf("err = %v, want ErrResponse", err)
			}
		})
	}
}

func TestFetchRecordsBadJSON(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{`))
	}))
	t.Cleanup(srv.Close)
	_, err := swapi.NewClient(srv.URL, srv.Client()).FetchRecords(t.Context())
	if err == nil {
		t.Error("want an error for a truncated body")
	}
}
