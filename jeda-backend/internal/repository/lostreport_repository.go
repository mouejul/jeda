package repository

import (
	"context"
	"jeda-backend/internal/domain"
)

type LostReportRepository interface {
	Create(ctx context.Context, r *domain.LostReport, media []domain.LostReportMedia) error
	FindNearPlace(ctx context.Context, placeID string, limit, offset int) ([]domain.LostReport, error)
	FindAll(ctx context.Context, limit, offset int) ([]domain.LostReport, error)
	UpdateStatus(ctx context.Context, id, userID, status string) error
}
