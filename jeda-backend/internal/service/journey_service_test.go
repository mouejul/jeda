package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"jeda-backend/internal/domain"
	"jeda-backend/internal/dto/request"
	repoMock "jeda-backend/internal/repository/mock"
	"jeda-backend/internal/service"
	"jeda-backend/pkg/apperror"
)

func TestCreate_Success(t *testing.T) {
	mockRepo := new(repoMock.JourneyRepository)
	svc := service.NewJourneyService(mockRepo)

	req := request.CreateJourneyRequest{
		Name: "Trip to Bali",
		Stops: []request.StopItem{
			{PlaceID: "place-1", Sequence: 1},
			{PlaceID: "place-2", Sequence: 2},
		},
	}

	mockRepo.On("InsertWithStops", mock.Anything, mock.AnythingOfType("*domain.Journey"), mock.AnythingOfType("[]domain.JourneyPlace")).Return(nil).Run(func(args mock.Arguments) {
		j := args.Get(1).(*domain.Journey)
		j.ID = "journey-123"
	})

	res, err := svc.Create(context.Background(), "user-123", req)

	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "journey-123", res.ID)
	assert.Equal(t, "draft", res.Status)
	mockRepo.AssertExpectations(t)
}

func TestCreate_NoStops(t *testing.T) {
	mockRepo := new(repoMock.JourneyRepository)
	svc := service.NewJourneyService(mockRepo)

	req := request.CreateJourneyRequest{
		Name:  "Trip to Bali",
		Stops: []request.StopItem{},
	}

	res, err := svc.Create(context.Background(), "user-123", req)

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 400, e.Status)
}

func TestCreate_TooManyStops(t *testing.T) {
	mockRepo := new(repoMock.JourneyRepository)
	svc := service.NewJourneyService(mockRepo)

	stops := make([]request.StopItem, 11)
	for i := 0; i < 11; i++ {
		stops[i] = request.StopItem{PlaceID: "place-x", Sequence: i + 1}
	}

	req := request.CreateJourneyRequest{
		Name:  "Trip",
		Stops: stops,
	}

	res, err := svc.Create(context.Background(), "user-123", req)

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 400, e.Status)
}

func TestCreate_InvalidSequence(t *testing.T) {
	mockRepo := new(repoMock.JourneyRepository)
	svc := service.NewJourneyService(mockRepo)

	req := request.CreateJourneyRequest{
		Name: "Trip",
		Stops: []request.StopItem{
			{PlaceID: "place-1", Sequence: 1},
			{PlaceID: "place-2", Sequence: 5}, // should be 2
		},
	}

	res, err := svc.Create(context.Background(), "user-123", req)

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 400, e.Status)
}

func TestGetByID_Success(t *testing.T) {
	mockRepo := new(repoMock.JourneyRepository)
	svc := service.NewJourneyService(mockRepo)

	dbJourney := &domain.Journey{ID: "journey-123", UserID: "user-123", Name: "Trip"}
	dbStops := []domain.JourneyPlace{
		{PlaceID: "place-1", Sequence: 1, Notes: "First stop"},
	}

	mockRepo.On("FindByID", mock.Anything, "journey-123").Return(dbJourney, dbStops, nil)

	res, err := svc.GetByID(context.Background(), "journey-123", "user-123")

	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "journey-123", res.ID)
	assert.Len(t, res.Stops, 1)
	assert.Equal(t, "place-1", res.Stops[0].PlaceID)
	mockRepo.AssertExpectations(t)
}

func TestGetByID_NotOwner(t *testing.T) {
	mockRepo := new(repoMock.JourneyRepository)
	svc := service.NewJourneyService(mockRepo)

	dbJourney := &domain.Journey{ID: "journey-123", UserID: "owner-123"}
	dbStops := []domain.JourneyPlace{}

	mockRepo.On("FindByID", mock.Anything, "journey-123").Return(dbJourney, dbStops, nil)

	res, err := svc.GetByID(context.Background(), "journey-123", "other-user")

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 403, e.Status)
	mockRepo.AssertExpectations(t)
}

func TestGetMyJourneys_Success(t *testing.T) {
	mockRepo := new(repoMock.JourneyRepository)
	svc := service.NewJourneyService(mockRepo)

	journeys := []domain.Journey{
		{ID: "j1", Name: "Trip 1"},
		{ID: "j2", Name: "Trip 2"},
	}

	mockRepo.On("FindByUserID", mock.Anything, "user-123").Return(journeys, nil)

	res, err := svc.GetMyJourneys(context.Background(), "user-123")

	assert.NoError(t, err)
	assert.Len(t, res, 2)
	mockRepo.AssertExpectations(t)
}

func TestDelete_Success(t *testing.T) {
	mockRepo := new(repoMock.JourneyRepository)
	svc := service.NewJourneyService(mockRepo)

	mockRepo.On("Delete", mock.Anything, "journey-123", "user-123").Return(nil)

	err := svc.Delete(context.Background(), "journey-123", "user-123")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
