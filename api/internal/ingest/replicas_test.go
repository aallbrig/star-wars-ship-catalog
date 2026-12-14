package ingest_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
	"github.com/aallbrig/developer_town_interview/api/internal/ingest"
	"github.com/aallbrig/developer_town_interview/api/internal/replicas"
)

type replicaSource struct {
	replicas []replicas.Replica
	err      error
}

func (s replicaSource) FetchReplicas(context.Context, map[string]replicas.Source) ([]replicas.Replica, error) {
	return s.replicas, s.err
}

func TestReplicasSavedAndListed(t *testing.T) {
	t.Parallel()
	store := openStore(t)
	quiet := slog.New(slog.DiscardHandler)
	_, err := ingest.Run(t.Context(), store, quiet, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	xwing := replicas.Replica{
		Source:     replicas.Source{Title: "X", Creator: "Ross B", License: "CC-BY 3.0", SourceURL: "https://p/x"},
		StarshipID: "12", Data: []byte("glTF-xwing"),
	}
	n, err := ingest.Replicas(t.Context(), store, replicaSource{replicas: []replicas.Replica{xwing}}, nil, quiet)
	if err != nil || n != 1 {
		t.Fatalf("n = %d, err = %v", n, err)
	}
	_, err = ingest.Replicas(t.Context(), store, replicaSource{err: errWikiFlaky}, nil, quiet)
	if err != nil {
		t.Fatal(err)
	}
	data, err := store.ReplicaFile(t.Context(), "12")
	if err != nil || string(data) != "glTF-xwing" {
		t.Errorf("replica = %q, %v", data, err)
	}
	_, err = store.ReplicaFile(t.Context(), "10")
	if !errors.Is(err, core.ErrNoReplica) {
		t.Errorf("err = %v, want ErrNoReplica", err)
	}
	starships, err := store.Starships(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range starships {
		if s.ID == "12" && (s.Replica == nil || s.Replica.Creator != "Ross B") {
			t.Errorf("x-wing replica = %+v", s.Replica)
		}
		if s.ID != "12" && s.Replica != nil {
			t.Errorf("starship %s replica = %+v", s.ID, s.Replica)
		}
	}
}

func TestSaveReplicasRejectsNonGLTF(t *testing.T) {
	t.Parallel()
	store := openStore(t)
	bad := replicas.Replica{StarshipID: "12", Data: []byte("<html>")}
	_, err := ingest.Replicas(t.Context(), store, replicaSource{replicas: []replicas.Replica{bad}}, nil,
		slog.New(slog.DiscardHandler))
	if err == nil {
		t.Error("want the store's glTF check to reject an HTML page")
	}
}
