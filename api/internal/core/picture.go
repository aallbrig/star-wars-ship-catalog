package core

import (
	"context"
	"errors"
)

// Picture is a published picture of a Starship and the page it is credited to.
type Picture struct {
	// CreditTitle and CreditURL name the page the picture comes from.
	CreditTitle string
	CreditURL   string
}

// PictureFile is a Picture's image.
type PictureFile struct {
	ContentType string
	Data        []byte
}

// ErrNoPicture is returned when a Starship has no picture.
var ErrNoPicture = errors.New("no picture")

// PictureRepository is where Starship pictures are kept (a driven port).
type PictureRepository interface {
	// PictureFile returns the image of the Starship with id, or ErrNoPicture.
	PictureFile(ctx context.Context, starshipID string) (PictureFile, error)
}
