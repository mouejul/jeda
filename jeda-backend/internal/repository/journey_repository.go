package repository

import (
	"context"
	"jeda-backend/internal/domain"
)

type JourneyRepository interface {
	InsertWithStops(ctx context.Context, j *domain.Journey, stops []domain.JourneyPlace) error
	FindByUserID(ctx context.Context, userID string) ([]domain.Journey, error)
	FindByID(ctx context.Context, id string) (*domain.Journey, []domain.JourneyPlace, error)
	Update(ctx context.Context, j *domain.Journey, stops []domain.JourneyPlace) error
	Delete(ctx context.Context, id, userID string) error
}
