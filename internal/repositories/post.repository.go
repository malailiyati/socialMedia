package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/malailiyati/socialMedia/internal/models"
)

type PostRepository struct {
	db *pgxpool.Pool
}

func NewPostRepository(db *pgxpool.Pool) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) Create(ctx context.Context, userID int, text, imageURL string) (models.Post, error) {
	query := `
		INSERT INTO posts (user_id, text, image_url)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, text, image_url, created_at, updated_at
	`
	var post models.Post
	err := r.db.QueryRow(ctx, query, userID, text, imageURL).Scan(
		&post.ID, &post.UserID, &post.Text, &post.ImageURL, &post.CreatedAt, &post.UpdatedAt,
	)
	if err != nil {
		return models.Post{}, err
	}
	return post, nil
}
