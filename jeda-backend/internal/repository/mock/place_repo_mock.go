package mock

import (
	"context"

	"github.com/stretchr/testify/mock"
	"jeda-backend/internal/domain"
)

type PlaceRepository struct {
	mock.Mock
}

func (m *PlaceRepository) FindNearby(ctx context.Context, lat, lng, radius float64, catID string, tags []string, limit int) ([]domain.Place, error) {
	args := m.Called(ctx, lat, lng, radius, catID, tags, limit)
	if args.Get(0) != nil {
		return args.Get(0).([]domain.Place), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *PlaceRepository) FindByID(ctx context.Context, id string) (*domain.Place, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*domain.Place), args.Error(1)
	}
	return nil, args.Error(1)
}
