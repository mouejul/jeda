package service

import (
	"context"

	"jeda-backend/internal/domain"
	"jeda-backend/internal/dto/request"
	"jeda-backend/internal/dto/response"
	"jeda-backend/internal/repository"
	"jeda-backend/pkg/apperror"
)

type ContributionService struct {
	repo repository.ContributionRepository
}

func NewContributionService(repo repository.ContributionRepository) *ContributionService {
	return &ContributionService{repo: repo}
}

var validAtmosphereTags = map[string]bool{
	"quiet": true, "focus": true, "cozy": true, "nature": true, "minimalist": true,
}

func (s *ContributionService) Submit(ctx context.Context, userID string, req request.CreateContributionRequest) (*response.ContributionResponse, error) {
	if len(req.AtmosphereTags) > 3 {
		return nil, apperror.Validation("maximum 3 atmosphere tags allowed")
	}
	for _, tag := range req.AtmosphereTags {
		if !validAtmosphereTags[tag] {
			return nil, apperror.Validation("invalid atmosphere tag: " + tag)
		}
	}

	if req.Rating != nil && (*req.Rating < 1 || *req.Rating > 5) {
		return nil, apperror.Validation("rating must be between 1 and 5")
	}

	c := &domain.Contribution{
		UserID:         userID,
		PlaceID:        req.PlaceID,
		Experience:     req.Experience,
		AtmosphereTags: req.AtmosphereTags,
		Rating:         req.Rating,
		Status:         domain.ContributionStatusPending,
	}

	var media []domain.ContributionMedia
	for _, m := range req.Media {
		media = append(media, domain.ContributionMedia{MediaURL: m.MediaURL})
	}

	if req.PlaceID == "" {
		var categoryID *string
		if req.CategoryID != "" {
			categoryID = &req.CategoryID
		}

		place := &domain.Place{
			Name:       req.PlaceName,
			Address:    req.Address,
			Latitude:   req.Latitude,
			Longitude:  req.Longitude,
			CategoryID: categoryID,
		}
		if err := s.repo.CreateWithPlace(ctx, place, c, media); err != nil {
			return nil, err
		}
	} else {
		if err := s.repo.CreateForExistingPlace(ctx, c, media); err != nil {
			return nil, err
		}
	}

	return &response.ContributionResponse{
		ID:     c.ID,
		Status: string(c.Status),
	}, nil
}

func (s *ContributionService) GetFeed(ctx context.Context, limit, offset int) ([]response.ContributionFeedResponse, error) {
	contributions, err := s.repo.FindFeed(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	var res []response.ContributionFeedResponse
	for _, c := range contributions {
		res = append(res, response.ContributionFeedResponse{
			ContributionResponse: response.ContributionResponse{
				ID:         c.ID,
				Experience: c.Experience,
				Status:     string(c.Status),
			},
		})
	}
	return res, nil
}

func (s *ContributionService) VerifyContribution(ctx context.Context, adminID, contributionID, action string) error {
	var status string
	switch action {
	case "approve":
		status = "approved"
	case "reject":
		status = "rejected"
	default:
		return apperror.Validation("invalid action")
	}

	return s.repo.UpdateStatus(ctx, contributionID, status)
}
