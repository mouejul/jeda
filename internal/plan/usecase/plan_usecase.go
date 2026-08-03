package usecase

import (
	"context"
	"errors"

	"jeda-backend/internal/plan"
)

type planUsecase struct {
	planRepo plan.PlanRepository
}

func NewPlanUsecase(repo plan.PlanRepository) plan.PlanUsecase {
	return &planUsecase{planRepo: repo}
}

func (u *planUsecase) BulkUpdateSortOrder(ctx context.Context, items []plan.PlanItem) error {
	if len(items) == 0 {
		return errors.New("no items provided to update")
	}

	// Basic validation to ensure items belong to the same plan
	planID := items[0].PlanID
	for _, item := range items {
		if item.PlanID != planID {
			return errors.New("cannot bulk update items across different plans simultaneously")
		}
		if item.SortOrder < 0 {
			return errors.New("sort_order cannot be negative")
		}
	}

	return u.planRepo.BulkUpdateSortOrder(ctx, items)
}
