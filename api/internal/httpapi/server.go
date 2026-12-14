package httpapi

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/aallbrig/developer_town_interview/api/internal/core"
)

// Server answers the generated StrictServerInterface from the domain Catalog.
type Server struct {
	catalog  core.Catalog
	repo     core.StarshipRepository
	pictures core.PictureRepository
	replicas core.ReplicaRepository
	log      *slog.Logger
}

// Store is everything the server reads: Starships, their pictures and their replicas.
type Store interface {
	core.StarshipRepository
	core.PictureRepository
	core.ReplicaRepository
}

var _ StrictServerInterface = Server{}

// NewServer returns a Server over store.
func NewServer(store Store, log *slog.Logger) Server {
	return Server{catalog: core.NewCatalog(store), repo: store, pictures: store, replicas: store, log: log}
}

// pictureCache lets browsers keep a picture or replica for a day; both change only when ingest runs.
const pictureCache = "private, max-age=86400"

const maxStatus = 599

func problem(status int, title, detail string) Problem {
	if status < http.StatusContinue || status > maxStatus {
		status = http.StatusInternalServerError
	}
	p := Problem{Status: int32(status), Title: title}
	if detail != "" {
		p.Detail = &detail
	}

	return p
}

// ListStarships implements GET /starships.
func (s Server) ListStarships(
	ctx context.Context, request ListStarshipsRequestObject,
) (ListStarshipsResponseObject, error) {
	var filter core.Filter
	if request.Params.Manufacturer != nil {
		filter.Manufacturer = core.ManufacturerID(*request.Params.Manufacturer)
	}
	if request.Params.Faction != nil {
		filter.Faction = core.FactionID(*request.Params.Faction)
	}
	page, err := s.catalog.Starships(ctx, filter)
	switch {
	case errors.Is(err, core.ErrUnknownManufacturer):
		return ListStarships400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse(problem(http.StatusBadRequest, "Unknown manufacturer",
				"No Starship credits "+string(filter.Manufacturer)+".")),
		}, nil
	case errors.Is(err, core.ErrUnknownFaction):
		return ListStarships400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse(problem(http.StatusBadRequest, "Unknown faction",
				"No Starship was flown by "+string(filter.Faction)+".")),
		}, nil
	case err != nil:
		return ListStarships500ApplicationProblemPlusJSONResponse{
			InternalErrorApplicationProblemPlusJSONResponse(s.internalError(ctx, "listStarships", err)),
		}, nil
	}
	items := make([]Starship, 0, len(page.Items))
	for _, st := range page.Items {
		items = append(items, toStarship(st))
	}

	return ListStarships200JSONResponse{Items: items, Total: int32(page.Total)}, nil //nolint:gosec // 36 rows
}

// GetStarshipPicture implements GET /starships/{id}/picture.
func (s Server) GetStarshipPicture(
	ctx context.Context, request GetStarshipPictureRequestObject,
) (GetStarshipPictureResponseObject, error) {
	file, err := s.pictures.PictureFile(ctx, request.Id)
	if errors.Is(err, core.ErrNoPicture) {
		return GetStarshipPicture404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse(
				problem(http.StatusNotFound, "No picture", "No picture of Starship "+request.Id+" is known."),
			),
		}, nil
	}
	if err != nil {
		return GetStarshipPicture500ApplicationProblemPlusJSONResponse{
			InternalErrorApplicationProblemPlusJSONResponse(s.internalError(ctx, "getStarshipPicture", err)),
		}, nil
	}
	cache := pictureCache

	return GetStarshipPicture200ImageResponse{
		Body:          bytes.NewReader(file.Data),
		Headers:       GetStarshipPicture200ResponseHeaders{CacheControl: &cache},
		ContentType:   file.ContentType,
		ContentLength: int64(len(file.Data)),
	}, nil
}

// GetStarshipReplica implements GET /starships/{id}/replica.
func (s Server) GetStarshipReplica(
	ctx context.Context, request GetStarshipReplicaRequestObject,
) (GetStarshipReplicaResponseObject, error) {
	data, err := s.replicas.ReplicaFile(ctx, request.Id)
	if errors.Is(err, core.ErrNoReplica) {
		return GetStarshipReplica404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse(
				problem(http.StatusNotFound, "No replica", "No 3D replica of Starship "+request.Id+" is known."),
			),
		}, nil
	}
	if err != nil {
		return GetStarshipReplica500ApplicationProblemPlusJSONResponse{
			InternalErrorApplicationProblemPlusJSONResponse(s.internalError(ctx, "getStarshipReplica", err)),
		}, nil
	}
	cache := pictureCache

	return GetStarshipReplica200ModelgltfBinaryResponse{
		Body:          bytes.NewReader(data),
		Headers:       GetStarshipReplica200ResponseHeaders{CacheControl: &cache},
		ContentLength: int64(len(data)),
	}, nil
}

// ListFactions implements GET /factions.
func (s Server) ListFactions(ctx context.Context, _ ListFactionsRequestObject) (ListFactionsResponseObject, error) {
	summaries, err := s.catalog.Factions(ctx)
	if err != nil {
		return ListFactions500ApplicationProblemPlusJSONResponse{
			InternalErrorApplicationProblemPlusJSONResponse(s.internalError(ctx, "listFactions", err)),
		}, nil
	}
	items := make([]Faction, 0, len(summaries))
	for _, f := range summaries {
		items = append(items, Faction{
			Id: string(f.ID), Name: f.Name, StarshipCount: int32(f.StarshipCount), //nolint:gosec // small
		})
	}

	return ListFactions200JSONResponse{Items: items}, nil
}

// ListManufacturers implements GET /manufacturers.
func (s Server) ListManufacturers(
	ctx context.Context, _ ListManufacturersRequestObject,
) (ListManufacturersResponseObject, error) {
	summaries, err := s.catalog.Manufacturers(ctx)
	if err != nil {
		return ListManufacturers500ApplicationProblemPlusJSONResponse{
			InternalErrorApplicationProblemPlusJSONResponse(s.internalError(ctx, "listManufacturers", err)),
		}, nil
	}
	items := make([]Manufacturer, 0, len(summaries))
	for _, m := range summaries {
		items = append(items, Manufacturer{
			Id: string(m.ID), Name: m.Name, StarshipCount: int32(m.StarshipCount), //nolint:gosec // small
		})
	}

	return ListManufacturers200JSONResponse{Items: items}, nil
}

// GetCurrentUser implements GET /me from the user the authentication middleware attached.
func (Server) GetCurrentUser(
	ctx context.Context, _ GetCurrentUserRequestObject,
) (GetCurrentUserResponseObject, error) {
	user, ok := UserFrom(ctx)
	if !ok {
		return GetCurrentUser401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse(problem(http.StatusUnauthorized, "Unauthorized", "")),
		}, nil
	}

	return GetCurrentUser200JSONResponse{Email: openapi_types.Email(user.Email), Name: user.Name}, nil
}

// GetHealth implements GET /health: up when the store answers.
func (s Server) GetHealth(ctx context.Context, _ GetHealthRequestObject) (GetHealthResponseObject, error) {
	starships, err := s.repo.Starships(ctx)
	if err != nil {
		s.log.WarnContext(ctx, "health check failed", slog.Any("err", err))

		return GetHealth503ApplicationProblemPlusJSONResponse(
			problem(http.StatusServiceUnavailable, "Store unavailable", ""),
		), nil
	}

	return GetHealth200JSONResponse{Status: Ok, Starships: int32(len(starships))}, nil //nolint:gosec // small
}

func (s Server) internalError(ctx context.Context, op string, err error) Problem {
	s.log.ErrorContext(ctx, "request failed", slog.String("op", op), slog.Any("err", err))

	return problem(http.StatusInternalServerError, "Internal Server Error", "")
}

func toStarship(s core.Starship) Starship {
	refs := make([]ManufacturerRef, 0, len(s.Manufacturers))
	for _, m := range s.Manufacturers {
		refs = append(refs, ManufacturerRef{Id: string(m.ID), Name: m.Name})
	}

	factions := make([]FactionRef, 0, len(s.Factions))
	for _, f := range s.Factions {
		factions = append(factions, FactionRef{Id: string(f.ID), Name: f.Name})
	}

	return Starship{
		Factions:           factions,
		Id:                 s.ID,
		Name:               s.Name,
		Model:              s.Model,
		StarshipClass:      s.Class,
		Manufacturers:      refs,
		ManufacturerCredit: s.ManufacturerCredit,
		Crew:               toRange(s.Crew),
		Passengers:         toRange(s.Passengers),
		CostInCredits:      s.CostInCredits,
		LengthMeters:       s.LengthMeters,
		HyperdriveRating:   s.HyperdriveRating,
		Picture:            toPicture(s),
		Replica:            toReplica(s),
	}
}

func toReplica(s core.Starship) *Replica {
	if s.Replica == nil {
		return nil
	}

	return &Replica{
		Url:   "/api/starships/" + s.ID + "/replica",
		Title: s.Replica.Title, Creator: s.Replica.Creator, License: s.Replica.License,
		SourceUrl: s.Replica.SourceURL,
	}
}

func toPicture(s core.Starship) *Picture {
	if s.Picture == nil {
		return nil
	}

	return &Picture{
		Url:         "/api/starships/" + s.ID + "/picture",
		CreditTitle: s.Picture.CreditTitle,
		CreditUrl:   s.Picture.CreditURL,
	}
}

func toRange(r *core.Range) *Range {
	if r == nil {
		return nil
	}

	return &Range{Min: r.Min, Max: r.Max}
}
