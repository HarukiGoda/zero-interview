package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateSession(ctx context.Context, userID int, token string, expiresAt time.Time) (*Session, error) {
	query := `
		INSERT INTO sessions (user_id, token, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, token, created_at, expires_at
	`

	var session Session
	err := r.db.GetContext(ctx, &session, query, userID, token, expiresAt)
	if err != nil {
		return nil, err
	}

	return &session, nil
}

func (r *Repository) FindSessionByToken(ctx context.Context, token string) (*Session, error) {
	query := `SELECT id, user_id, token, created_at, expires_at FROM sessions WHERE token = $1`

	var session Session
	err := r.db.GetContext(ctx, &session, query, token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("session not found")
		}
		return nil, err
	}

	return &session, nil
}
