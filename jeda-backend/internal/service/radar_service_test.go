package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"jeda-backend/internal/domain"
	"jeda-backend/internal/repository"
	repoMock "jeda-backend/internal/repository/mock"
	"jeda-backend/internal/service"
)

func TestRadar_UpdateLocation_Visible(t *testing.T) {
	presenceMock := new(repoMock.PresenceRepository)
	followMock := new(repoMock.FollowRepository)
	locationMock := new(repoMock.UserLocationRepository)
	userMock := new(repoMock.UserRepository)
	svc := service.NewRadarService(presenceMock, followMock, locationMock, userMock)

	locationMock.On("Upsert", mock.Anything, mock.AnythingOfType("*domain.UserLocation")).Return(nil)
	presenceMock.On("UpdatePresence", mock.Anything, "user-123", -6.2, 106.8).Return(nil)

	err := svc.UpdateLocation(context.Background(), "user-123", -6.2, 106.8, true)

	assert.NoError(t, err)
	locationMock.AssertExpectations(t)
	presenceMock.AssertExpectations(t)
}

func TestRadar_UpdateLocation_NotVisible(t *testing.T) {
	presenceMock := new(repoMock.PresenceRepository)
	followMock := new(repoMock.FollowRepository)
	locationMock := new(repoMock.UserLocationRepository)
	userMock := new(repoMock.UserRepository)
	svc := service.NewRadarService(presenceMock, followMock, locationMock, userMock)

	locationMock.On("Upsert", mock.Anything, mock.AnythingOfType("*domain.UserLocation")).Return(nil)

	err := svc.UpdateLocation(context.Background(), "user-123", -6.2, 106.8, false)

	assert.NoError(t, err)
	locationMock.AssertExpectations(t)
	presenceMock.AssertNotCalled(t, "UpdatePresence")
}

func TestRadar_GetNearby_AllScope(t *testing.T) {
	presenceMock := new(repoMock.PresenceRepository)
	followMock := new(repoMock.FollowRepository)
	locationMock := new(repoMock.UserLocationRepository)
	userMock := new(repoMock.UserRepository)
	svc := service.NewRadarService(presenceMock, followMock, locationMock, userMock)

	nearbyUsers := []repository.NearbyUser{
		{UserID: "user-456", DistanceM: 500},
		{UserID: "user-789", DistanceM: 1200},
	}

	presenceMock.On("FindNearby", mock.Anything, -6.2, 106.8, 2.0).Return(nearbyUsers, nil)
	userMock.On("FindByID", mock.Anything, "user-456").Return(&domain.User{ID: "user-456", Name: "Alice"}, nil)
	userMock.On("FindByID", mock.Anything, "user-789").Return(&domain.User{ID: "user-789", Name: "Bob"}, nil)

	res, err := svc.GetNearby(context.Background(), "user-123", -6.2, 106.8, 2.0, "all")

	assert.NoError(t, err)
	assert.Len(t, res, 2)
	assert.Equal(t, "user-456", res[0].UserID)
	assert.Equal(t, "Alice", res[0].Name)
	presenceMock.AssertExpectations(t)
}

func TestRadar_GetNearby_FollowingScope(t *testing.T) {
	presenceMock := new(repoMock.PresenceRepository)
	followMock := new(repoMock.FollowRepository)
	locationMock := new(repoMock.UserLocationRepository)
	userMock := new(repoMock.UserRepository)
	svc := service.NewRadarService(presenceMock, followMock, locationMock, userMock)

	nearbyUsers := []repository.NearbyUser{
		{UserID: "user-456", DistanceM: 500},
		{UserID: "user-789", DistanceM: 1200},
	}

	presenceMock.On("FindNearby", mock.Anything, -6.2, 106.8, 2.0).Return(nearbyUsers, nil)
	followMock.On("GetFollowingIDs", mock.Anything, "user-123").Return([]string{"user-456"}, nil)
	userMock.On("FindByID", mock.Anything, "user-456").Return(&domain.User{ID: "user-456", Name: "Alice"}, nil)

	res, err := svc.GetNearby(context.Background(), "user-123", -6.2, 106.8, 2.0, "following")

	assert.NoError(t, err)
	assert.Len(t, res, 1)
	assert.Equal(t, "user-456", res[0].UserID)
	presenceMock.AssertExpectations(t)
	followMock.AssertExpectations(t)
}

func TestRadar_GetNearby_ExcludesSelf(t *testing.T) {
	presenceMock := new(repoMock.PresenceRepository)
	followMock := new(repoMock.FollowRepository)
	locationMock := new(repoMock.UserLocationRepository)
	userMock := new(repoMock.UserRepository)
	svc := service.NewRadarService(presenceMock, followMock, locationMock, userMock)

	nearbyUsers := []repository.NearbyUser{
		{UserID: "user-123", DistanceM: 0}, // self
		{UserID: "user-456", DistanceM: 300},
	}

	presenceMock.On("FindNearby", mock.Anything, -6.2, 106.8, 2.0).Return(nearbyUsers, nil)
	userMock.On("FindByID", mock.Anything, "user-456").Return(&domain.User{ID: "user-456", Name: "Alice"}, nil)

	res, err := svc.GetNearby(context.Background(), "user-123", -6.2, 106.8, 2.0, "all")

	assert.NoError(t, err)
	assert.Len(t, res, 1)
	assert.Equal(t, "user-456", res[0].UserID)
}
