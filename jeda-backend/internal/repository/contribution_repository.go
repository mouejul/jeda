package repository

import (
	"context"
	"jeda-backend/internal/domain"
)

type ContributionRepository interface {
	CreateWithPlace(ctx context.Context, place *domain.Place, c *domain.Contribution, media []domain.ContributionMedia) error
	CreateForExistingPlace(ctx context.Context, c *domain.Contribution, media []domain.ContributionMedia) error
	FindByPlaceID(ctx context.Context, placeID string, limit, offset int) ([]domain.Contribution, error)
	FindFeed(ctx context.Context, limit, offset int) ([]domain.Contribution, error)
	FindByID(ctx context.Context, id string) (*domain.Contribution, error)
	UpdateStatus(ctx context.Context, id, status string) error
}
