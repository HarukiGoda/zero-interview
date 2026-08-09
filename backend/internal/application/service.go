package application

import (
	"context"
	"database/sql"
	"errors"

	"connectrpc.com/connect"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetApplicationByID(ctx context.Context, id string) (*Application, error) {
	res, err := s.repo.GetApplicationByID(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, connect.NewError(connect.CodeNotFound, errors.New("Application not found for this id"))
		}
		return nil, connect.NewError(connect.CodeInternal, errors.New("Internal error"))
	}
	return res, nil
}

func (s *Service) CreateApplication(ctx context.Context, app *Application) (*Application, error) {
	res, err := s.repo.CreateApplication(ctx, app)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("Internal error"))
	}
	return res, nil
}

func (s *Service) ListApplicationsByJobID(ctx context.Context, jobID string) ([]*Application, error) {
	res, err := s.repo.ListApplicationsByJobID(ctx, jobID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("Internal error"))
	}

	if len(res) == 0 {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("No applications found for this job id"))
	}

	return res, nil
}
