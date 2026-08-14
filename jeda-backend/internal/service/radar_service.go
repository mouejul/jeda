package service

import (
	"context"
	"math"

	"jeda-backend/internal/domain"
	"jeda-backend/internal/dto/response"
	"jeda-backend/internal/repository"
)

type RadarService struct {
	presenceRepo repository.PresenceRepository
	followRepo   repository.FollowRepository
	locationRepo repository.UserLocationRepository
	userRepo     repository.UserRepository
}

func NewRadarService(pRepo repository.PresenceRepository, fRepo repository.FollowRepository, lRepo repository.UserLocationRepository, uRepo repository.UserRepository) *RadarService {
	return &RadarService{
		presenceRepo: pRepo,
		followRepo:   fRepo,
		locationRepo: lRepo,
		userRepo:     uRepo,
	}
}

func (s *RadarService) UpdateLocation(ctx context.Context, userID string, lat, lng float64, isVisible bool) error {
	loc := &domain.UserLocation{
		UserID:    userID,
		Latitude:  lat,
		Longitude: lng,
		IsVisible: isVisible,
	}

	err := s.locationRepo.Upsert(ctx, loc)
	if err != nil {
		return err
	}

	if isVisible {
		return s.presenceRepo.UpdatePresence(ctx, userID, lat, lng)
	}
	return nil
}

func (s *RadarService) GetNearby(ctx context.Context, userID string, lat, lng, radiusKm float64, scope string) ([]response.NearbyUserResponse, error) {
	nearby, err := s.presenceRepo.FindNearby(ctx, lat, lng, radiusKm)
	if err != nil {
		return nil, err
	}

	var followingMap map[string]bool
	if scope == "following" {
		followingIDs, err := s.followRepo.GetFollowingIDs(ctx, userID)
		if err != nil {
			return nil, err
		}
		followingMap = make(map[string]bool)
		for _, id := range followingIDs {
			followingMap[id] = true
		}
	}

	var res []response.NearbyUserResponse
	for _, n := range nearby {
		if n.UserID == userID {
			continue // exclude self
		}
		
		if scope == "following" && !followingMap[n.UserID] {
			continue
		}

		user, err := s.userRepo.FindByID(ctx, n.UserID)
		if err != nil {
			continue // ignore if user not found
		}
		
		roundedDist := math.Round(n.DistanceM/50) * 50

		res = append(res, response.NearbyUserResponse{
			UserID:          user.ID,
			Name:            user.Name,
			ProfilePhotoURL: user.ProfilePhotoURL,
			DistanceM:       roundedDist,
		})
	}

	return res, nil
}
