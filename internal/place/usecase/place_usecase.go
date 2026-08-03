package usecase

import (
	"context"
	"errors"
	"time"

	"jeda-backend/internal/place"

	"github.com/google/uuid"
)

type placeUsecase struct {
	placeRepo place.PlaceRepository
}

func NewPlaceUsecase(repo place.PlaceRepository) place.PlaceUsecase {
	return &placeUsecase{
		placeRepo: repo,
	}
}

func (u *placeUsecase) Create(ctx context.Context, place *place.Place) error {
	// Basic validation
	if place.Name == "" {
		return errors.New("place name cannot be empty")
	}
	if place.Coordinate.Lat == 0 && place.Coordinate.Lng == 0 {
		return errors.New("invalid coordinates")
	}

	place.ID = uuid.New()
	place.CreatedAt = time.Now()

	return u.placeRepo.Create(ctx, place)
}

func (u *placeUsecase) FetchNearby(ctx context.Context, params place.FetchPlacesParams) ([]place.Place, error) {
	// Business logic: restrict max radius to 50km to prevent DB overload
	if params.RadiusKm > 50 {
		params.RadiusKm = 50
	}
	if params.RadiusKm <= 0 {
		params.RadiusKm = 5 // default to 5km if not provided or invalid
	}

	// Coordinate validation
	if params.Lat < -90 || params.Lat > 90 || params.Lng < -180 || params.Lng > 180 {
		return nil, errors.New("invalid latitude or longitude")
	}

	return u.placeRepo.FetchNearby(ctx, params)
}

func (u *placeUsecase) GetByID(ctx context.Context, id uuid.UUID) (place.Place, error) {
	return u.placeRepo.GetByID(ctx, id)
}
