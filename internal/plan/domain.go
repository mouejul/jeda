package plan

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type UserPlan struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	Title       string     `json:"title"`
	PlannedDate time.Time  `json:"planned_date"`
	CreatedAt   time.Time  `json:"created_at"`
}

type PlanItem struct {
	ID        uuid.UUID `json:"id"`
	PlanID    uuid.UUID `json:"plan_id"`
	PlaceID   uuid.UUID `json:"place_id"`
	SortOrder int       `json:"sort_order"`
}

type PlanRepository interface {
	BulkUpdateSortOrder(ctx context.Context, items []PlanItem) error
}

type PlanUsecase interface {
	BulkUpdateSortOrder(ctx context.Context, items []PlanItem) error
}
