package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"jeda-backend/internal/domain"
	"jeda-backend/pkg/apperror"
)

type contributionRepo struct {
	db *sqlx.DB
}

func NewContributionRepository(db *sqlx.DB) *contributionRepo {
	return &contributionRepo{db: db}
}

func (r *contributionRepo) CreateWithPlace(ctx context.Context, place *domain.Place, c *domain.Contribution, media []domain.ContributionMedia) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if place.ID == "" {
		placeQuery := `
			INSERT INTO places (name, description, address, location, category_id, status)
			VALUES ($1, $2, $3, ST_MakePoint($4, $5)::geography, $6, $7)
			RETURNING id, created_at`
		err = tx.QueryRowxContext(ctx, placeQuery, place.Name, place.Description, place.Address, place.Longitude, place.Latitude, place.CategoryID, domain.PlaceStatusPending).Scan(&place.ID, &place.CreatedAt)
		if err != nil {
			return err
		}
	}

	c.PlaceID = place.ID
	cQuery := `
		INSERT INTO contributions (place_id, user_id, rating, review, atmosphere_tags, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`
	
	err = tx.QueryRowxContext(ctx, cQuery, c.PlaceID, c.UserID, c.Rating, c.Experience, pq.Array(c.AtmosphereTags), c.Status).Scan(&c.ID, &c.CreatedAt)
	if err != nil {
		return err
	}

	for i := range media {
		m := &media[i]
		m.ContributionID = c.ID
		mQuery := `INSERT INTO contribution_media (contribution_id, media_url) VALUES ($1, $2) RETURNING id`
		err = tx.QueryRowxContext(ctx, mQuery, m.ContributionID, m.MediaURL).Scan(&m.ID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *contributionRepo) CreateForExistingPlace(ctx context.Context, c *domain.Contribution, media []domain.ContributionMedia) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var pStatus string
	err = tx.GetContext(ctx, &pStatus, `SELECT status FROM places WHERE id = $1`, c.PlaceID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.NotFound("place not found")
		}
		return err
	}
	if pStatus != string(domain.PlaceStatusApproved) {
		return apperror.Validation("place is not approved")
	}

	cQuery := `
		INSERT INTO contributions (place_id, user_id, rating, review, atmosphere_tags, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`
	err = tx.QueryRowxContext(ctx, cQuery, c.PlaceID, c.UserID, c.Rating, c.Experience, pq.Array(c.AtmosphereTags), c.Status).Scan(&c.ID, &c.CreatedAt)
	if err != nil {
		return err
	}

	for i := range media {
		m := &media[i]
		m.ContributionID = c.ID
		mQuery := `INSERT INTO contribution_media (contribution_id, media_url) VALUES ($1, $2) RETURNING id`
		err = tx.QueryRowxContext(ctx, mQuery, m.ContributionID, m.MediaURL).Scan(&m.ID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *contributionRepo) FindFeed(ctx context.Context, limit, offset int) ([]domain.Contribution, error) {
	var contributions []domain.Contribution
	query := `
		SELECT c.id, c.place_id, c.user_id, c.rating, c.review as experience, c.atmosphere_tags, c.status, c.created_at
		FROM contributions c
		JOIN places p ON c.place_id = p.id
		JOIN users u ON c.user_id = u.id
		ORDER BY c.created_at DESC
		LIMIT $1 OFFSET $2
	`
	err := r.db.SelectContext(ctx, &contributions, query, limit, offset)
	if err != nil {
		return nil, err
	}
	return contributions, nil
}

func (r *contributionRepo) FindByPlaceID(ctx context.Context, placeID string, limit, offset int) ([]domain.Contribution, error) {
	var contributions []domain.Contribution
	query := `
		SELECT id, place_id, user_id, rating, review as experience, atmosphere_tags, status, created_at
		FROM contributions
		WHERE place_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	err := r.db.SelectContext(ctx, &contributions, query, placeID, limit, offset)
	if err != nil {
		return nil, err
	}
	return contributions, nil
}

func (r *contributionRepo) FindByID(ctx context.Context, id string) (*domain.Contribution, error) {
	var c domain.Contribution
	query := `SELECT id, place_id, user_id, rating, review as experience, atmosphere_tags, status, created_at FROM contributions WHERE id = $1`
	err := r.db.GetContext(ctx, &c, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.NotFound("contribution not found")
		}
		return nil, err
	}
	return &c, nil
}

func (r *contributionRepo) UpdateStatus(ctx context.Context, id, status string) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `UPDATE contributions SET status=$1 WHERE id=$2 RETURNING place_id`
	var placeID string
	err = tx.QueryRowxContext(ctx, query, status, id).Scan(&placeID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.NotFound("contribution not found")
		}
		return err
	}

	if status == "approved" {
		var count int
		err = tx.GetContext(ctx, &count, `SELECT COUNT(*) FROM contributions WHERE place_id=$1 AND status='approved'`, placeID)
		if err != nil {
			return err
		}
		if count == 1 {
			_, err = tx.ExecContext(ctx, `UPDATE places SET status='approved' WHERE id=$1`, placeID)
			if err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}
