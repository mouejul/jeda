package postgres

import (
	"context"

	"jeda-backend/internal/plan"

	"github.com/jmoiron/sqlx"
)

type planRepository struct {
	db *sqlx.DB
}

func NewPlanRepository(db *sqlx.DB) plan.PlanRepository {
	return &planRepository{db: db}
}

func (r *planRepository) BulkUpdateSortOrder(ctx context.Context, items []plan.PlanItem) error {
	// Start a database transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	// Defer a rollback in case anything fails. If tx.Commit() is called first, this is a no-op.
	defer tx.Rollback()

	query := `UPDATE plan_items SET sort_order = $1 WHERE id = $2 AND plan_id = $3`

	// Prepare the statement once for efficiency inside the transaction
	stmt, err := tx.PreparexContext(ctx, query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, item := range items {
		// Execute the prepared statement for each item
		_, err := stmt.ExecContext(ctx, item.SortOrder, item.ID, item.PlanID)
		if err != nil {
			return err // Rollback happens via defer
		}
	}

	// Commit if everything was successful
	return tx.Commit()
}
