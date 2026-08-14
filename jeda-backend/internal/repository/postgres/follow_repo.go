package postgres

import (
	"context"
	"strings"

	"github.com/jmoiron/sqlx"
	"jeda-backend/pkg/apperror"
)

type followRepo struct {
	db *sqlx.DB
}

func NewFollowRepository(db *sqlx.DB) *followRepo {
	return &followRepo{db: db}
}

func (r *followRepo) Follow(ctx context.Context, followerID, followingID string) error {
	query := `INSERT INTO follows (follower_id, following_id) VALUES ($1, $2)`
	_, err := r.db.ExecContext(ctx, query, followerID, followingID)
	if err != nil {
		if strings.Contains(err.Error(), "unique constraint") || strings.Contains(err.Error(), "duplicate key") {
			return apperror.Conflict("already following")
		}
		return err
	}
	return nil
}

func (r *followRepo) Unfollow(ctx context.Context, followerID, followingID string) error {
	query := `DELETE FROM follows WHERE follower_id=$1 AND following_id=$2`
	_, err := r.db.ExecContext(ctx, query, followerID, followingID)
	return err
}

func (r *followRepo) GetFollowingIDs(ctx context.Context, userID string) ([]string, error) {
	var ids []string
	query := `SELECT following_id FROM follows WHERE follower_id=$1`
	err := r.db.SelectContext(ctx, &ids, query, userID)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *followRepo) IsFollowing(ctx context.Context, followerID, followingID string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM follows WHERE follower_id=$1 AND following_id=$2)`
	err := r.db.GetContext(ctx, &exists, query, followerID, followingID)
	if err != nil {
		return false, err
	}
	return exists, nil
}
