package mock

import (
	"context"

	"github.com/stretchr/testify/mock"
	"jeda-backend/internal/domain"
)

type JourneyRepository struct {
	mock.Mock
}

func (m *JourneyRepository) InsertWithStops(ctx context.Context, j *domain.Journey, stops []domain.JourneyPlace) error {
	args := m.Called(ctx, j, stops)
	return args.Error(0)
}

func (m *JourneyRepository) FindByUserID(ctx context.Context, userID string) ([]domain.Journey, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) != nil {
		return args.Get(0).([]domain.Journey), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *JourneyRepository) FindByID(ctx context.Context, id string) (*domain.Journey, []domain.JourneyPlace, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*domain.Journey), args.Get(1).([]domain.JourneyPlace), args.Error(2)
	}
	return nil, nil, args.Error(2)
}

func (m *JourneyRepository) Update(ctx context.Context, j *domain.Journey, stops []domain.JourneyPlace) error {
	args := m.Called(ctx, j, stops)
	return args.Error(0)
}

func (m *JourneyRepository) Delete(ctx context.Context, id, userID string) error {
	args := m.Called(ctx, id, userID)
	return args.Error(0)
}
