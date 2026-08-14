package repository

import (
	"context"
	"jeda-backend/internal/domain"
)

type PlaceRepository interface {
	FindNearby(ctx context.Context, lat, lng, radiusKm float64, categoryID string, tags []string, limit int) ([]domain.Place, error)
	FindByID(ctx context.Context, id string) (*domain.Place, error)
	UpdateStatus(ctx context.Context, id, status string) error
}
