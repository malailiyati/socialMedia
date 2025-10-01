package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/malailiyati/socialMedia/internal/models"
)

type InteractionRepository struct {
	db *pgxpool.Pool
}

func NewInteractionRepository(db *pgxpool.Pool) *InteractionRepository {
	return &InteractionRepository{db: db}
}

func (r *InteractionRepository) LikePost(ctx context.Context, userID, postID int) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO likes (user_id, post_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, post_id) DO NOTHING
	`, userID, postID)
	return err
}

func (r *InteractionRepository) AddComment(ctx context.Context, userID, postID int, content string) (models.Comment, error) {
	if content == "" {
		return models.Comment{}, errors.New("komentar kosong")
	}

	var c models.Comment
	err := r.db.QueryRow(ctx, `
		INSERT INTO comments (post_id, user_id, content)
		VALUES ($1, $2, $3)
		RETURNING id, post_id, user_id, content, created_at
	`, postID, userID, content).Scan(
		&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt,
	)
	return c, err
}

func (r *InteractionRepository) CountLikes(ctx context.Context, postID int) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM likes WHERE post_id=$1`, postID).Scan(&count)
	return count, err
}

func (r *InteractionRepository) GetComments(ctx context.Context, postID int) ([]models.Comment, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, post_id, user_id, content, created_at
		FROM comments
		WHERE post_id=$1
		ORDER BY created_at ASC
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Comment
	for rows.Next() {
		var c models.Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}
