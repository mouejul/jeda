package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"jeda-backend/internal/domain"
	"jeda-backend/pkg/apperror"
)

type placeRepo struct {
	db *sqlx.DB
}

func NewPlaceRepository(db *sqlx.DB) *placeRepo {
	return &placeRepo{db: db}
}

func (r *placeRepo) FindNearby(ctx context.Context, lat, lng, radiusKm float64, categoryID string, tags []string, limit int) ([]domain.Place, error) {
	if limit <= 0 {
		limit = 50
	}
	radiusMeter := radiusKm * 1000

	query := `
		SELECT 
			p.id, p.category_id, p.name, p.description, 
			p.address, ST_Y(p.location::geometry) AS latitude, ST_X(p.location::geometry) AS longitude,
			p.rating, p.status, p.created_at
		FROM places p
		WHERE p.status = 'approved'
		AND ST_DWithin(p.location, ST_MakePoint($1, $2)::geography, $3)
	`
	args := []interface{}{lng, lat, radiusMeter}
	argIdx := 4

	if categoryID != "" {
		query += ` AND p.category_id = $` + strconv.Itoa(argIdx)
		args = append(args, categoryID)
		argIdx++
	}

	if len(tags) > 0 {
		query += ` AND EXISTS (
			SELECT 1 FROM place_atmosphere_tags pat 
			JOIN atmosphere_tags at ON pat.tag_id = at.id 
			WHERE pat.place_id = p.id AND at.name = ANY($` + strconv.Itoa(argIdx) + `)
		)`
		args = append(args, pq.Array(tags))
		argIdx++
	}

	query += ` ORDER BY p.location <-> ST_MakePoint($1, $2)::geography LIMIT $` + strconv.Itoa(argIdx)
	args = append(args, limit)

	var places []domain.Place
	err := r.db.SelectContext(ctx, &places, query, args...)
	if err != nil {
		return nil, err
	}
	return places, nil
}

func (r *placeRepo) FindByID(ctx context.Context, id string) (*domain.Place, error) {
	var place domain.Place
	query := `
		SELECT 
			p.id, p.category_id, p.name, p.description, 
			p.address, ST_Y(p.location::geometry) AS latitude, ST_X(p.location::geometry) AS longitude,
			p.rating, p.status, p.created_at
		FROM places p
		WHERE p.id = $1
	`
	err := r.db.GetContext(ctx, &place, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.NotFound("place not found")
		}
		return nil, err
	}
	return &place, nil
}

func (r *placeRepo) UpdateStatus(ctx context.Context, id, status string) error {
	query := `UPDATE places SET status=$1 WHERE id=$2`
	res, err := r.db.ExecContext(ctx, query, status, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return apperror.NotFound("place not found")
	}
	return nil
}
