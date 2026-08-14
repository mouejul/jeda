package service

import (
	"context"

	"jeda-backend/internal/domain"
	"jeda-backend/internal/dto/request"
	"jeda-backend/internal/dto/response"
	"jeda-backend/internal/repository"
	"jeda-backend/pkg/apperror"
)

type LostReportService struct {
	repo repository.LostReportRepository
}

func NewLostReportService(repo repository.LostReportRepository) *LostReportService {
	return &LostReportService{repo: repo}
}

func (s *LostReportService) Create(ctx context.Context, userID string, req request.CreateLostReportRequest) (*response.LostReportResponse, error) {
	r := &domain.LostReport{
		UserID:          userID,
		ItemName:        req.ItemName,
		Category:        req.Category,
		LastSeenPlaceID: req.LastSeenPlaceID,
		Description:     req.Description,
		Status:          domain.LostReportStatusOpen,
	}

	var media []domain.LostReportMedia
	for _, m := range req.Media {
		media = append(media, domain.LostReportMedia{MediaURL: m.MediaURL})
	}

	err := s.repo.Create(ctx, r, media)
	if err != nil {
		return nil, err
	}

	return &response.LostReportResponse{
		ID:     r.ID,
		Status: string(r.Status),
	}, nil
}

func (s *LostReportService) List(ctx context.Context, placeID string, limit, offset int) ([]response.LostReportResponse, error) {
	var reports []domain.LostReport
	var err error

	if placeID != "" {
		reports, err = s.repo.FindNearPlace(ctx, placeID, limit, offset)
	} else {
		reports, err = s.repo.FindAll(ctx, limit, offset)
	}

	if err != nil {
		return nil, err
	}

	var res []response.LostReportResponse
	for _, r := range reports {
		res = append(res, response.LostReportResponse{
			ID:     r.ID,
			Status: string(r.Status),
		})
	}
	return res, nil
}

func (s *LostReportService) UpdateStatus(ctx context.Context, id, userID, status string) error {
	if status != "found" && status != "closed" {
		return apperror.Validation("status must be 'found' or 'closed'")
	}
	return s.repo.UpdateStatus(ctx, id, userID, status)
}
