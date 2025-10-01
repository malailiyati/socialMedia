package repositories

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/malailiyati/socialMedia/internal/models"
)

type AuthRepository struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{db: db}
}

func (a *AuthRepository) GetUserWithPassword(rctx context.Context, email string) (models.User, error) {
	// validasi user
	// ambil data user berdasarkan input user
	sql := "SELECT id, email, password FROM users WHERE email = $1"

	var user models.User
	if err := a.db.QueryRow(rctx, sql, email).Scan(&user.Id, &user.Email, &user.Password); err != nil {
		if err == pgx.ErrNoRows {
			return models.User{}, errors.New("user not found")
		}
		log.Println("Internal Server Error.\nCause: ", err.Error())
		return models.User{}, err
	}
	return user, nil
}

func (a *AuthRepository) CreateUser(ctx context.Context, email, hashedPass string) (models.User, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return models.User{}, err
	}
	defer tx.Rollback(ctx)
	sql := `
        INSERT INTO users (email, password) 
        VALUES ($1, $2)
        RETURNING id, email, password, created_at, updated_at;
    `

	var user models.User
	if err := tx.QueryRow(ctx, sql, email, hashedPass).Scan(
		&user.Id,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		log.Println("Insert user error:", err)
		return models.User{}, err
	}

	// Insert default profile kosong
	const qProfile = `
		INSERT INTO profile (user_id, name, bio, avatar_url)
		VALUES ($1, '', '', '')
	`
	if _, err := tx.Exec(ctx, qProfile, user.Id); err != nil {
		log.Println("Insert profile error:", err)
		return models.User{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.User{}, err
	}
	return user, nil
}
