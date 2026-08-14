package postgres

import (
	"context"

	"github.com/jmoiron/sqlx"
	"jeda-backend/internal/domain"
	"jeda-backend/pkg/apperror"
)

type lostReportRepo struct {
	db *sqlx.DB
}

func NewLostReportRepository(db *sqlx.DB) *lostReportRepo {
	return &lostReportRepo{db: db}
}

func (r *lostReportRepo) Create(ctx context.Context, report *domain.LostReport, media []domain.LostReportMedia) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO lost_reports (user_id, item_name, description, last_seen_place_id, status) 
		VALUES ($1, $2, $3, $4, $5) 
		RETURNING id, created_at`
	err = tx.QueryRowxContext(ctx, query, report.UserID, report.ItemName, report.Description, report.LastSeenPlaceID, report.Status).Scan(&report.ID, &report.CreatedAt)
	if err != nil {
		return err
	}

	for i := range media {
		m := &media[i]
		m.LostReportID = report.ID
		mQuery := `INSERT INTO lost_report_media (report_id, media_url) VALUES ($1, $2) RETURNING id`
		err = tx.QueryRowxContext(ctx, mQuery, m.LostReportID, m.MediaURL).Scan(&m.ID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *lostReportRepo) FindNearPlace(ctx context.Context, placeID string, limit, offset int) ([]domain.LostReport, error) {
	var reports []domain.LostReport
	query := `
		SELECT lr.id, lr.user_id, lr.item_name, lr.description, lr.last_seen_place_id, lr.status, lr.created_at
		FROM lost_reports lr
		JOIN places p ON lr.last_seen_place_id = p.id
		WHERE p.id = $1
		ORDER BY lr.created_at DESC
		LIMIT $2 OFFSET $3
	`
	err := r.db.SelectContext(ctx, &reports, query, placeID, limit, offset)
	if err != nil {
		return nil, err
	}
	return reports, nil
}

func (r *lostReportRepo) FindAll(ctx context.Context, limit, offset int) ([]domain.LostReport, error) {
	var reports []domain.LostReport
	query := `
		SELECT id, user_id, item_name, description, last_seen_place_id, status, created_at
		FROM lost_reports
		WHERE status = 'open'
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	err := r.db.SelectContext(ctx, &reports, query, limit, offset)
	if err != nil {
		return nil, err
	}
	return reports, nil
}

func (r *lostReportRepo) UpdateStatus(ctx context.Context, id, userID, status string) error {
	query := `UPDATE lost_reports SET status=$1 WHERE id=$2 AND user_id=$3`
	res, err := r.db.ExecContext(ctx, query, status, id, userID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return apperror.NotFound("lost report not found or forbidden")
	}
	return nil
}
