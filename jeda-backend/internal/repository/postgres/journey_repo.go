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

type journeyRepo struct {
	db *sqlx.DB
}

func NewJourneyRepository(db *sqlx.DB) *journeyRepo {
	return &journeyRepo{db: db}
}

func (r *journeyRepo) InsertWithStops(ctx context.Context, j *domain.Journey, stops []domain.JourneyPlace) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	placeIDs := make(map[string]bool)
	for _, s := range stops {
		placeIDs[s.PlaceID] = true
	}
	var uniqueIDs []string
	for id := range placeIDs {
		uniqueIDs = append(uniqueIDs, id)
	}

	if len(uniqueIDs) > 0 {
		var count int
		err = tx.GetContext(ctx, &count, `SELECT COUNT(*) FROM places WHERE id = ANY($1) AND status = 'approved'`, pq.Array(uniqueIDs))
		if err != nil {
			return err
		}
		if count != len(uniqueIDs) {
			return apperror.Validation("some places are invalid or not approved")
		}
	}

	query := `INSERT INTO journeys (user_id, title, description, status) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	err = tx.QueryRowxContext(ctx, query, j.UserID, j.Name, j.Description, j.Status).Scan(&j.ID, &j.CreatedAt)
	if err != nil {
		return err
	}

	for _, s := range stops {
		s.JourneyID = j.ID
		jpQuery := `INSERT INTO journey_places (journey_id, place_id, order_index, notes) VALUES ($1, $2, $3, $4)`
		_, err = tx.ExecContext(ctx, jpQuery, s.JourneyID, s.PlaceID, s.Sequence, s.Notes)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *journeyRepo) FindByUserID(ctx context.Context, userID string) ([]domain.Journey, error) {
	var journeys []domain.Journey
	// we map title back to Name in struct, or we can select as name
	query := `
		SELECT j.id, j.user_id, j.title as name, j.description, j.status, j.created_at, COUNT(jp.journey_id) as stop_count
		FROM journeys j
		LEFT JOIN journey_places jp ON j.id = jp.journey_id
		WHERE j.user_id = $1
		GROUP BY j.id
		ORDER BY j.created_at DESC
	`
	// Note: We might need to add stop_count to domain.Journey if they want it.
	// We'll just scan what we can.
	err := r.db.SelectContext(ctx, &journeys, query, userID)
	if err != nil {
		return nil, err
	}
	return journeys, nil
}

func (r *journeyRepo) FindByID(ctx context.Context, id string) (*domain.Journey, []domain.JourneyPlace, error) {
	var j domain.Journey
	query1 := `SELECT id, user_id, title as name, description, status, created_at FROM journeys WHERE id=$1`
	err := r.db.GetContext(ctx, &j, query1, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, apperror.NotFound("journey not found")
		}
		return nil, nil, err
	}

	var stops []domain.JourneyPlace
	query2 := `
		SELECT jp.journey_id, jp.place_id, jp.order_index as sequence, jp.notes
		FROM journey_places jp 
		JOIN places p ON jp.place_id = p.id
		WHERE jp.journey_id=$1 
		ORDER BY jp.order_index
	`
	err = r.db.SelectContext(ctx, &stops, query2, id)
	if err != nil {
		return nil, nil, err
	}
	return &j, stops, nil
}

func (r *journeyRepo) Update(ctx context.Context, j *domain.Journey, stops []domain.JourneyPlace) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `UPDATE journeys SET title=$1, description=$2, status=$3 WHERE id=$4 AND user_id=$5`
	res, err := tx.ExecContext(ctx, query, j.Name, j.Description, j.Status, j.ID, j.UserID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return apperror.NotFound("journey not found or forbidden")
	}

	_, err = tx.ExecContext(ctx, `DELETE FROM journey_places WHERE journey_id=$1`, j.ID)
	if err != nil {
		return err
	}

	for _, s := range stops {
		jpQuery := `INSERT INTO journey_places (journey_id, place_id, order_index, notes) VALUES ($1, $2, $3, $4)`
		_, err = tx.ExecContext(ctx, jpQuery, j.ID, s.PlaceID, s.Sequence, s.Notes)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *journeyRepo) Delete(ctx context.Context, id, userID string) error {
	query := `DELETE FROM journeys WHERE id=$1 AND user_id=$2`
	res, err := r.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return apperror.NotFound("journey not found or forbidden")
	}
	return nil
}
