// Package memstore is an in-memory StarshipRepository, for tests and snapshot-backed runs.
package memstore

import (
	"context"
	"slices"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
)

// Store holds Starships in memory.
type Store struct {
	starships []core.Starship
}

var (
	_ core.StarshipRepository = Store{}
	_ core.PictureRepository  = Store{}
	_ core.ReplicaRepository  = Store{}
)

// New returns a Store holding starships.
func New(starships []core.Starship) Store {
	return Store{starships: slices.Clone(starships)}
}

// Starships returns a copy of every Starship.
func (s Store) Starships(context.Context) ([]core.Starship, error) {
	return slices.Clone(s.starships), nil
}

// PictureFile reports that an in-memory catalog holds no pictures.
func (Store) PictureFile(context.Context, string) (core.PictureFile, error) {
	return core.PictureFile{}, core.ErrNoPicture
}

// ReplicaFile reports that an in-memory catalog holds no replicas.
func (Store) ReplicaFile(context.Context, string) ([]byte, error) {
	return nil, core.ErrNoReplica
}
