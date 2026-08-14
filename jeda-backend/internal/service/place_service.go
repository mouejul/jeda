package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/redis/go-redis/v9"
	"jeda-backend/internal/dto/request"
	"jeda-backend/internal/dto/response"
	"jeda-backend/internal/repository"
)

type PlaceService struct {
	repo  repository.PlaceRepository
	cache *redis.Client
}

func NewPlaceService(repo repository.PlaceRepository, cache *redis.Client) *PlaceService {
	return &PlaceService{
		repo:  repo,
		cache: cache,
	}
}

func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0 // Earth radius in km
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0

	lat1 = lat1 * math.Pi / 180.0
	lat2 = lat2 * math.Pi / 180.0

	a := math.Pow(math.Sin(dLat/2), 2) + math.Pow(math.Sin(dLon/2), 2)*math.Cos(lat1)*math.Cos(lat2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

func (s *PlaceService) GetNearby(ctx context.Context, req request.NearbyPlacesRequest) ([]response.PlaceResponse, error) {
	geohash := fmt.Sprintf("%.2f_%.2f", req.Lat, req.Lng)
	cacheKey := fmt.Sprintf("cache:places:nearby:%s:%s", geohash, req.CategoryID)

	val, err := s.cache.Get(ctx, cacheKey).Result()
	if err == nil {
		var res []response.PlaceResponse
		if json.Unmarshal([]byte(val), &res) == nil {
			return res, nil
		}
	}

	places, err := s.repo.FindNearby(ctx, req.Lat, req.Lng, req.Radius, req.CategoryID, req.Tags, 50)
	if err != nil {
		return nil, err
	}

	var res []response.PlaceResponse
	for _, p := range places {
		res = append(res, response.PlaceResponse{
			ID:          p.ID,
			CategoryID:  p.CategoryID,
			Name:        p.Name,
			Description: p.Description,
			DistanceKm:  haversine(req.Lat, req.Lng, p.Latitude, p.Longitude),
			Rating:      p.Rating,
		})
	}
	
	if bytes, err := json.Marshal(res); err == nil {
		s.cache.Set(ctx, cacheKey, bytes, 2*time.Minute)
	}

	return res, nil
}

func (s *PlaceService) GetByID(ctx context.Context, id string) (*response.PlaceDetailResponse, error) {
	cacheKey := fmt.Sprintf("cache:place:%s", id)
	val, err := s.cache.Get(ctx, cacheKey).Result()
	if err == nil {
		var res response.PlaceDetailResponse
		if json.Unmarshal([]byte(val), &res) == nil {
			return &res, nil
		}
	}

	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	res := &response.PlaceDetailResponse{
		PlaceResponse: response.PlaceResponse{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			Address:     p.Address,
			Latitude:    p.Latitude,
			Longitude:   p.Longitude,
			Rating:      p.Rating,
		},
	}

	if bytes, err := json.Marshal(res); err == nil {
		s.cache.Set(ctx, cacheKey, bytes, 5*time.Minute)
	}

	return res, nil
}
