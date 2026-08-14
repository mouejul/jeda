package mock

import (
	"context"

	"github.com/stretchr/testify/mock"
	"jeda-backend/internal/domain"
)

type LostReportRepository struct {
	mock.Mock
}

func (m *LostReportRepository) Create(ctx context.Context, r *domain.LostReport, media []domain.LostReportMedia) error {
	args := m.Called(ctx, r, media)
	return args.Error(0)
}

func (m *LostReportRepository) FindNearPlace(ctx context.Context, placeID string, limit, offset int) ([]domain.LostReport, error) {
	args := m.Called(ctx, placeID, limit, offset)
	if args.Get(0) != nil {
		return args.Get(0).([]domain.LostReport), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *LostReportRepository) FindAll(ctx context.Context, limit, offset int) ([]domain.LostReport, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) != nil {
		return args.Get(0).([]domain.LostReport), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *LostReportRepository) UpdateStatus(ctx context.Context, id, userID, status string) error {
	args := m.Called(ctx, id, userID, status)
	return args.Error(0)
}
