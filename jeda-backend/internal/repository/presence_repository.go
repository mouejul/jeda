package repository

import (
	"context"
)

type NearbyUser struct {
	UserID    string
	DistanceM float64
}

type PresenceRepository interface {
	UpdatePresence(ctx context.Context, userID string, lat, lng float64) error
	FindNearby(ctx context.Context, lat, lng, radiusKm float64) ([]NearbyUser, error)
	CleanupExpired(ctx context.Context) (int, error)
}
