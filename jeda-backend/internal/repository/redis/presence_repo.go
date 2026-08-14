package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"jeda-backend/internal/repository"
)

const (
	radarGeoKey       = "radar:jeda"
	presenceTTLPrefix = "presence:ttl:"
)

type presenceRepo struct {
	client *redis.Client
	ttl    time.Duration
}

func NewPresenceRepo(client *redis.Client, ttl time.Duration) *presenceRepo {
	return &presenceRepo{
		client: client,
		ttl:    ttl,
	}
}

func (r *presenceRepo) UpdatePresence(ctx context.Context, userID string, lat, lng float64) error {
	pipe := r.client.TxPipeline()

	// GEOADD radar:jeda lng lat userID
	pipe.GeoAdd(ctx, radarGeoKey, &redis.GeoLocation{
		Name:      userID,
		Longitude: lng,
		Latitude:  lat,
	})

	// SET presence:ttl:{userID} "1" EX {ttl_seconds}
	ttlKey := presenceTTLPrefix + userID
	pipe.Set(ctx, ttlKey, "1", r.ttl)

	_, err := pipe.Exec(ctx)
	return err
}

func (r *presenceRepo) FindNearby(ctx context.Context, lat, lng, radiusKm float64) ([]repository.NearbyUser, error) {
	// GeoSearchLocation with radius
	res, err := r.client.GeoSearchLocation(ctx, radarGeoKey, &redis.GeoSearchLocationQuery{
		GeoSearchQuery: redis.GeoSearchQuery{
			Longitude:  lng,
			Latitude:   lat,
			Radius:     radiusKm,
			RadiusUnit: "km",
			Sort:       "ASC",
			Count:      100,
		},
		WithCoord: false, // PENTING: jangan expose koordinat raw
		WithDist:  true,
	}).Result()

	if err != nil {
		return nil, err
	}

	nearbyUsers := make([]repository.NearbyUser, 0, len(res))
	for _, item := range res {
		nearbyUsers = append(nearbyUsers, repository.NearbyUser{
			UserID:    item.Name,
			DistanceM: item.Dist * 1000, // konversi km ke meter
		})
	}

	return nearbyUsers, nil
}

func (r *presenceRepo) CleanupExpired(ctx context.Context) (int, error) {
	// ZRANGE radar:jeda 0 -1
	members, err := r.client.ZRange(ctx, radarGeoKey, 0, -1).Result()
	if err != nil {
		return 0, err
	}

	count := 0
	for _, member := range members {
		ttlKey := presenceTTLPrefix + member
		// EXISTS presence:ttl:{member}
		exists, err := r.client.Exists(ctx, ttlKey).Result()
		if err != nil {
			continue // skip on error, will retry next run
		}
		
		if exists == 0 {
			// ZREM radar:jeda {member}
			r.client.ZRem(ctx, radarGeoKey, member)
			count++
		}
	}

	return count, nil
}
