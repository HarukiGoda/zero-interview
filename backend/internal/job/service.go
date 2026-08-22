package job

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"connectrpc.com/connect"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateJob(ctx context.Context, job *Job) (*Job, error) {
	created, err := s.repo.CreateJob(ctx, job)

	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetJob(ctx context.Context, id string) (*Job, error) {
	job, err := s.repo.GetJobByID(ctx, id)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("no jobs found with id %s", id))

		}

		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to get job"))
	}

	return job, nil
}

func (s *Service) ListJobs(ctx context.Context, userID string) ([]*Job, error) {
	jobs, err := s.repo.ListJobs(ctx, userID)

	if err != nil {
		log.Print(err.Error())
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to list jobs"))
	}

	return jobs, nil
}
