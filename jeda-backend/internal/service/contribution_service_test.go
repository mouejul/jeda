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

func TestSubmit_NewPlace_Success(t *testing.T) {
	mockRepo := new(repoMock.ContributionRepository)
	svc := service.NewContributionService(mockRepo)

	rating := 5
	req := request.CreateContributionRequest{
		PlaceID:        "",
		PlaceName:      "New Place",
		Experience:     "Great experience",
		AtmosphereTags: []string{"quiet", "focus"},
		Rating:         &rating,
	}

	mockRepo.On("CreateWithPlace", mock.Anything, mock.AnythingOfType("*domain.Place"), mock.AnythingOfType("*domain.Contribution"), mock.AnythingOfType("[]domain.ContributionMedia")).Return(nil).Run(func(args mock.Arguments) {
		c := args.Get(2).(*domain.Contribution)
		c.ID = "contrib-123"
	})

	res, err := svc.Submit(context.Background(), "user-123", req)

	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "contrib-123", res.ID)
	assert.Equal(t, "pending", res.Status)
	mockRepo.AssertExpectations(t)
}

func TestSubmit_ExistingPlace_Success(t *testing.T) {
	mockRepo := new(repoMock.ContributionRepository)
	svc := service.NewContributionService(mockRepo)

	rating := 4
	req := request.CreateContributionRequest{
		PlaceID:        "place-123",
		Experience:     "Nice place",
		AtmosphereTags: []string{"cozy"},
		Rating:         &rating,
	}

	mockRepo.On("CreateForExistingPlace", mock.Anything, mock.AnythingOfType("*domain.Contribution"), mock.AnythingOfType("[]domain.ContributionMedia")).Return(nil).Run(func(args mock.Arguments) {
		c := args.Get(1).(*domain.Contribution)
		c.ID = "contrib-456"
	})

	res, err := svc.Submit(context.Background(), "user-123", req)

	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "contrib-456", res.ID)
	mockRepo.AssertExpectations(t)
}

func TestSubmit_TooManyTags(t *testing.T) {
	mockRepo := new(repoMock.ContributionRepository)
	svc := service.NewContributionService(mockRepo)

	req := request.CreateContributionRequest{
		Experience:     "Test",
		AtmosphereTags: []string{"quiet", "focus", "cozy", "nature"},
	}

	res, err := svc.Submit(context.Background(), "user-123", req)

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 400, e.Status)
}

func TestSubmit_InvalidRating(t *testing.T) {
	mockRepo := new(repoMock.ContributionRepository)
	svc := service.NewContributionService(mockRepo)

	rating := 6
	req := request.CreateContributionRequest{
		Experience: "Test",
		Rating:     &rating,
	}

	res, err := svc.Submit(context.Background(), "user-123", req)

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 400, e.Status)
}

func TestSubmit_RatingTooLow(t *testing.T) {
	mockRepo := new(repoMock.ContributionRepository)
	svc := service.NewContributionService(mockRepo)

	rating := 0
	req := request.CreateContributionRequest{
		Experience: "Test",
		Rating:     &rating,
	}

	res, err := svc.Submit(context.Background(), "user-123", req)

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 400, e.Status)
}

func TestSubmit_InvalidAtmosphereTag(t *testing.T) {
	mockRepo := new(repoMock.ContributionRepository)
	svc := service.NewContributionService(mockRepo)

	req := request.CreateContributionRequest{
		Experience:     "Test",
		AtmosphereTags: []string{"invalid_tag"},
	}

	res, err := svc.Submit(context.Background(), "user-123", req)

	assert.Error(t, err)
	assert.Nil(t, res)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 400, e.Status)
}

func TestGetFeed_Success(t *testing.T) {
	mockRepo := new(repoMock.ContributionRepository)
	svc := service.NewContributionService(mockRepo)

	contributions := []domain.Contribution{
		{ID: "c1", Experience: "Nice place", Status: domain.ContributionStatusPending},
		{ID: "c2", Experience: "Great spot", Status: domain.ContributionStatusPending},
	}

	mockRepo.On("FindFeed", mock.Anything, 10, 0).Return(contributions, nil)

	res, err := svc.GetFeed(context.Background(), 10, 0)

	assert.NoError(t, err)
	assert.Len(t, res, 2)
	mockRepo.AssertExpectations(t)
}

func TestVerifyContribution_Approve(t *testing.T) {
	mockRepo := new(repoMock.ContributionRepository)
	svc := service.NewContributionService(mockRepo)

	mockRepo.On("UpdateStatus", mock.Anything, "contrib-123", "approved").Return(nil)

	err := svc.VerifyContribution(context.Background(), "admin-123", "contrib-123", "approve")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestVerifyContribution_Reject(t *testing.T) {
	mockRepo := new(repoMock.ContributionRepository)
	svc := service.NewContributionService(mockRepo)

	mockRepo.On("UpdateStatus", mock.Anything, "contrib-123", "rejected").Return(nil)

	err := svc.VerifyContribution(context.Background(), "admin-123", "contrib-123", "reject")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestVerifyContribution_InvalidAction(t *testing.T) {
	mockRepo := new(repoMock.ContributionRepository)
	svc := service.NewContributionService(mockRepo)

	err := svc.VerifyContribution(context.Background(), "admin-123", "contrib-123", "invalid")

	assert.Error(t, err)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 400, e.Status)
}
