package postgres

import (
	"context"
	"time"

	"jeda-backend/internal/place"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type placeRepository struct {
	db *sqlx.DB
}

func NewPlaceRepository(db *sqlx.DB) place.PlaceRepository {
	return &placeRepository{db: db}
}

func (r *placeRepository) Create(ctx context.Context, place *place.Place) error {
	query := `
		INSERT INTO places (
			id, contributor_id, name, description, vibe_category, 
			coordinate, estimated_cost, media_urls, created_at
		) VALUES (
			$1, $2, $3, $4, $5,
			ST_SetSRID(ST_MakePoint($6, $7), 4326), $8, $9, $10
		)
	`
	_, err := r.db.ExecContext(ctx, query,
		place.ID, place.ContributorID, place.Name, place.Description, place.VibeCategory,
		place.Coordinate.Lng, place.Coordinate.Lat, place.EstimatedCost, pq.Array(place.MediaURLs), place.CreatedAt,
	)
	return err
}

func (r *placeRepository) FetchNearby(ctx context.Context, params place.FetchPlacesParams) ([]place.Place, error) {
	// Radius is provided in KM. ST_DWithin with geography uses meters.
	query := `
		SELECT 
			id, contributor_id, name, description, vibe_category,
			ST_X(coordinate::geometry) as lng, 
			ST_Y(coordinate::geometry) as lat,
			estimated_cost, media_urls, created_at
		FROM places
		WHERE ST_DWithin(
			coordinate::geography, 
			ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, 
			$3
		)
	`
	args := []interface{}{params.Lng, params.Lat, params.RadiusKm * 1000} // Convert km to meters

	if params.Category != "" {
		query += " AND vibe_category = $4"
		args = append(args, params.Category)
	}

	type placeRow struct {
		ID            uuid.UUID      `db:"id"`
		ContributorID uuid.UUID      `db:"contributor_id"`
		Name          string         `db:"name"`
		Description   string         `db:"description"`
		VibeCategory  string         `db:"vibe_category"`
		Lng           float64        `db:"lng"`
		Lat           float64        `db:"lat"`
		EstimatedCost float64        `db:"estimated_cost"`
		MediaURLs     pq.StringArray `db:"media_urls"`
		CreatedAt     time.Time      `db:"created_at"`
	}

	var rows []placeRow
	err := r.db.SelectContext(ctx, &rows, query, args...)
	if err != nil {
		return nil, err
	}

	places := make([]place.Place, len(rows))
	for i, row := range rows {
		places[i] = place.Place{
			ID:            row.ID,
			ContributorID: row.ContributorID,
			Name:          row.Name,
			Description:   row.Description,
			VibeCategory:  row.VibeCategory,
			Coordinate: place.Coordinate{
				Lng: row.Lng,
				Lat: row.Lat,
			},
			EstimatedCost: row.EstimatedCost,
			MediaURLs:     row.MediaURLs,
			CreatedAt:     row.CreatedAt,
		}
	}

	return places, nil
}

func (r *placeRepository) GetByID(ctx context.Context, id uuid.UUID) (place.Place, error) {
	var row struct {
		ID            uuid.UUID      `db:"id"`
		ContributorID uuid.UUID      `db:"contributor_id"`
		Name          string         `db:"name"`
		Description   string         `db:"description"`
		VibeCategory  string         `db:"vibe_category"`
		Lng           float64        `db:"lng"`
		Lat           float64        `db:"lat"`
		EstimatedCost float64        `db:"estimated_cost"`
		MediaURLs     pq.StringArray `db:"media_urls"`
		CreatedAt     time.Time      `db:"created_at"`
	}

	query := `
		SELECT 
			id, contributor_id, name, description, vibe_category,
			ST_X(coordinate::geometry) as lng, 
			ST_Y(coordinate::geometry) as lat,
			estimated_cost, media_urls, created_at
		FROM places
		WHERE id = $1
	`
	err := r.db.GetContext(ctx, &row, query, id)
	if err != nil {
		return place.Place{}, err
	}

	return place.Place{
		ID:            row.ID,
		ContributorID: row.ContributorID,
		Name:          row.Name,
		Description:   row.Description,
		VibeCategory:  row.VibeCategory,
		Coordinate: place.Coordinate{
			Lng: row.Lng,
			Lat: row.Lat,
		},
		EstimatedCost: row.EstimatedCost,
		MediaURLs:     row.MediaURLs,
		CreatedAt:     row.CreatedAt,
	}, nil
}
