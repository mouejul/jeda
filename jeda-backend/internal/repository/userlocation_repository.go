package repository

import (
	"context"
	"jeda-backend/internal/domain"
)

type UserLocationRepository interface {
	Upsert(ctx context.Context, loc *domain.UserLocation) error
}
