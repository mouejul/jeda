package mock

import (
	"context"

	"github.com/stretchr/testify/mock"
	"jeda-backend/internal/domain"
)

type ContributionRepository struct {
	mock.Mock
}

func (m *ContributionRepository) CreateWithPlace(ctx context.Context, p *domain.Place, c *domain.Contribution, media []domain.ContributionMedia) error {
	args := m.Called(ctx, p, c, media)
	return args.Error(0)
}

func (m *ContributionRepository) CreateForExistingPlace(ctx context.Context, c *domain.Contribution, media []domain.ContributionMedia) error {
	args := m.Called(ctx, c, media)
	return args.Error(0)
}

func (m *ContributionRepository) FindByPlaceID(ctx context.Context, placeID string, limit, offset int) ([]domain.Contribution, error) {
	args := m.Called(ctx, placeID, limit, offset)
	if args.Get(0) != nil {
		return args.Get(0).([]domain.Contribution), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *ContributionRepository) FindFeed(ctx context.Context, limit, offset int) ([]domain.Contribution, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) != nil {
		return args.Get(0).([]domain.Contribution), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *ContributionRepository) FindByID(ctx context.Context, id string) (*domain.Contribution, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*domain.Contribution), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *ContributionRepository) UpdateStatus(ctx context.Context, id, status string) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}
