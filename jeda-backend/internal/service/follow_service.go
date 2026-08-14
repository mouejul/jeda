package service

import (
	"context"

	"jeda-backend/internal/repository"
	"jeda-backend/pkg/apperror"
)

type FollowService struct {
	repo repository.FollowRepository
}

func NewFollowService(repo repository.FollowRepository) *FollowService {
	return &FollowService{repo: repo}
}

func (s *FollowService) Follow(ctx context.Context, followerID, followingID string) error {
	if followerID == followingID {
		return apperror.Validation("tidak bisa follow diri sendiri")
	}
	return s.repo.Follow(ctx, followerID, followingID)
}

func (s *FollowService) Unfollow(ctx context.Context, followerID, followingID string) error {
	return s.repo.Unfollow(ctx, followerID, followingID)
}
