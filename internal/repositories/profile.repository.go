package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/malailiyati/socialMedia/internal/models"
)

type ProfileRepository struct {
	db *pgxpool.Pool
}

func NewProfileRepository(db *pgxpool.Pool) *ProfileRepository {
	return &ProfileRepository{db: db}
}

func (r *ProfileRepository) GetByUserID(ctx context.Context, userID int) (models.Profile, error) {
	query := `
		SELECT id, user_id, name, bio, avatar_url, created_at, updated_at
		FROM profile
		WHERE user_id = $1
	`
	var p models.Profile
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&p.ID, &p.UserID, &p.Name, &p.Bio, &p.AvatarURL, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return models.Profile{}, err
	}
	return p, nil
}

func (r *ProfileRepository) UpdateProfile(ctx context.Context, userID int, updates map[string]interface{}) (*models.Profile, error) {
	if len(updates) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	setClause := []string{}
	args := []interface{}{}
	i := 1

	for k, v := range updates {
		setClause = append(setClause, fmt.Sprintf("%s = $%d", k, i))
		args = append(args, v)
		i++
	}

	var p models.Profile
	query := fmt.Sprintf(`
		UPDATE profile
		SET %s, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $%d
		RETURNING id, user_id, name, bio, avatar_url, created_at, updated_at
	`, strings.Join(setClause, ", "), i)

	args = append(args, userID)

	err = tx.QueryRow(ctx, query, args...).Scan(
		&p.ID, &p.UserID, &p.Name, &p.Bio,
		&p.AvatarURL, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("update profile failed: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &p, nil
}
