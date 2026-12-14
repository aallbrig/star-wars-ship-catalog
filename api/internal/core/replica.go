package core

import (
	"context"
	"errors"
)

// Replica is a 3D model of a Starship, credited to its creator under its license.
type Replica struct {
	Title     string
	Creator   string
	License   string
	SourceURL string
}

// ErrNoReplica is returned when a Starship has no replica.
var ErrNoReplica = errors.New("no replica")

// ReplicaRepository is where Starship replicas are kept (a driven port).
type ReplicaRepository interface {
	// ReplicaFile returns the glTF binary of the Starship with id, or ErrNoReplica.
	ReplicaFile(ctx context.Context, starshipID string) ([]byte, error)
}
