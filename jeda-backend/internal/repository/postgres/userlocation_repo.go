package postgres

import (
	"context"
	"github.com/jmoiron/sqlx"
	"jeda-backend/internal/domain"
)

type userLocationRepo struct {
	db *sqlx.DB
}

func NewUserLocationRepository(db *sqlx.DB) *userLocationRepo {
	return &userLocationRepo{db: db}
}

func (r *userLocationRepo) Upsert(ctx context.Context, loc *domain.UserLocation) error {
	query := `
		INSERT INTO user_locations (user_id, location, is_visible, updated_at)
		VALUES ($1, ST_MakePoint($3, $2)::geography, $4, now())
		ON CONFLICT (user_id) DO UPDATE SET
			location = EXCLUDED.location,
			is_visible = EXCLUDED.is_visible,
			updated_at = now()
	`
	_, err := r.db.ExecContext(ctx, query, loc.UserID, loc.Latitude, loc.Longitude, loc.IsVisible)
	return err
}
