package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type FollowRepository struct {
	db *pgxpool.Pool
}

func NewFollowRepository(db *pgxpool.Pool) *FollowRepository {
	return &FollowRepository{db: db}
}

func (r *FollowRepository) Follow(ctx context.Context, followerID, followingID int) error {
	if followerID == followingID {
		return errors.New("tidak bisa follow diri sendiri")
	}

	// cek apakah user yang diikuti ada di db
	var exists bool
	if err := r.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE id=$1)", followingID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return errors.New("user yang diikuti tidak ditemukan")
	}
	// cek apakah sudah follow sebelumnya
	var already bool
	if err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM follows WHERE follower_id=$1 AND following_id=$2
		)
	`, followerID, followingID).Scan(&already); err != nil {
		return err
	}
	if already {
		return errors.New("user sudah diikuti")
	}

	_, err := r.db.Exec(ctx, `
		INSERT INTO follows (follower_id, following_id)
		VALUES ($1, $2)
		ON CONFLICT (follower_id, following_id) DO NOTHING
	`, followerID, followingID)
	return err
}
