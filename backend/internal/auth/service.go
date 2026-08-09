package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"github.com/HarukiGoda/zero-interview/backend/internal/user"
)

type Service struct {
	authRepo    *Repository
	userService *user.Service
}

func NewService(authRepo *Repository, userService *user.Service) *Service {
	return &Service{
		authRepo:    authRepo,
		userService: userService,
	}
}

func (s *Service) Login(ctx context.Context, email, password string, sessionDuration time.Duration) (*Session, error) {
	u, err := s.userService.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if err := s.userService.VerifyUserPassword(u, password); err != nil {
		return nil, errors.New("invalid email or password")
	}

	// token, err := generateSecureToken(32)
	// if err != nil {
	// 	return nil, err
	// }

	expiresAt := time.Now().Add(sessionDuration)
	session, err := s.authRepo.CreateSession(ctx, u.ID, expiresAt)
	if err != nil {
		return nil, err
	}

	return session, nil
}

func (s *Service) ValidateSession(ctx context.Context, token string) (*Session, error) {
	session, err := s.authRepo.FindSessionByToken(ctx, token)
	if err != nil {
		return nil, errors.New("invalid or expired session")
	}

	if session.IsExpired() {
		return nil, errors.New("session has expired")
	}

	return session, nil
}

func generateSecureToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(bytes), nil
}
