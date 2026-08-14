package service

import (
	"context"

	"jeda-backend/internal/domain"
	"jeda-backend/internal/dto/request"
	"jeda-backend/internal/dto/response"
	"jeda-backend/internal/repository"
	"jeda-backend/pkg/apperror"
)

type JourneyService struct {
	repo repository.JourneyRepository
}

func NewJourneyService(repo repository.JourneyRepository) *JourneyService {
	return &JourneyService{repo: repo}
}

func (s *JourneyService) Create(ctx context.Context, userID string, req request.CreateJourneyRequest) (*response.JourneyDetailResponse, error) {
	if len(req.Stops) < 1 || len(req.Stops) > 10 {
		return nil, apperror.Validation("stops must be between 1 and 10")
	}

	for i, stop := range req.Stops {
		if stop.Sequence != i+1 {
			return nil, apperror.Validation("sequence must be sequential starting from 1")
		}
	}

	j := &domain.Journey{
		UserID:        userID,
		Name:          req.Name,
		Description:   req.Description,
		ScheduledDate: req.ScheduledDate,
		Status:        domain.JourneyStatusDraft,
	}

	var stops []domain.JourneyPlace
	for _, stop := range req.Stops {
		stops = append(stops, domain.JourneyPlace{
			PlaceID:  stop.PlaceID,
			Sequence: stop.Sequence,
			Notes:    stop.Notes,
		})
	}

	err := s.repo.InsertWithStops(ctx, j, stops)
	if err != nil {
		return nil, err
	}

	return &response.JourneyDetailResponse{
		ID:     j.ID,
		Status: string(j.Status),
	}, nil
}

func (s *JourneyService) GetMyJourneys(ctx context.Context, userID string) ([]response.JourneyListResponse, error) {
	journeys, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var res []response.JourneyListResponse
	for _, j := range journeys {
		res = append(res, response.JourneyListResponse{
			ID:   j.ID,
			Name: j.Name,
		})
	}
	return res, nil
}

func (s *JourneyService) GetByID(ctx context.Context, id, userID string) (*response.JourneyDetailResponse, error) {
	j, stops, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if j.UserID != userID {
		return nil, apperror.Forbidden("not allowed to access this journey")
	}

	var resStops []response.JourneyStopResponse
	for _, stop := range stops {
		resStops = append(resStops, response.JourneyStopResponse{
			PlaceID:  stop.PlaceID,
			Sequence: stop.Sequence,
			Notes:    stop.Notes,
		})
	}

	return &response.JourneyDetailResponse{
		ID:    j.ID,
		Name:  j.Name,
		Stops: resStops,
	}, nil
}

func (s *JourneyService) Delete(ctx context.Context, id, userID string) error {
	return s.repo.Delete(ctx, id, userID)
}
