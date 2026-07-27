package user

import (
	"context"
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	return s.repo.FindByEmail(ctx, email)
}

func (s *Service) VerifyUserPassword(user *User, password string) error {
	isValid, err := VerifyPassword(user.PasswordHash, password)
	if err != nil {
		return err
	}
	if !isValid {
		return errors.New("invalid password")
	}
	return nil
}

func (s *Service) Register(ctx context.Context, req *RegisterRequest) (*User, error) {
	passhash, err := HashPassword(req.Password)

	if err != nil {
		return nil, err
	}

	user := &User{
		Email:        req.Email,
		PasswordHash: passhash,
	}

	createdUser, err := s.repo.Create(ctx, user)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return nil, errors.New("email already exists")
		}
		return nil, err
	}

	return createdUser, nil
}
