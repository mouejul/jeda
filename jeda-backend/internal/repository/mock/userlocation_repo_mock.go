package mock

import (
	"context"

	"github.com/stretchr/testify/mock"
	"jeda-backend/internal/domain"
)

type UserLocationRepository struct {
	mock.Mock
}

func (m *UserLocationRepository) Upsert(ctx context.Context, loc *domain.UserLocation) error {
	args := m.Called(ctx, loc)
	return args.Error(0)
}
