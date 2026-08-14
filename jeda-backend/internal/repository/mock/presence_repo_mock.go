package mock

import (
	"context"

	"github.com/stretchr/testify/mock"
	"jeda-backend/internal/repository"
)

type PresenceRepository struct {
	mock.Mock
}

func (m *PresenceRepository) UpdatePresence(ctx context.Context, userID string, lat, lng float64) error {
	args := m.Called(ctx, userID, lat, lng)
	return args.Error(0)
}

func (m *PresenceRepository) FindNearby(ctx context.Context, lat, lng, radiusKm float64) ([]repository.NearbyUser, error) {
	args := m.Called(ctx, lat, lng, radiusKm)
	if args.Get(0) != nil {
		return args.Get(0).([]repository.NearbyUser), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *PresenceRepository) CleanupExpired(ctx context.Context) (int, error) {
	args := m.Called(ctx)
	return args.Int(0), args.Error(1)
}
