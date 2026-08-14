package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	repoMock "jeda-backend/internal/repository/mock"
	"jeda-backend/internal/service"
	"jeda-backend/pkg/apperror"
)

func TestFollow_Self(t *testing.T) {
	mockRepo := new(repoMock.FollowRepository)
	svc := service.NewFollowService(mockRepo)

	err := svc.Follow(context.Background(), "user-123", "user-123")

	assert.Error(t, err)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 400, e.Status)
}

func TestFollow_Success(t *testing.T) {
	mockRepo := new(repoMock.FollowRepository)
	svc := service.NewFollowService(mockRepo)

	mockRepo.On("Follow", mock.Anything, "user-123", "user-456").Return(nil)

	err := svc.Follow(context.Background(), "user-123", "user-456")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestFollow_Duplicate(t *testing.T) {
	mockRepo := new(repoMock.FollowRepository)
	svc := service.NewFollowService(mockRepo)

	mockRepo.On("Follow", mock.Anything, "user-123", "user-456").Return(apperror.Conflict("already following"))

	err := svc.Follow(context.Background(), "user-123", "user-456")

	assert.Error(t, err)
	var e *apperror.AppError
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, 409, e.Status)
	mockRepo.AssertExpectations(t)
}

func TestUnfollow_Success(t *testing.T) {
	mockRepo := new(repoMock.FollowRepository)
	svc := service.NewFollowService(mockRepo)

	mockRepo.On("Unfollow", mock.Anything, "user-123", "user-456").Return(nil)

	err := svc.Unfollow(context.Background(), "user-123", "user-456")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
