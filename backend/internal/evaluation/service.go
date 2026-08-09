package evaluation

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/HarukiGoda/zero-interview/backend/internal/application"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Evaluate(ctx context.Context, application *application.Application) (*Evaluation, error) {
	res, err := EvaluateWithExternalAPI(ctx, application)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("failed to evaluate application"))
	}

	return res, nil
}

func (s *Service) CreateEvaluation(ctx context.Context, evaluation *Evaluation) (*Evaluation, error) {
	res, err := s.repo.CreateEvaluation(ctx, evaluation)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("failed to create evaluation"))
	}

	return res, nil
}

func (s *Service) GetEvaluationByApplicationID(ctx context.Context, id string) (*Evaluation, error) {
	res, err := s.repo.GetEvaluationByID(ctx, id)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("evaluation not found"))
	}

	return res, nil
}

func (s *Service) ListEvaluationsByJobID(ctx context.Context, jobID string) ([]*Evaluation, error) {
	return s.repo.ListEvaluationsByJobID(ctx, jobID)
}
