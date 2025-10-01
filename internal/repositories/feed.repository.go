package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/malailiyati/socialMedia/internal/models"
)

type FeedRepository struct {
	db *pgxpool.Pool
}

func NewFeedRepository(db *pgxpool.Pool) *FeedRepository {
	return &FeedRepository{db: db}
}

// Ambil postingan dari user yang di-follow
func (r *FeedRepository) GetFeed(ctx context.Context, userID int) ([]models.Post, error) {
	query := `
		SELECT p.id, p.user_id, p.text, p.image_url, p.created_at, p.updated_at
		FROM posts p
		JOIN follows f ON f.following_id = p.user_id
		WHERE f.follower_id = $1
		ORDER BY p.created_at DESC
	`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.UserID, &post.Text, &post.ImageURL, &post.CreatedAt, &post.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}
